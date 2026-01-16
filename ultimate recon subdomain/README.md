# USR - Ultimate Subdomain Reconnaissance

Production-grade subdomain enumeration framework for bug bounty hunters, security researchers, and penetration testers.

## 🎯 Features

- **Comprehensive Enumeration**: Combines passive, active, recursive, historical, and AI-enhanced discovery methods
- **Kali Linux Native**: Optimized for Kali Linux environments
- **AI-Enhanced**: Local AI integration via Ollama (no paid APIs)
- **Modular Architecture**: Extensible plugin system
- **Production Ready**: Low-noise, high-confidence results

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or later
- Kali Linux (recommended)
- Ollama (for AI features) - optional

### Installation

```bash
# Clone the repository
git clone <repository-url>
cd ultimate-recon-subdomain

# Build
go build -o usr ./cmd/usr

# Or install
go install ./cmd/usr
```

### Configuration

Copy the example config file:

```bash
cp config.yaml.example config.yaml
```

Edit `config.yaml` to customize settings.

### Usage

```bash
# Passive enumeration (bug bounty safe)
usr scan example.com --passive

# Active DNS enumeration
usr scan example.com --active

# Aggressive mode with AI
usr scan example.com --aggressive

# Stealth mode (no DNS queries)
usr scan example.com --stealth

# Check version
usr version

# Update wordlists
usr update
```

## 📋 Development Status

**Phase 1 - Foundation** ✅
- CLI framework
- Configuration system
- Structured logging
- Environment detection

**Phase 2 - Enum Core** (Next)
- Orchestrator
- DNS engine
- Wildcard detection

**Phase 3-7** (Planned)
- AI engine
- Intelligence & scoring
- Web & JS parsing
- Storage & diff
- Plugins & export

## 🏗️ Architecture

```
cmd/usr/              → CLI entry point
internal/
  cli/                → Command-line interface
  config/             → Configuration management
  logger/             → Structured logging
  environment/        → Environment detection
  version/            → Version information
core/                 → Core orchestration (Phase 2)
modules/              → Enumeration sources (Phase 2+)
validation/           → DNS/HTTP/TLS validation (Phase 2+)
intelligence/         → Scoring & confidence (Phase 4)
storage/              → Data persistence (Phase 6)
output/               → Export formats (Phase 7)
ai/                   → Ollama integration (Phase 3)
plugins/              → Plugin system (Phase 7)
assets/               → Wordlists & data (Phase 7)
```

## 📝 License

[License TBD]

## 🤝 Contributing

[Contributing guidelines TBD]
