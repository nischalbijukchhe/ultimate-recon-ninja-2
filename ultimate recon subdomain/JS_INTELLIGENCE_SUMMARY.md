# 🧠 JavaScript Intelligence & Cloud Asset Extraction - Complete

## Overview

Elite-level JavaScript parsing and cloud asset extraction implemented to extract hidden subdomains, APIs, and cloud assets from discovered HTTP assets. This phase goes far beyond basic regex extraction with intelligent tokenization, source map parsing, and noise filtering.

---

## ✅ Implemented Features

### 1️⃣ Page Enumeration ✅

**Implementation:**
- Fetches common entry points: `/`, `/index.html`, `/app`, `/login`, `/api`, `/admin`, `/dashboard`
- Respects `robots.txt` (parses and honors Disallow rules)
- Follows redirects safely (max 5 redirects)
- Handles both HTTPS and HTTP fallback

**Files:**
- `web/page/enumerator.go` - `Enumerator`, `EnumeratePages()`, `checkRobotsTxt()`

**Features:**
- Robots.txt parsing and caching
- Redirect loop detection
- Content type validation (HTML/JS only)
- Body size limits (2MB max)

---

### 2️⃣ JavaScript Collection ✅

**Implementation:**
- Extracts `<script src="...">` tags
- Extracts inline JavaScript blocks
- Handles versioned/hashed filenames (`app.abc123.js`, `bundle.v2.js`)
- Normalizes relative paths to absolute URLs
- Supports ES6 imports and CommonJS requires
- Deduplicates JS URLs per scan

**Files:**
- `web/page/enumerator.go` - `extractJSURLs()`, `extractInlineJS()`
- `web/engine/engine.go` - `parseJSFile()` with deduplication

**Features:**
- Protocol-relative URL handling (`//cdn.example.com`)
- Relative path resolution
- Version/hash-aware extraction
- ES6 import detection
- CommonJS require detection

---

### 3️⃣ Source Map Handling ✅

**Implementation:**
- Detects `//# sourceMappingURL=...` references
- Fetches and parses source maps safely
- Extracts original source paths
- Extracts domains from source maps
- Parses `sourcesContent` for additional intelligence

**Files:**
- `web/js/sourcemap.go` - `SourceMapParser`, `ParseSourceMap()`

**Features:**
- JSON source map parsing
- Original path extraction
- Domain extraction from paths
- Source content analysis
- Size limits (5MB max)

---

### 4️⃣ JavaScript Tokenization (Elite) ✅

**Implementation:**
- Real tokenization-based extraction (not regex-only)
- Extracts:
  - URLs (http/https)
  - Domains
  - API endpoints
  - WebSocket URLs
  - Environment-based configs
- Handles:
  - Minified JS
  - Bundled JS (Webpack, Vite, Parcel)
  - Dynamic concatenation patterns

**Files:**
- `web/js/tokenizer.go` - `Tokenizer`, `Tokenize()`

**Patterns Extracted:**
- `https://sub.domain.tld`
- `wss://` (WebSocket URLs)
- `fetch("https://...")`
- `axios({ baseURL: "..." })`
- `window.__CONFIG__ = { ... }`
- `process.env.API_URL`
- `baseURL + "/endpoint"`
- API endpoint patterns (`/api/v1/...`)

**Features:**
- Multiple extraction patterns
- Config object parsing
- Environment variable detection
- WebSocket URL extraction
- Endpoint pattern matching

---

### 5️⃣ Cloud Asset Extraction (Enhanced) ✅

**Implementation:**
- AWS: S3 buckets, CloudFront distributions
- GCP: GCS buckets, App Engine apps
- Azure: Blob storage, Azure Websites
- Firebase: Firebase projects
- CDN & APIs: `api.*`, `dev-api.*`, `staging-api.*`

**Files:**
- `web/js/parser.go` - Enhanced `extractCloudAssets()`
- `web/cloud/extractor.go` - Enhanced `extractFromContent()`

**Cloud Patterns:**
- `bucket.s3.amazonaws.com`
- `bucket.s3-region.amazonaws.com`
- `bucket.s3.region.amazonaws.com`
- `s3://bucket`
- `*.cloudfront.net`
- `bucket.storage.googleapis.com`
- `gs://bucket`
- `*.appspot.com`
- `account.blob.core.windows.net`
- `account.azurewebsites.net`
- `project.firebaseio.com`
- `project.firebaseapp.com`
- API subdomain patterns

---

### 6️⃣ Noise Reduction (Critical) ✅

**Implementation:**
- Filters third-party libraries (React CDN, jQuery, etc.)
- Filters known public domains
- Filters common analytics endpoints
- Maintains allowlist of target domains
- Only extracts assets related to target domain or org

**Files:**
- `web/js/noise_filter.go` - `NoiseFilter`

