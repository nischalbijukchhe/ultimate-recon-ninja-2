package historical

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/internal/logger"
)

// Historical tracks historical subdomain data
type Historical struct {
	db     *sql.DB
	logger *logger.Logger
}

// NewHistorical creates a new historical tracker
func NewHistorical(dbPath string, log *logger.Logger) (*Historical, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	h := &Historical{
		db:     db,
		logger: log,
	}

	// Initialize schema
	if err := h.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return h, nil
}

// initSchema creates the database schema with proper indexes
func (h *Historical) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS subdomains (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		domain TEXT NOT NULL,
		root_domain TEXT NOT NULL,
		discovered_at TIMESTAMP NOT NULL,
		validated BOOLEAN NOT NULL,
		confidence REAL,
		ip_addresses TEXT,
		session_id TEXT,
		UNIQUE(domain, discovered_at, session_id)
	);

	CREATE TABLE IF NOT EXISTS subdomain_sources (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		subdomain_id INTEGER NOT NULL,
		source TEXT NOT NULL,
		FOREIGN KEY(subdomain_id) REFERENCES subdomains(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS scan_sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		session_id TEXT UNIQUE NOT NULL,
		root_domain TEXT NOT NULL,
		started_at TIMESTAMP NOT NULL,
		completed_at TIMESTAMP,
		total_discovered INTEGER DEFAULT 0,
		validated_count INTEGER DEFAULT 0
	);

	-- Indexes for performance
	CREATE INDEX IF NOT EXISTS idx_domain ON subdomains(domain);
	CREATE INDEX IF NOT EXISTS idx_root_domain ON subdomains(root_domain);
	CREATE INDEX IF NOT EXISTS idx_discovered_at ON subdomains(discovered_at);
	CREATE INDEX IF NOT EXISTS idx_session_id ON subdomains(session_id);
	CREATE INDEX IF NOT EXISTS idx_validated ON subdomains(validated);
	CREATE INDEX IF NOT EXISTS idx_subdomain_sources_subdomain ON subdomain_sources(subdomain_id);
	CREATE INDEX IF NOT EXISTS idx_scan_sessions_root_domain ON scan_sessions(root_domain);
	`

	_, err := h.db.Exec(schema)
	return err
}

// RecordSubdomain records a subdomain discovery atomically
func (h *Historical) RecordSubdomain(ctx context.Context, subdomain *types.Subdomain, sessionID string) error {
	// Use immediate transaction mode for atomicity
	tx, err := h.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelSerializable, // Highest isolation level
	})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Insert subdomain with session ID
	var subdomainID int64
	ipAddresses := ""
	if len(subdomain.IPAddresses) > 0 {
		// Join IPs with comma for storage
		ipAddresses = strings.Join(subdomain.IPAddresses, ",")
	}

	// Use INSERT OR IGNORE to handle duplicates gracefully
	err = tx.QueryRowContext(ctx,
		`INSERT OR IGNORE INTO subdomains (domain, root_domain, discovered_at, validated, confidence, ip_addresses, session_id)
		 VALUES (?, ?, ?, ?, ?, ?, ?)
		 RETURNING id`,
		subdomain.Domain,
		subdomain.RootDomain,
		subdomain.DiscoveredAt,
		subdomain.Validated,
		subdomain.Confidence,
		ipAddresses,
		sessionID,
	).Scan(&subdomainID)

	if err != nil {
		// If no row returned (duplicate), try to get existing ID
		if err == sql.ErrNoRows {
			err = tx.QueryRowContext(ctx,
				`SELECT id FROM subdomains WHERE domain = ? AND session_id = ?`,
				subdomain.Domain,
				sessionID,
			).Scan(&subdomainID)
			if err != nil {
				return err
			}
		} else {
			return err
		}
	}

	// Insert sources (deduplicate)
	for _, source := range subdomain.Sources {
		_, err = tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO subdomain_sources (subdomain_id, source) VALUES (?, ?)`,
			subdomainID,
			source,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetSubdomainHistory returns historical data for a subdomain
func (h *Historical) GetSubdomainHistory(ctx context.Context, domain string) ([]*types.Subdomain, error) {
	rows, err := h.db.QueryContext(ctx,
		`SELECT id, domain, root_domain, discovered_at, validated, confidence, ip_addresses
		 FROM subdomains
		 WHERE domain = ?
		 ORDER BY discovered_at DESC`,
		domain,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subdomains []*types.Subdomain
	for rows.Next() {
		var id int64
		var subdomain types.Subdomain
		var ipAddresses sql.NullString

		err := rows.Scan(
			&id,
			&subdomain.Domain,
			&subdomain.RootDomain,
			&subdomain.DiscoveredAt,
			&subdomain.Validated,
			&subdomain.Confidence,
			&ipAddresses,
		)
		if err != nil {
			return nil, err
		}

		// Get sources
		sourceRows, err := h.db.QueryContext(ctx,
			`SELECT source FROM subdomain_sources WHERE subdomain_id = ?`,
			id,
		)
		if err != nil {
			return nil, err
		}

		for sourceRows.Next() {
			var source string
			if err := sourceRows.Scan(&source); err != nil {
				sourceRows.Close()
				return nil, err
			}
			subdomain.Sources = append(subdomain.Sources, source)
		}
		sourceRows.Close()

		subdomains = append(subdomains, &subdomain)
	}

	return subdomains, rows.Err()
}

// GetRootDomainHistory returns all subdomains for a root domain
func (h *Historical) GetRootDomainHistory(ctx context.Context, rootDomain string) ([]*types.Subdomain, error) {
	rows, err := h.db.QueryContext(ctx,
		`SELECT DISTINCT domain, root_domain, MAX(discovered_at) as discovered_at, 
		 MAX(validated) as validated, AVG(confidence) as confidence
		 FROM subdomains
		 WHERE root_domain = ?
		 GROUP BY domain
		 ORDER BY discovered_at DESC`,
		rootDomain,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subdomains []*types.Subdomain
	for rows.Next() {
		var subdomain types.Subdomain
		err := rows.Scan(
			&subdomain.Domain,
			&subdomain.RootDomain,
			&subdomain.DiscoveredAt,
			&subdomain.Validated,
			&subdomain.Confidence,
		)
		if err != nil {
			return nil, err
		}
		subdomains = append(subdomains, &subdomain)
	}

	return subdomains, rows.Err()
}

// CompareScans compares current scan with historical data
func (h *Historical) CompareScans(ctx context.Context, rootDomain string, current []*types.Subdomain) (*Comparison, error) {
	historical, err := h.GetRootDomainHistory(ctx, rootDomain)
	if err != nil {
		return nil, err
	}

	historicalMap := make(map[string]*types.Subdomain)
	for _, sub := range historical {
		historicalMap[sub.Domain] = sub
	}

	currentMap := make(map[string]*types.Subdomain)
	for _, sub := range current {
		currentMap[sub.Domain] = sub
	}

	comparison := &Comparison{
		RootDomain:     rootDomain,
		NewSubdomains:  make([]*types.Subdomain, 0),
		RemovedSubdomains: make([]*types.Subdomain, 0),
		ChangedSubdomains: make([]*SubdomainChange, 0),
		UnchangedSubdomains: make([]*types.Subdomain, 0),
	}

	// Find new subdomains
	for domain, subdomain := range currentMap {
		if _, exists := historicalMap[domain]; !exists {
			comparison.NewSubdomains = append(comparison.NewSubdomains, subdomain)
		}
	}

	// Find removed subdomains
	for domain, subdomain := range historicalMap {
		if _, exists := currentMap[domain]; !exists {
			comparison.RemovedSubdomains = append(comparison.RemovedSubdomains, subdomain)
		}
	}

	// Find changed subdomains
	for domain, currentSub := range currentMap {
		if historicalSub, exists := historicalMap[domain]; exists {
			change := &SubdomainChange{
				Domain:    domain,
				Historical: historicalSub,
				Current:   currentSub,
			}

			// Check for changes
			if currentSub.Validated != historicalSub.Validated {
				change.ValidationChanged = true
			}
			if currentSub.Confidence != historicalSub.Confidence {
				change.ConfidenceChanged = true
			}

			if change.ValidationChanged || change.ConfidenceChanged {
				comparison.ChangedSubdomains = append(comparison.ChangedSubdomains, change)
			} else {
				comparison.UnchangedSubdomains = append(comparison.UnchangedSubdomains, currentSub)
			}
		}
	}

	return comparison, nil
}

// Comparison represents a comparison between scans
type Comparison struct {
	RootDomain         string
	NewSubdomains      []*types.Subdomain
	RemovedSubdomains  []*types.Subdomain
	ChangedSubdomains  []*SubdomainChange
	UnchangedSubdomains []*types.Subdomain
}

// SubdomainChange represents changes to a subdomain
type SubdomainChange struct {
	Domain            string
	Historical        *types.Subdomain
	Current          *types.Subdomain
	ValidationChanged bool
	ConfidenceChanged bool
}

// Close closes the database connection
func (h *Historical) Close() error {
	return h.db.Close()
}
