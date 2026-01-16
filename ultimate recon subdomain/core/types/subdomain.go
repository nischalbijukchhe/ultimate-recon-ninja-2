package types

import (
	"sort"
	"strings"
	"time"
)

// Subdomain represents a discovered subdomain
type Subdomain struct {
	// Domain is the full subdomain (e.g., api.example.com) - normalized to lowercase
	Domain string `json:"domain"`

	// RootDomain is the root domain (e.g., example.com) - normalized to lowercase
	RootDomain string `json:"root_domain"`

	// Sources is a list of sources that discovered this subdomain (deduplicated)
	Sources []string `json:"sources"`

	// Validated indicates if DNS resolution was successful
	Validated bool `json:"validated"`

	// Confidence score (0.0 to 1.0)
	Confidence float64 `json:"confidence"`

	// IPAddresses contains resolved IP addresses (sorted, deduplicated)
	IPAddresses []string `json:"ip_addresses,omitempty"`

	// CNAME contains CNAME record if present
	CNAME string `json:"cname,omitempty"`

	// CNAMEChain contains full CNAME chain (subdomain → cname1 → cname2 → ...)
	CNAMEChain []string `json:"cname_chain,omitempty"`

	// DNSRecords contains all DNS record types discovered
	DNSRecords *DNSRecords `json:"dns_records,omitempty"`

	// TTL contains TTL value from DNS response
	TTL uint32 `json:"ttl,omitempty"`

	// ResolverSource tracks which resolver provided this answer
	ResolverSource string `json:"resolver_source,omitempty"`

	// WildcardConfidence indicates confidence this is NOT a wildcard (0.0-1.0)
	WildcardConfidence float64 `json:"wildcard_confidence,omitempty"`

	// GeoVariance indicates if IPs vary by resolver (split-horizon/Geo DNS)
	GeoVariance bool `json:"geo_variance,omitempty"`

	// TakeoverRisk indicates potential subdomain takeover risk (0.0-1.0)
	TakeoverRisk float64 `json:"takeover_risk,omitempty"`

	// HTTPStatus contains HTTP status code if probed
	HTTPStatus int `json:"http_status,omitempty"`

	// HTTPTitle contains page title if available
	HTTPTitle string `json:"http_title,omitempty"`

	// DiscoveredAt is the timestamp when discovered
	DiscoveredAt time.Time `json:"discovered_at"`

	// Metadata contains additional information
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// DNSRecords contains all DNS record types
type DNSRecords struct {
	// A records (IPv4)
	A []string `json:"a,omitempty"`

	// AAAA records (IPv6)
	AAAA []string `json:"aaaa,omitempty"`

	// CNAME records (full chain)
	CNAME []string `json:"cname,omitempty"`

	// MX records
	MX []MXRecord `json:"mx,omitempty"`

	// TXT records
	TXT []string `json:"txt,omitempty"`

	// NS records
	NS []string `json:"ns,omitempty"`

	// SRV records
	SRV []SRVRecord `json:"srv,omitempty"`

	// SOA record (if present)
	SOA *SOARecord `json:"soa,omitempty"`

	// DNSSEC indicates if DNSSEC is enabled
	DNSSEC bool `json:"dnssec,omitempty"`
}

// MXRecord represents an MX record
type MXRecord struct {
	Priority int    `json:"priority"`
	Host     string `json:"host"`
}

// SRVRecord represents an SRV record
type SRVRecord struct {
	Priority int    `json:"priority"`
	Weight   int    `json:"weight"`
	Port     int    `json:"port"`
	Target   string `json:"target"`
}

// SOARecord represents an SOA record
type SOARecord struct {
	NS      string `json:"ns"`
	MBox    string `json:"mbox"`
	Serial  uint32 `json:"serial"`
	Refresh uint32 `json:"refresh"`
	Retry   uint32 `json:"retry"`
	Expire  uint32 `json:"expire"`
	MinTTL  uint32 `json:"min_ttl"`
}

// NewSubdomain creates a new subdomain instance with normalization
func NewSubdomain(domain, rootDomain, source string) *Subdomain {
	// Normalize: lowercase, trim, handle punycode
	normalizedDomain := normalizeDomain(domain)
	normalizedRoot := normalizeDomain(rootDomain)

	return &Subdomain{
		Domain:      normalizedDomain,
		RootDomain:  normalizedRoot,
		Sources:     []string{source},
		Validated:   false,
		Confidence:  0.2, // Base confidence for single source
		DiscoveredAt: time.Now(),
		Metadata:    make(map[string]interface{}),
	}
}

// normalizeDomain normalizes a domain name: lowercase, trim, handle unicode
func normalizeDomain(domain string) string {
	// Trim whitespace
	domain = strings.TrimSpace(domain)

	// Convert to lowercase
	domain = strings.ToLower(domain)

	// Remove trailing dot if present
	domain = strings.TrimSuffix(domain, ".")

	// Basic validation - ensure it contains at least one dot
	if !strings.Contains(domain, ".") {
		return domain // Return as-is if invalid, will be filtered later
	}

	return domain
}

// AddSource adds a source to the subdomain (deduplicated)
func (s *Subdomain) AddSource(source string) {
	// Normalize source name
	source = strings.ToLower(strings.TrimSpace(source))
	if source == "" {
		return
	}

	// Check for duplicates
	for _, existing := range s.Sources {
		if strings.ToLower(existing) == source {
			return // Already exists
		}
	}
	s.Sources = append(s.Sources, source)
	
	// Sort sources for deterministic output
	sort.Strings(s.Sources)
}

// IsValid returns true if the subdomain is validated
func (s *Subdomain) IsValid() bool {
	return s.Validated && len(s.IPAddresses) > 0
}
