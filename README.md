# Backlink Profile Analyzer

A high-performance Go CLI tool for analyzing backlink profiles from CSV exports (Ahrefs, Moz, Majestic, Google Search Console).

## Features

- **Multi-Format Support**: Automatically detects and parses CSV exports from:
  - Ahrefs (Referring domains, Backlinks, URL Rating, Domain Rating)
  - Moz (Domain Authority, Page Authority, Spam Score)
  - Majestic (Trust Flow, Citation Flow, Topical Trust Flow)
  - Google Search Console (Source, Target, Anchor)

- **Toxic Link Detection**: Identifies potentially harmful links based on:
  - Configurable spam score thresholds
  - Domain rating/authority thresholds
  - Known spam URL patterns

- **Comprehensive Analysis**:
  - Anchor text distribution analysis
  - Referring domain quality scoring
  - Link growth trend tracking
  - Dofollow vs nofollow ratio

- **Disavow File Generation**: Creates Google-compatible disavow files with recommendations

- **Multiple Output Formats**: JSON, CSV, and formatted table output

- **High Performance**: Efficiently processes large CSV files (100k+ rows)

## Installation

### From Source

```bash
git clone https://github.com/seo-tools-factory/backlink-analyzer.git
cd backlink-analyzer
go build -o backlink-analyzer ./cmd/backlink-analyzer
go install ./cmd/backlink-analyzer
```

### Using Go Install

```bash
go install github.com/seo-tools-factory/backlink-analyzer/cmd/backlink-analyzer@latest
```

## Usage

### Basic Analysis

```bash
# Analyze a backlink CSV file
backlink-analyzer analyze --input backlinks.csv

# Analyze with custom thresholds
backlink-analyzer analyze --input ahrefs_export.csv --spam-threshold 40 --min-domain-rating 15
```

### Output Formats

```bash
# Output as JSON
backlink-analyzer analyze --input backlinks.csv --output json

# Output as CSV
backlink-analyzer analyze --input backlinks.csv --output csv --output-file report.csv

# Output as formatted table (default)
backlink-analyzer analyze --input backlinks.csv --output table
```

### Generate Disavow File

```bash
# Generate disavow file for toxic links
backlink-analyzer analyze --input backlinks.csv --disavow --output-file disavow.txt
```

### Full Command Reference

```bash
backlink-analyzer [command]

Available Commands:
  analyze   Analyze a backlink CSV file
  help     Help about any command

Flags:
  -h, --help           help for backlink-analyzer
  -v, --version        version for backlink-analyzer

Use "backlink-analyzer [command] --help" for more information about a command.
```

#### Analyze Command

```bash
backlink-analyzer analyze [flags]

Flags:
  -i, --input string            Input CSV file path (required)
  -o, --output string           Output format: table, json, csv (default "table")
  -f, --output-file string      Output file path (default: stdout)
  -d, --disavow                 Generate disavow file instead of analysis report
  -s, --spam-threshold int      Spam score threshold for toxic link classification (default 30)
  -m, --min-domain-rating int   Minimum domain rating for quality classification (default 20)
  -h, --help                    help for analyze
```

## Supported CSV Formats

### Ahrefs Export
The tool automatically detects Ahrefs CSV exports with headers like:
- Referring domains
- Backlinks
- URL Rating
- Domain Rating
- Anchor
- First seen
- Last seen
- Dofollow

### Moz Export
Detected by headers:
- Domain Authority
- Page Authority
- Spam Score
- Anchor Text
- Source URL
- Target URL

### Majestic Export
Detected by headers:
- Trust Flow
- Citation Flow
- Topical Trust Flow
- SourceURL
- TargetURL
- AnchorText

### Google Search Console Links
Detected by headers:
- Source
- Target
- Anchor

## Sample Output

### Table Format

