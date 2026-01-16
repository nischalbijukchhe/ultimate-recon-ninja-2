# Phase 4 - Intelligence & Scoring ✅ COMPLETE

## What Was Built

### 1. Scoring Engine (`intelligence/scoring/scorer.go`)

- ✅ Multi-factor confidence scoring
- ✅ Configurable weights for different factors
- ✅ Detailed score breakdown
- ✅ Normalized scores (0.0 - 1.0)

**Scoring Factors:**
1. **Source Count** (25%) - Multiple sources finding same subdomain
2. **Validation** (20%) - DNS validation status
3. **Source Quality** (15%) - Passive sources weighted higher
4. **Historical** (15%) - Historical presence
5. **HTTP Response** (10%) - HTTP status codes
6. **TLS Certificate** (5%) - Certificate validation
7. **Recency** (5%) - How recently discovered
8. **AI Confidence** (5%) - AI-based confidence

**Scoring Algorithm:**
- Logarithmic scale for source count (1 source = 0.3, 2 = 0.6, 3+ = 1.0)
- Binary validation (validated = 1.0, not = 0.0)
- Quality tiers (all passive = 1.0, mixed = 0.5, all active = 0.2)
- Time-based recency scoring

### 2. Source Attribution (`intelligence/attribution/attribution.go`)

- ✅ Track which sources discovered which subdomains
- ✅ Source statistics (total discovered, validated count, confidence)
- ✅ Source ranking by performance
- ✅ Source overlap analysis
- ✅ Unique subdomain counting per source

**Features:**
- Thread-safe tracking
- Real-time statistics
- Source performance metrics
- Overlap detection (subdomains found by multiple sources)

**Statistics Tracked:**
- Total discoveries per source
- Validated count per source
- Average confidence per source
- First seen / last seen timestamps
- Unique subdomain count

### 3. Historical Analysis (`intelligence/historical/historical.go`)

- ✅ SQLite database for historical data
- ✅ Subdomain history tracking
- ✅ Scan comparison (new/removed/changed subdomains)
- ✅ Root domain history
- ✅ Change detection

**Database Schema:**
- `subdomains` table - Main subdomain records
- `subdomain_sources` table - Source attribution
- Indexed for performance

**Comparison Features:**
- New subdomains (not in history)
- Removed subdomains (in history, not in current)
- Changed subdomains (validation/confidence changes)
- Unchanged subdomains

### 4. Intelligence Engine (`intelligence/engine/engine.go`)

- ✅ Centralized intelligence coordination
- ✅ Unified interface for all intelligence features
- ✅ Optional historical tracking
- ✅ Resource management

**API:**
- `ScoreSubdomain()` - Calculate confidence score
- `ScoreSubdomains()` - Batch scoring
- `GetScoreBreakdown()` - Detailed score analysis
- `RecordDiscovery()` - Attribution tracking
- `GetSourceStats()` - Source statistics
- `GetSourceRanking()` - Source performance ranking
- `RecordHistorical()` - Historical data storage
- `CompareWithHistory()` - Scan comparison
- `GetSubdomainHistory()` - Historical data retrieval

### 5. Orchestrator Integration

- ✅ Intelligence engine initialization
- ✅ Automatic scoring in result collection
- ✅ Attribution tracking
- ✅ Historical recording (async)
- ✅ Graceful degradation if intelligence unavailable

**Integration Points:**
- Result collection: Scores subdomains automatically
- Deduplication: Recalculates confidence on merge
- Attribution: Records source discoveries
- Historical: Async recording (non-blocking)

## Architecture Flow

```
Orchestrator
    ↓
Intelligence Engine
    ├── Scoring Engine
    │   ├── Multi-factor Analysis
    │   └── Confidence Calculation
    ├── Attribution Tracker
    │   ├── Source Statistics
    │   └── Performance Metrics
    └── Historical Tracker
        ├── SQLite Database
        └── Scan Comparison
```

## Key Features

### Multi-Factor Scoring
- **8 Scoring Factors**: Comprehensive confidence calculation
- **Configurable Weights**: Adjust importance of factors
- **Normalized Output**: 0.0 - 1.0 confidence scores
- **Detailed Breakdown**: See contribution of each factor

### Source Attribution
- **Real-time Tracking**: Track discoveries as they happen
- **Performance Metrics**: See which sources perform best
- **Overlap Analysis**: Find subdomains discovered by multiple sources
- **Statistics**: Comprehensive source statistics

### Historical Analysis
- **Persistent Storage**: SQLite database for history
- **Change Detection**: Identify new/removed/changed subdomains
- **Trend Analysis**: Track subdomain changes over time
- **Comparison**: Compare current scan with historical data

## Database Schema

```sql
subdomains:
  - id (PRIMARY KEY)
  - domain (TEXT, INDEXED)
  - root_domain (TEXT, INDEXED)
  - discovered_at (TIMESTAMP, INDEXED)
  - validated (BOOLEAN)
  - confidence (REAL)
  - ip_addresses (TEXT)

subdomain_sources:
  - id (PRIMARY KEY)
  - subdomain_id (FOREIGN KEY)
  - source (TEXT)
```

## Usage

### Scoring
```go
intelEngine.ScoreSubdomain(subdomain)
breakdown := intelEngine.GetScoreBreakdown(subdomain)
```

### Attribution
```go
intelEngine.RecordDiscovery("passivedns", subdomain)
stats := intelEngine.GetSourceStats("passivedns")
ranking := intelEngine.GetSourceRanking()
```

### Historical
```go
intelEngine.RecordHistorical(ctx, subdomain)
comparison := intelEngine.CompareWithHistory(ctx, "example.com", currentResults)
history := intelEngine.GetSubdomainHistory(ctx, "api.example.com")
```

## Configuration

Historical tracking is automatically enabled when `output.output_dir` is configured:
```yaml
output:
  output_dir: "./results"  # Enables historical tracking
```

Database is created at: `{output_dir}/usr_history.db`

## Scoring Example

**High Confidence (0.85):**
- Found by 3 sources (passive)
- DNS validated
- HTTP 200 response
- Historical presence
- Recent discovery

**Medium Confidence (0.55):**
- Found by 1 source (active)
- DNS validated
- No HTTP response
- No historical data

**Low Confidence (0.25):**
- Found by 1 source (active)
- Not DNS validated
- No additional signals

## Code Quality

✅ Thread-safe operations
✅ Error handling
✅ Context support
✅ Resource cleanup
✅ Optional features (graceful degradation)
✅ Structured logging
✅ Database indexing for performance

## Dependencies Added

- `github.com/mattn/go-sqlite3 v1.14.19` - SQLite driver

## Integration Points

### Orchestrator
- Automatic scoring in result collection
- Attribution tracking
- Historical recording (async)

### Sources
- Source names used for attribution
- Discovery timestamps tracked

### Validation
- Validation status affects scoring
- DNS validation weighted heavily

## Next Steps: Phase 5 - Web & JS

Phase 5 will implement:
1. **HTTP Probing** - HTTP/HTTPS status checking
2. **JavaScript Parsing** - Extract subdomains from JS files
3. **API Endpoint Discovery** - Find API endpoints
4. **Cloud Asset Extraction** - S3, GCS, Azure, Firebase buckets

---

**Status**: Phase 4 Complete ✅  
**Ready for**: Phase 5 - Web & JS
