package html

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ultimate-recon/usr/core/types"
	"github.com/ultimate-recon/usr/internal/logger"
)

// ReportGenerator generates HTML reports
type ReportGenerator struct {
	logger *logger.Logger
}

// NewReportGenerator creates a new HTML report generator
func NewReportGenerator(log *logger.Logger) *ReportGenerator {
	return &ReportGenerator{
		logger: log,
	}
}

// ReportData contains data for the HTML report
type ReportData struct {
	Domain          string
	ScanDate        string
	TotalSubdomains int
	ValidatedCount  int
	Subdomains      []*types.Subdomain
	Statistics      Statistics
}

// Statistics contains report statistics
type Statistics struct {
	TotalDiscovered int
	Validated       int
	HighConfidence  int
	MediumConfidence int
	LowConfidence   int
	WithHTTP        int
	WithTitle       int
	Sources         map[string]int
}

// Generate generates an HTML report
func (r *ReportGenerator) Generate(subdomains []*types.Subdomain, domain string, outputDir, baseFilename string) error {
	// Calculate statistics
	stats := r.calculateStatistics(subdomains)

	// Sort subdomains by confidence (descending)
	sorted := make([]*types.Subdomain, len(subdomains))
	copy(sorted, subdomains)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Confidence > sorted[j].Confidence
	})

	data := ReportData{
		Domain:          domain,
		ScanDate:        time.Now().Format("2006-01-02 15:04:05"),
		TotalSubdomains: len(subdomains),
		ValidatedCount:  stats.Validated,
		Subdomains:      sorted,
		Statistics:      stats,
	}

	// Generate HTML
	html := r.generateHTML(data)

	// Write to file
	filename := filepath.Join(outputDir, baseFilename+".html")
	if err := os.WriteFile(filename, []byte(html), 0644); err != nil {
		return err
	}

	r.logger.WithField("file", filename).Info("Generated HTML report")
	return nil
}

// calculateStatistics calculates report statistics
func (r *ReportGenerator) calculateStatistics(subdomains []*types.Subdomain) Statistics {
	stats := Statistics{
		Sources: make(map[string]int),
	}

	for _, subdomain := range subdomains {
		stats.TotalDiscovered++

		if subdomain.Validated {
			stats.Validated++
		}

		if subdomain.Confidence >= 0.7 {
			stats.HighConfidence++
		} else if subdomain.Confidence >= 0.4 {
			stats.MediumConfidence++
		} else {
			stats.LowConfidence++
		}

		if subdomain.HTTPStatus > 0 {
			stats.WithHTTP++
		}

		if subdomain.HTTPTitle != "" {
			stats.WithTitle++
		}

		for _, source := range subdomain.Sources {
			stats.Sources[source]++
		}
	}

	return stats
}

