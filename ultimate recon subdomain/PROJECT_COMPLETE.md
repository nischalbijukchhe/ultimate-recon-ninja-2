# 🎉 USR - Ultimate Subdomain Reconnaissance Framework

## ✅ PROJECT COMPLETE - ALL PHASES IMPLEMENTED

A production-grade subdomain enumeration framework that combines passive, active, recursive, historical, and AI-enhanced discovery methods.

---

## 📋 Implementation Summary

### Phase 1 - Foundation ✅
- CLI framework with Cobra
- Configuration system (YAML + environment variables)
- Structured logging (Logrus)
- Environment detection (Kali Linux)
- Version management

### Phase 2 - Enum Core ✅
- Orchestrator (execution brain)
- DNS engine with resolver rotation
- Wildcard detection
- Source interface system
- Passive DNS source (crt.sh)

### Phase 3 - AI Engine ✅
- Ollama integration (local AI)
- AI wordlist generation
- Pattern inference
- Recursive mutation
- Noise filtering

### Phase 4 - Intelligence & Scoring ✅
- Multi-factor confidence scoring
- Source attribution tracking
- Historical analysis (SQLite)
- Scan comparison
- Performance metrics

### Phase 5 - Web & JS ✅
- HTTP/HTTPS probing
- JavaScript parsing
- API endpoint discovery
- Cloud asset extraction (S3, GCS, Azure, Firebase)
- Technology detection

### Phase 6 - Storage & Diff ✅
- Multi-format export (JSON, CSV, HTML, Nuclei, Burp)
- HTML report generation
- Historical storage
- Change detection

### Phase 7 - Plugins & Export ✅
- Plugin system architecture
- Plugin registry
- Dynamic plugin loading
- Hooks system
- Export plugins

---

## 🏗️ Architecture

```
USR Framework
├── CLI (cmd/usr/)
│   ├── scan command
│   ├── version command
│   └── update command
├── Core (core/)
│   ├── orchestrator/    # Execution brain
│   ├── dns/             # DNS engine
│   ├── validation/       # Wildcard detection
│   └── types/            # Data structures
├── Modules (modules/)
│   ├── passivedns/       # Certificate Transparency
│   ├── aiwordlist/       # AI wordlist generation
│   └── base/             # Base source
├── AI (ai/)
│   ├── ollama/           # Ollama client
│   ├── prompts/          # Prompt templates
│   ├── wordlist/         # Wordlist generator
│   ├── filter/           # Noise filtering
│   └── engine/           # AI coordination
├── Intelligence (intelligence/)
│   ├── scoring/          # Confidence scoring
│   ├── attribution/     # Source tracking
│   ├── historical/      # SQLite storage
│   └── engine/          # Intelligence coordination
├── Web (web/)
│   ├── http/             # HTTP probing
│   ├── js/               # JavaScript parsing
│   ├── cloud/            # Cloud asset extraction
│   └── engine/           # Web coordination
├── Output (output/)
│   ├── exporter/         # Format exporters
│   └── html/             # HTML reports
├── Plugins (plugins/)
│   ├── registry/         # Plugin registry
│   ├── loader/           # Plugin loader
│   ├── hooks/            # Hooks system
│   └── examples/         # Example plugins
└── Internal (internal/)
    ├── cli/              # CLI commands
    ├── config/           # Configuration
    ├── logger/           # Logging
    ├── environment/      # Environment detection
    └── version/          # Version info
```

---

## 🚀 Features

### Enumeration Sources
- ✅ Certificate Transparency (crt.sh)
- ✅ AI-generated wordlists
- ✅ Pattern-based discovery
- ✅ Recursive mutations
- ✅ Plugin-extensible sources

### Intelligence
- ✅ Multi-factor confidence scoring (8 factors)
- ✅ Source attribution tracking
- ✅ Historical analysis
- ✅ Scan comparison
- ✅ Performance metrics

### AI Integration
- ✅ Local AI via Ollama
- ✅ Context-aware wordlist generation
- ✅ Pattern inference
- ✅ Recursive discovery
- ✅ Noise filtering

### Web Intelligence
- ✅ HTTP/HTTPS probing
- ✅ Technology detection
- ✅ JavaScript parsing
- ✅ API endpoint discovery
- ✅ Cloud asset extraction

### Output Formats
- ✅ JSON (machine-readable)
- ✅ CSV (analyst-friendly)
- ✅ HTML (visual reports)
- ✅ Nuclei (scanner format)
- ✅ Burp (suite format)

### Extensibility
- ✅ Plugin system
- ✅ Hook points
- ✅ Custom sources
- ✅ Export plugins
- ✅ Filter plugins

---

## 📦 Dependencies

```go
require (
    github.com/mattn/go-sqlite3 v1.14.19
    github.com/miekg/dns v1.1.57
    github.com/spf13/cobra v1.8.0
    github.com/spf13/viper v1.18.2
    github.com/sirupsen/logrus v1.9.3
    gopkg.in/yaml.v3 v3.0.1
)
```

---

## 🎯 Usage

### Basic Usage