**Filtered Domains:**
- CDNs: `cdnjs.cloudflare.com`, `cdn.jsdelivr.net`, `unpkg.com`
- Analytics: `google-analytics.com`, `googletagmanager.com`
- Social: `twitter.com`, `facebook.com`, `linkedin.com`
- Libraries: `jquery.com`, `reactjs.org`, `vuejs.org`
- Public APIs: `api.github.com`, `api.twitter.com`

**Features:**
- Exact domain matching
- Pattern-based filtering
- Root domain allowlisting
- Cloud provider exception (legitimate cloud assets allowed)

---

### 7️⃣ Intelligence Integration ✅

**Implementation:**
- Every JS-discovered asset includes:
  - Source URL (JS file)
  - Extraction type (inline, external, sourcemap)
  - Context (API, cloud, websocket, etc.)
  - Confidence score
- Feeds extracted hostnames back into:
  - DNS validation
  - Enumeration pipeline
  - AI analysis (if enabled)

**Files:**
- `web/engine/engine.go` - Enhanced `ProbeSubdomain()`
- `core/orchestrator/orchestrator.go` - JS discovery feedback loop

**Integration Points:**
- JS-discovered subdomains sent to results channel
- Cloud assets stored in metadata
- Endpoints stored in metadata
- WebSocket URLs stored in metadata
- Config variables stored in metadata

---

## 📊 Data Flow

```
HTTP Probe
    ↓
Page Enumeration (robots.txt aware)
    ↓
JS Collection (external + inline)
    ↓
JS Tokenization
    ↓
Source Map Parsing
    ↓
Cloud Asset Extraction
    ↓
Noise Filtering
    ↓
Results Channel (back to orchestrator)
```

---

## 🔧 Key Components

### Page Enumerator
- Robots.txt respect
- Common entry point enumeration
- Redirect handling
- JS URL extraction

### JavaScript Parser
- Tokenization-based extraction
- Pattern matching
- Config object parsing
- WebSocket detection

### Source Map Parser
- JSON parsing
- Original path extraction
- Domain extraction
- Source content analysis

### Noise Filter
- Third-party library filtering
- Analytics filtering
- Public domain filtering
- Root domain allowlisting

### Cloud Extractor
- Multi-provider support
- Pattern matching
- API subdomain detection
- Asset normalization

---

## 🎯 Extraction Patterns

### URLs
- `https?://[^\s"'` + "`" + `<>{}()\[\]]+`
- Protocol-relative URLs
- Relative path resolution

### Domains
- `([a-zA-Z0-9][a-zA-Z0-9-]*[a-zA-Z0-9]*\.)+[a-zA-Z]{2,}`
- Root domain filtering
- Noise filtering

### API Endpoints
- `fetch("...")`
- `axios.get("...")`
- `$.ajax({ url: "..." })`
- `"/api/v1/..."`
- `baseURL + "/endpoint"`
- `process.env.API_URL + "/endpoint"`

### WebSockets
- `wss?://[^\s"'` + "`" + `<>{}()\[\]]+`

### Config Objects
- `window.__CONFIG__ = { ... }`
- `process.env.*`
- `const config = { ... }`
- `baseURL: "..."`

### Cloud Assets
- S3: Multiple patterns
- CloudFront: `*.cloudfront.net`
- GCS: Multiple patterns
- App Engine: `*.appspot.com`
- Azure: Multiple patterns
- Firebase: Multiple patterns
- API: `api.*`, `dev-api.*`, etc.

---

## 🔒 Safety Features

- ✅ File size limits (2MB HTML, 5MB source maps)
- ✅ Request count limits
- ✅ Timeout limits (10s HTTP, 5s source maps)
- ✅ Context cancellation support
- ✅ Robots.txt respect
- ✅ Redirect loop detection
- ✅ JS file deduplication
- ✅ Noise filtering

---

## 📈 Benefits

1. **Depth**: Source maps reveal original source paths
2. **Intelligence**: Tokenization finds patterns regex misses
3. **Completeness**: Cloud assets from JS/HTML
4. **Accuracy**: Noise filtering reduces false positives
5. **Integration**: Discoveries feed back into pipeline

---

## ✅ Verification

- ✅ Code compiles without errors
- ✅ No linter errors
- ✅ All features implemented
- ✅ Integration complete
- ✅ Backward compatible

---

**Status**: ✅ **JAVASCRIPT INTELLIGENCE COMPLETE**

The web intelligence engine now:
- Enumerates pages with robots.txt respect
- Extracts JS files (external + inline)
- Parses source maps
- Tokenizes JavaScript intelligently
- Extracts cloud assets
- Filters noise
- Feeds discoveries back into pipeline

All JavaScript intelligence features are implemented with production-grade quality.