// generateHTML generates the HTML report
func (r *ReportGenerator) generateHTML(data ReportData) string {
	htmlTemplate := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>USR Report - {{.Domain}}</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            background: #f5f5f5;
            color: #333;
            line-height: 1.6;
        }
        .container { max-width: 1200px; margin: 0 auto; padding: 20px; }
        header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 30px;
            border-radius: 10px;
            margin-bottom: 30px;
            box-shadow: 0 4px 6px rgba(0,0,0,0.1);
        }
        h1 { font-size: 2em; margin-bottom: 10px; }
        .meta { opacity: 0.9; font-size: 0.9em; }
        .stats {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 20px;
            margin-bottom: 30px;
        }
        .stat-card {
            background: white;
            padding: 20px;
            border-radius: 8px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        .stat-card h3 {
            color: #667eea;
            font-size: 0.9em;
            text-transform: uppercase;
            margin-bottom: 10px;
        }
        .stat-card .value {
            font-size: 2em;
            font-weight: bold;
            color: #333;
        }
        table {
            width: 100%;
            background: white;
            border-radius: 8px;
            overflow: hidden;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        thead {
            background: #667eea;
            color: white;
        }
        th, td {
            padding: 12px;
            text-align: left;
            border-bottom: 1px solid #eee;
        }
        tbody tr:hover {
            background: #f9f9f9;
        }
        .badge {
            display: inline-block;
            padding: 4px 8px;
            border-radius: 4px;
            font-size: 0.8em;
            font-weight: bold;
        }
        .badge-validated { background: #10b981; color: white; }
        .badge-unvalidated { background: #ef4444; color: white; }
        .badge-high { background: #10b981; color: white; }
        .badge-medium { background: #f59e0b; color: white; }
        .badge-low { background: #ef4444; color: white; }
        .confidence-bar {
            width: 100px;
            height: 8px;
            background: #eee;
            border-radius: 4px;
            overflow: hidden;
            display: inline-block;
            margin-left: 8px;
        }
        .confidence-fill {
            height: 100%;
            background: linear-gradient(90deg, #ef4444 0%, #f59e0b 50%, #10b981 100%);
        }
    </style>
</head>
<body>
    <div class="container">
        <header>
            <h1>🔍 USR Subdomain Enumeration Report</h1>
            <div class="meta">
                <strong>Domain:</strong> {{.Domain}}<br>
                <strong>Scan Date:</strong> {{.ScanDate}}<br>
                <strong>Total Subdomains:</strong> {{.TotalSubdomains}} ({{.ValidatedCount}} validated)
            </div>
        </header>

        <div class="stats">
            <div class="stat-card">
                <h3>Total Discovered</h3>
                <div class="value">{{.Statistics.TotalDiscovered}}</div>
            </div>
            <div class="stat-card">
                <h3>Validated</h3>
                <div class="value">{{.Statistics.Validated}}</div>
            </div>
            <div class="stat-card">
                <h3>High Confidence</h3>
                <div class="value">{{.Statistics.HighConfidence}}</div>
            </div>
            <div class="stat-card">
                <h3>With HTTP</h3>
                <div class="value">{{.Statistics.WithHTTP}}</div>
            </div>
        </div>

        <table>
            <thead>
                <tr>
                    <th>Domain</th>
                    <th>Status</th>
                    <th>Confidence</th>
                    <th>IP Addresses</th>
                    <th>HTTP</th>
                    <th>Title</th>
                    <th>Sources</th>
                </tr>
            </thead>
            <tbody>
                {{range .Subdomains}}
                <tr>
                    <td><strong>{{.Domain}}</strong></td>
                    <td>
                        {{if .Validated}}
                            <span class="badge badge-validated">Validated</span>
                        {{else}}
                            <span class="badge badge-unvalidated">Unvalidated</span>
                        {{end}}
                    </td>
                    <td>
                        {{if ge .Confidence 0.7}}
                            <span class="badge badge-high">{{printf "%.2f" .Confidence}}</span>
                        {{else if ge .Confidence 0.4}}
                            <span class="badge badge-medium">{{printf "%.2f" .Confidence}}</span>
                        {{else}}
                            <span class="badge badge-low">{{printf "%.2f" .Confidence}}</span>
                        {{end}}
                        <div class="confidence-bar">
                            <div class="confidence-fill" style="width: {{printf "%.0f" (mul .Confidence 100)}}%"></div>
                        </div>
                    </td>
                    <td>{{range $i, $ip := .IPAddresses}}{{if $i}}, {{end}}{{$ip}}{{end}}</td>
                    <td>{{if .HTTPStatus}}{{.HTTPStatus}}{{else}}-{{end}}</td>
                    <td>{{if .HTTPTitle}}{{.HTTPTitle}}{{else}}-{{end}}</td>
                    <td>{{range $i, $source := .Sources}}{{if $i}}, {{end}}{{$source}}{{end}}</td>
                </tr>
                {{end}}
            </tbody>
        </table>
    </div>
</body>
</html>`

	tmpl, err := template.New("report").Funcs(template.FuncMap{
		"mul": func(a, b float64) float64 { return a * b },
	}).Parse(htmlTemplate)
	if err != nil {
		return fmt.Sprintf("<html><body>Error generating report: %v</body></html>", err)
	}

	var buf strings.Builder
	if err := tmpl.Execute(&buf, data); err != nil {
		return fmt.Sprintf("<html><body>Error executing template: %v</body></html>", err)
	}

	return buf.String()
}
