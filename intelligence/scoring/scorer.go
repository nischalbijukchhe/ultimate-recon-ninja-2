package scoring

import (
	"math"
	"time"

	"github.com/ultimate-recon/usr/core/types"
)

// Scorer calculates confidence scores for subdomains
type Scorer struct {
	weights *Weights
}

// Weights define the importance of different scoring factors
type Weights struct {
	SourceCount    float64 // Multiple sources finding same subdomain
	Validation     float64 // DNS validation
	SourceQuality  float64 // Quality of source (passive > active)
	Historical     float64 // Historical presence
	HTTPResponse   float64 // HTTP status code
	TLSCertificate float64 // TLS certificate match
	Recency        float64 // How recently discovered
	AIConfidence   float64 // AI-based confidence
}

// DefaultWeights returns default weight configuration
func DefaultWeights() *Weights {
	return &Weights{
		SourceCount:    0.25, // 25% - Multiple sources is strong signal
		Validation:     0.20, // 20% - DNS validation is important
		SourceQuality:  0.15, // 15% - Passive sources are more reliable
		Historical:     0.15, // 15% - Historical presence adds confidence
		HTTPResponse:   0.10, // 10% - HTTP response indicates activity
		TLSCertificate: 0.05, // 5%  - TLS cert match
		Recency:        0.05, // 5%  - Recent discovery
		AIConfidence:   0.05, // 5%  - AI confidence
	}
}

// NewScorer creates a new scorer with default weights
func NewScorer() *Scorer {
	return &Scorer{
		weights: DefaultWeights(),
	}
}

// NewScorerWithWeights creates a scorer with custom weights
func NewScorerWithWeights(weights *Weights) *Scorer {
	return &Scorer{
		weights: weights,
	}
}

// CalculateScore calculates a confidence score for a subdomain
func (s *Scorer) CalculateScore(subdomain *types.Subdomain) float64 {
	var score float64

	// Factor 1: Source Count (0.0 - 1.0)
	sourceScore := s.calculateSourceScore(subdomain)
	score += sourceScore * s.weights.SourceCount

	// Factor 2: Validation (0.0 or 1.0)
	validationScore := s.calculateValidationScore(subdomain)
	score += validationScore * s.weights.Validation

	// Factor 3: Source Quality (0.0 - 1.0)
	qualityScore := s.calculateSourceQualityScore(subdomain)
	score += qualityScore * s.weights.SourceQuality

	// Factor 4: Historical Presence (0.0 - 1.0)
	historicalScore := s.calculateHistoricalScore(subdomain)
	score += historicalScore * s.weights.Historical

	// Factor 5: HTTP Response (0.0 - 1.0)
	httpScore := s.calculateHTTPScore(subdomain)
	score += httpScore * s.weights.HTTPResponse

	// Factor 6: TLS Certificate (0.0 - 1.0)
	tlsScore := s.calculateTLSScore(subdomain)
	score += tlsScore * s.weights.TLSCertificate

	// Factor 7: Recency (0.0 - 1.0)
	recencyScore := s.calculateRecencyScore(subdomain)
	score += recencyScore * s.weights.Recency

	// Factor 8: AI Confidence (if available)
	if subdomain.Confidence > 0 {
		score += subdomain.Confidence * s.weights.AIConfidence
	}

	// Normalize to 0.0 - 1.0
	return math.Min(1.0, math.Max(0.0, score))
}

// calculateSourceScore scores based on number of sources
func (s *Scorer) calculateSourceScore(subdomain *types.Subdomain) float64 {
	sourceCount := float64(len(subdomain.Sources))
	
	// Logarithmic scale: 1 source = 0.3, 2 = 0.6, 3+ = 1.0
	if sourceCount == 0 {
		return 0.0
	}
	if sourceCount == 1 {
		return 0.3
	}
	if sourceCount == 2 {
		return 0.6
	}
	if sourceCount >= 3 {
		return 1.0
	}
	
	// Smooth curve for values between
	return math.Min(1.0, 0.3 + (sourceCount-1)*0.3)
}

// calculateValidationScore scores based on DNS validation
func (s *Scorer) calculateValidationScore(subdomain *types.Subdomain) float64 {
	if subdomain.Validated && len(subdomain.IPAddresses) > 0 {
		return 1.0
	}
	return 0.0
}