```
=================================================================================
  BACKLINK PROFILE ANALYSIS REPORT
=================================================================================

Source File:     ahrefs_backlinks.csv
Source Type:    ahrefs
Analyzed At:    2026-07-30 10:00:00

+-----------------------------------------------------------------+
| OVERALL METRICS                                        |
+-----------------------------------------------------------------+
| Total Backlinks:            15423                               |
| Total Referring Domains:   2345                                |
| New Links (30d):           123                                 |
| Lost Links (30d):          45                                  |
| Avg Domain Rating:         45.2                                |
| Avg Spam Score:            12.5                                |
| Dofollow Percentage:       87.3%                               |
| Toxic Links:               342                                 |
| Toxic Percentage:          2.2%                                |
+-----------------------------------------------------------------+

+-----------------------------------------------------------------+
| TOP REFERRING DOMAINS (by backlink count)               |
+-----------------------------------------------------------------+
| Domain                          | Links  | DR   | Spam |
+-----------------------------------------------------------------+
| example.com                     | 1234   | 85   | 5    |
| another-site.net                | 876    | 72   | 3    |
| blog.example.org                | 654    | 68   | 2    |
+-----------------------------------------------------------------+

+-----------------------------------------------------------------+
| TOP ANCHOR TEXTS (by frequency)                          |
+-----------------------------------------------------------------+
| SEO Tools Factory                              15.2%    |
| click here                                     8.3%     |
| https://seo-tools-factory.com                  5.7%     |
+-----------------------------------------------------------------+

+-----------------------------------------------------------------+
| LINK GROWTH TREND (last 6 months)                       |
+-----------------------------------------------------------------+
| Month      | New    | Lost  | Net    | Total  |
+-----------------------------------------------------------------+
| 2026-01    | 500    | 100   | 400    | 15000  |
| 2026-02    | 450    | 80    | 370    | 15370  |
| 2026-03    | 600    | 120   | 480    | 15850  |
+-----------------------------------------------------------------+
```

### JSON Format

```json
{
  "source_file": "ahrefs_backlinks.csv",
  "source_type": "ahrefs",
  "analyzed_at": "2026-07-30T10:00:00Z",
  "metrics": {
    "total_backlinks": 15423,
    "total_referring_domains": 2345,
    "new_links_30d": 123,
    "lost_links_30d": 45,
    "avg_domain_rating": 45.2,
    "avg_spam_score": 12.5,
    "dofollow_percentage": 87.3,
    "toxic_links": 342,
    "toxic_percentage": 2.2
  },
  "top_referring_domains": [
    {
      "domain": "example.com",
      "backlink_count": 1234,
      "domain_rating": 85,
      "spam_score": 5,
      "first_seen": "2026-01-15T00:00:00Z",
      "last_seen": "2026-07-30T00:00:00Z",
      "is_active": true
    }
  ],
  "anchor_texts": [
    {
      "text": "SEO Tools Factory",
      "count": 2345,
      "percentage": 15.2,
      "type": "branded"
    }
  ],
  "toxic_links": [...],
  "disavow_recommendations": [...],
  "link_growth": [...]
}
```

### Disavow File Format

```
# Disavow file generated by Backlink Profile Analyzer
# Generated on: 2026-07-30 10:00:00
# Source: ahrefs_backlinks.csv
# Spam score threshold: 2.2%

domain:spam-site.com
domain:low-quality-links.net
domain:pbn-network.xyz
```

## Configuration

The tool uses sensible defaults but can be customized with command-line flags:

- **Spam Score Threshold**: Links with spam score >= this value are flagged as toxic (default: 30)
- **Minimum Domain Rating**: Domains with rating < this value are flagged as low quality (default: 20)

## Performance

The tool is optimized for processing large backlink datasets:
- Efficient CSV parsing with streaming
- Memory-efficient processing (handles 100k+ rows)
- Concurrent processing where applicable
- Progress reporting for large files

## Error Handling

The tool handles various edge cases:
- Malformed CSV files (skips invalid rows with warnings)
- Missing or unexpected columns (best-effort parsing)
- Empty files
- Permission errors
- Various date formats

## Project Structure

```
backlink-analyzer/
├── README.md              # This file
├── LICENSE                # MIT License
├── .gitignore             # Git ignore rules
├── go.mod                 # Go module definition
├── go.sum                 # Go dependencies checksum
├── cmd/
│   └── backlink-analyzer/
│       └── main.go        # Entry point
├── internal/
│   ├── cli/
│   │   └── cli.go         # CLI interface (cobra)
│   ├── core/
│   │   └── core.go        # Analysis engine
│   └── models/
│       └── models.go      # Data models
├── pkg/                   # Public API (future)
└── tests/                 # Unit tests
    ├── cli_test.go
    ├── core_test.go
    └── models_test.go
```

## Building

```bash
# Build for current platform
go build -o backlink-analyzer ./cmd/backlink-analyzer

# Build for Linux amd64
go build -o backlink-analyzer-linux -ldflags="-s -w" GOOS=linux GOARCH=amd64 ./cmd/backlink-analyzer

# Build for Windows amd64
go build -o backlink-analyzer.exe -ldflags="-s -w" GOOS=windows GOARCH=amd64 ./cmd/backlink-analyzer

# Build for macOS
go build -o backlink-analyzer-mac -ldflags="-s -w" GOOS=darwin GOARCH=amd64 ./cmd/backlink-analyzer
```

## Running Tests

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests with coverage
go test -cover ./...

# Run specific test package
go test ./internal/core/
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/your-feature`)
3. Commit your changes (`git commit -am 'Add some feature'`)
4. Push to the branch (`git push origin feature/your-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
