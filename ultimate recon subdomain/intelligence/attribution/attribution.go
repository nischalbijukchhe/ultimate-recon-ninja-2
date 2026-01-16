package attribution

import (
	"sync"
	"time"

	"github.com/ultimate-recon/usr/core/types"
)

// Attribution tracks which sources discovered which subdomains
type Attribution struct {
	mu              sync.RWMutex
	sourceStats     map[string]*SourceStats
	subdomainSources map[string]map[string]bool // subdomain -> sources
}

// SourceStats tracks statistics for a source
type SourceStats struct {
	Name              string
	TotalDiscovered   int
	ValidatedCount    int
	UniqueSubdomains  int
	FirstSeen         time.Time
	LastSeen          time.Time
	AverageConfidence float64
	mu                sync.RWMutex
}

// NewAttribution creates a new attribution tracker
func NewAttribution() *Attribution {
	return &Attribution{
		sourceStats:     make(map[string]*SourceStats),
		subdomainSources: make(map[string]map[string]bool),
	}
}

// RecordDiscovery records that a source discovered a subdomain
func (a *Attribution) RecordDiscovery(source string, subdomain *types.Subdomain) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Update source stats
	stats, exists := a.sourceStats[source]
	if !exists {
		stats = &SourceStats{
			Name:     source,
			FirstSeen: time.Now(),
		}
		a.sourceStats[source] = stats
	}

	stats.mu.Lock()
	stats.TotalDiscovered++
	if subdomain.Validated {
		stats.ValidatedCount++
	}
	stats.LastSeen = time.Now()
	
	// Update average confidence
	totalConfidence := stats.AverageConfidence * float64(stats.TotalDiscovered-1)
	stats.AverageConfidence = (totalConfidence + subdomain.Confidence) / float64(stats.TotalDiscovered)
	stats.mu.Unlock()

	// Track subdomain sources
	if a.subdomainSources[subdomain.Domain] == nil {
		a.subdomainSources[subdomain.Domain] = make(map[string]bool)
	}
	a.subdomainSources[subdomain.Domain][source] = true
}

// GetSourceStats returns statistics for a source
func (a *Attribution) GetSourceStats(source string) *SourceStats {
	a.mu.RLock()
	defer a.mu.RUnlock()

	stats, exists := a.sourceStats[source]
	if !exists {
		return nil
	}

	// Return a copy
	stats.mu.RLock()
	defer stats.mu.RUnlock()

	return &SourceStats{
		Name:              stats.Name,
		TotalDiscovered:   stats.TotalDiscovered,
		ValidatedCount:    stats.ValidatedCount,
		FirstSeen:         stats.FirstSeen,
		LastSeen:          stats.LastSeen,
		AverageConfidence: stats.AverageConfidence,
	}
}

// GetAllSourceStats returns statistics for all sources
func (a *Attribution) GetAllSourceStats() map[string]*SourceStats {
	a.mu.RLock()
	defer a.mu.RUnlock()

	result := make(map[string]*SourceStats)
	for name, stats := range a.sourceStats {
		stats.mu.RLock()
		result[name] = &SourceStats{
			Name:              stats.Name,
			TotalDiscovered:   stats.TotalDiscovered,
			ValidatedCount:    stats.ValidatedCount,
			FirstSeen:         stats.FirstSeen,
			LastSeen:          stats.LastSeen,
			AverageConfidence: stats.AverageConfidence,
		}
		stats.mu.RUnlock()
	}

	return result
}

// GetSubdomainSources returns all sources that discovered a subdomain
func (a *Attribution) GetSubdomainSources(subdomain string) []string {
	a.mu.RLock()
	defer a.mu.RUnlock()

	sources, exists := a.subdomainSources[subdomain]
	if !exists {
		return nil
	}

	result := make([]string, 0, len(sources))
	for source := range sources {
		result = append(result, source)
	}

	return result
}

// GetUniqueSubdomainCount returns the number of unique subdomains discovered by a source
func (a *Attribution) GetUniqueSubdomainCount(source string) int {
	a.mu.RLock()
	defer a.mu.RUnlock()

	count := 0
	for _, sources := range a.subdomainSources {
		if sources[source] {
			count++
		}
	}

	return count
}

// GetSourceOverlap returns subdomains discovered by multiple sources
func (a *Attribution) GetSourceOverlap(minSources int) []string {
	a.mu.RLock()
	defer a.mu.RUnlock()

	var overlapping []string
	for subdomain, sources := range a.subdomainSources {
		if len(sources) >= minSources {
			overlapping = append(overlapping, subdomain)
		}
	}

	return overlapping
}

// GetSourceRanking returns sources ranked by discovery count
func (a *Attribution) GetSourceRanking() []*SourceStats {
	allStats := a.GetAllSourceStats()
	
	ranking := make([]*SourceStats, 0, len(allStats))
	for _, stats := range allStats {
		ranking = append(ranking, stats)
	}

	// Sort by total discovered (descending)
	for i := 0; i < len(ranking)-1; i++ {
		for j := i + 1; j < len(ranking); j++ {
			if ranking[i].TotalDiscovered < ranking[j].TotalDiscovered {
				ranking[i], ranking[j] = ranking[j], ranking[i]
			}
		}
	}

	return ranking
}