// calculateSourceQualityScore scores based on source quality
func (s *Scorer) calculateSourceQualityScore(subdomain *types.Subdomain) float64 {
	// Passive sources are generally more reliable
	passiveSources := []string{"passivedns", "certificate-transparency", "wayback", "commoncrawl"}
	
	passiveCount := 0
	for _, source := range subdomain.Sources {
		for _, passive := range passiveSources {
			if source == passive {
				passiveCount++
				break
			}
		}
	}
	
	// If all sources are passive, score = 1.0
	// If mixed, score = 0.5
	// If all active, score = 0.2
	if len(subdomain.Sources) == 0 {
		return 0.0
	}
	
	passiveRatio := float64(passiveCount) / float64(len(subdomain.Sources))
	
	if passiveRatio == 1.0 {
		return 1.0
	}
	if passiveRatio >= 0.5 {
		return 0.5
	}
	return 0.2
}

// calculateHistoricalScore scores based on historical presence
func (s *Scorer) calculateHistoricalScore(subdomain *types.Subdomain) float64 {
	// Check metadata for historical data
	if historical, ok := subdomain.Metadata["historical_presence"].(bool); ok && historical {
		return 1.0
	}
	if historicalDays, ok := subdomain.Metadata["historical_days"].(int); ok && historicalDays > 0 {
		// More days = higher score (capped at 1.0)
		return math.Min(1.0, float64(historicalDays)/365.0)
	}
	return 0.0
}

// calculateHTTPScore scores based on HTTP response
func (s *Scorer) calculateHTTPScore(subdomain *types.Subdomain) float64 {
	if subdomain.HTTPStatus == 0 {
		return 0.0
	}
	
	// 2xx responses are best
	if subdomain.HTTPStatus >= 200 && subdomain.HTTPStatus < 300 {
		return 1.0
	}
	// 3xx redirects are good
	if subdomain.HTTPStatus >= 300 && subdomain.HTTPStatus < 400 {
		return 0.7
	}
	// 4xx client errors (still valid subdomain)
	if subdomain.HTTPStatus >= 400 && subdomain.HTTPStatus < 500 {
		return 0.5
	}
	// 5xx server errors
	if subdomain.HTTPStatus >= 500 {
		return 0.3
	}
	
	return 0.0
}

// calculateTLSScore scores based on TLS certificate
func (s *Scorer) calculateTLSScore(subdomain *types.Subdomain) float64 {
	// Check if TLS certificate matches domain
	if tlsValid, ok := subdomain.Metadata["tls_valid"].(bool); ok && tlsValid {
		return 1.0
	}
	return 0.0
}

// calculateRecencyScore scores based on how recently discovered
func (s *Scorer) calculateRecencyScore(subdomain *types.Subdomain) float64 {
	if subdomain.DiscoveredAt.IsZero() {
		return 0.0
	}
	
	age := time.Since(subdomain.DiscoveredAt)
	
	// Discovered in last hour = 1.0
	// Discovered in last day = 0.8
	// Discovered in last week = 0.5
	// Discovered in last month = 0.2
	// Older = 0.0
	
	if age < time.Hour {
		return 1.0
	}
	if age < 24*time.Hour {
		return 0.8
	}
	if age < 7*24*time.Hour {
		return 0.5
	}
	if age < 30*24*time.Hour {
		return 0.2
	}
	
	return 0.0
}

// GetScoreBreakdown returns detailed score breakdown
func (s *Scorer) GetScoreBreakdown(subdomain *types.Subdomain) map[string]float64 {
	return map[string]float64{
		"source_count":    s.calculateSourceScore(subdomain),
		"validation":      s.calculateValidationScore(subdomain),
		"source_quality":  s.calculateSourceQualityScore(subdomain),
		"historical":      s.calculateHistoricalScore(subdomain),
		"http_response":   s.calculateHTTPScore(subdomain),
		"tls_certificate": s.calculateTLSScore(subdomain),
		"recency":         s.calculateRecencyScore(subdomain),
		"total":           s.CalculateScore(subdomain),
	}
}