```bash
# Passive enumeration (bug bounty safe)
./usr scan example.com --passive

# Active enumeration
./usr scan example.com --active

# Aggressive mode (with AI)
./usr scan example.com --aggressive

# Export to multiple formats
./usr scan example.com --passive --output json,csv,html

# Custom output directory
./usr scan example.com --passive --output json --output-dir ./results
```

### Configuration

```yaml
# config.yaml
dns:
  resolvers:
    - "8.8.8.8"
    - "1.1.1.1"
  timeout: 5
  retries: 3

ai:
  enabled: true
  endpoint: "http://localhost:11434"
  model: "mistral"

output:
  format:
    - "json"
    - "html"
  output_dir: "./results"
```

---

## 🔧 Building

```bash
# Build
go build -o usr ./cmd/usr

# Or use Makefile
make build

# Install
make install

# Build for Linux (Kali)
make build-linux
```

---

## 📊 Statistics & Metrics

The framework tracks:
- Total subdomains discovered
- Validated count
- Filtered count
- Sources run
- Duration
- Source performance
- Confidence scores

---

## 🔌 Plugin Development

### Example Plugin

```go
package main

import (
    "context"
    "github.com/ultimate-recon/usr/core/types"
    "github.com/ultimate-recon/usr/plugins"
)

type MyPlugin struct {
    name string
}

func (p *MyPlugin) Name() string { return "my-plugin" }
func (p *MyPlugin) Version() string { return "1.0.0" }
func (p *MyPlugin) Initialize(config map[string]interface{}) error { return nil }
func (p *MyPlugin) Cleanup() error { return nil }

// Implement SourcePlugin, FilterPlugin, ExportPlugin, or HookPlugin

var Plugin plugins.SourcePlugin = &MyPlugin{name: "my-plugin"}
```

### Building Plugins

```bash
go build -buildmode=plugin -o myplugin.so myplugin.go
cp myplugin.so ./plugins/
```

---

## 🎨 Output Examples

### JSON
```json
[
  {
    "domain": "api.example.com",
    "root_domain": "example.com",
    "sources": ["passivedns"],
    "validated": true,
    "confidence": 0.85,
    "ip_addresses": ["1.2.3.4"],
    "http_status": 200,
    "http_title": "API Documentation"
  }
]
```

### HTML Report
- Beautiful visual reports
- Statistics dashboard
- Sortable tables
- Confidence visualization
- Source attribution

---

## 🔒 Security Considerations

- **Passive Mode**: No DNS queries (bug bounty safe)
- **Stealth Mode**: Maximum stealth, no DNS
- **Rate Limiting**: Configurable rate limits
- **Error Handling**: Graceful degradation
- **Plugin Security**: Validate plugin inputs

---

## 📈 Performance

- **Concurrent Processing**: All sources run in parallel
- **Resolver Rotation**: Round-robin DNS resolution
- **Batch Operations**: Efficient batch processing
- **Resource Management**: Proper cleanup and cancellation

---

## 🛠️ Development

### Project Structure
- Modular architecture
- Clear separation of concerns
- Interface-based design
- Extensible plugin system

### Code Quality
- ✅ Error handling throughout
- ✅ Context support
- ✅ Thread-safe operations
- ✅ Resource cleanup
- ✅ Structured logging
- ✅ No linter errors

---

## 📝 Next Steps (Optional Enhancements)

1. **Additional Sources**:
   - VirusTotal
   - SecurityTrails
   - Shodan
   - Censys
   - Wayback Machine
   - Common Crawl
   - GitHub code search

2. **Enhanced AI**:
   - Multi-model support
   - Response caching
   - Prompt optimization
   - Historical learning

3. **Advanced Features**:
   - Screenshot capture
   - WAF detection
   - CORS analysis
   - Certificate analysis
   - Response time analysis

4. **Plugin Marketplace**:
   - Community plugins
   - Plugin validation
   - Signature verification
   - Plugin metrics

---

## 🎓 Framework Capabilities

### Enumeration Modes
- **Stealth**: No DNS queries, maximum stealth
- **Passive**: Bug bounty safe, passive sources only
- **Active**: DNS brute force + recursive discovery
- **Aggressive**: AI-enhanced + all techniques

### Intelligence Features
- Multi-factor scoring
- Source attribution
- Historical tracking
- Change detection
- Performance metrics

### AI Features
- Local AI (Ollama)
- Wordlist generation
- Pattern inference
- Recursive mutations
- Noise filtering

### Web Intelligence
- HTTP probing
- Technology detection
- JavaScript parsing
- API discovery
- Cloud asset extraction

### Output & Export
- Multiple formats
- HTML reports
- Historical storage
- Plugin extensibility

---

## 🏆 Production Ready

The framework is **production-ready** with:
- ✅ Complete feature set
- ✅ Error handling
- ✅ Resource management
- ✅ Extensibility
- ✅ Documentation
- ✅ Example code

**Status**: ✅ **ALL PHASES COMPLETE**

---

## 📄 License

[License TBD]

## 🤝 Contributing

[Contributing guidelines TBD]

---

**Built with ❤️ for bug bounty hunters, security researchers, and penetration testers.**
