# Backlink Profile Analyzer

A Go CLI tool to analyze backlink profiles from CSV exports (Ahrefs, SEMrush, Moz, Screaming Frog).

## Features
- Load backlinks from CSV files (Ahrefs, SEMrush, Moz, Screaming Frog)
- Analyze backlink profiles for a target URL
- Calculate key metrics: Total backlinks, Dofollow %, Referring domains, Toxic links
- Generate disavow files for toxic links
- Output formats: text, JSON, CSV

## Installation
```sh
go install github.com/seo-tools-factory/backlink-analyzer/cmd/backlink-analyzer@latest
```

## Usage
```sh
backlink-analyzer --file backlinks.csv --target "https://example.com"
```

### Flags
- `-f, --file`: Path to the backlinks CSV file (required)
- `-t, --target`: Target URL to analyze (required)
- `-o, --output`: Output format (text, json, csv) (default: text)
- `-d, --disavow`: Generate a disavow file for toxic links

## Example Output
```
Backlink Profile Analysis for https://example.com
Total Backlinks: 1000
Dofollow Percentage: 65%
Referring Domains: 250
Toxic Links: 42
```

## CSV Formats Supported
| Provider       | Required Columns                                                                 |
|----------------|----------------------------------------------------------------------------------|
| Ahrefs         | URL, Domain Rating, Target URL, Anchor, Link Type, Spam Score                   |
| SEMrush        | Source URL, Target URL, Anchor Text, Link Type                                   |
| Moz            | URL, Target, Anchor Text, Spam Score, PA, DA, Follow                             |
| Screaming Frog | Source, Destination, Type, Follow, Anchor Text                                   |

## Disavow File Generation
To generate a disavow file for toxic links:
```sh
backlink-analyzer --file backlinks.csv --target "https://example.com" --disavow disavow.txt
```

## License
MIT