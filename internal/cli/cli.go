// Package cli provides the CLI interface for the Backlink Profile Analyzer.
package cli

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/seo-tools-factory/backlink-analyzer/internal/core"
	"github.com/seo-tools-factory/backlink-analyzer/internal/models"
	"github.com/spf13/cobra"
)

var (
	inputFile       string
	outputFormat    string
	spamThreshold   int
	minDomainRating int
	outputFile      string
	generateDisavow bool
)

// RootCmd is the root command for the backlink analyzer.
var RootCmd = &cobra.Command{
	Use:   "backlink-analyzer",
	Short: "Backlink Profile Analyzer - Analyze backlink profiles from CSV exports",
	Long: `Backlink Profile Analyzer is a Go CLI tool that analyzes backlink profiles 
from CSV exports (Ahrefs, Moz, Majestic, Google Search Console).

Features:
- Detect toxic links based on spam score and domain quality
- Analyze anchor text distribution
- Evaluate referring domain quality
- Track link growth trends
- Generate disavow file recommendations
- Support multiple output formats (JSON, CSV, table)

Examples:
  # Analyze an Ahrefs CSV export
  backlink-analyzer analyze --input ahrefs_export.csv

  # Analyze with custom thresholds
  backlink-analyzer analyze --input backlinks.csv --spam-threshold 40 --min-domain-rating 15

  # Output as JSON
  backlink-analyzer analyze --input backlinks.csv --output json

  # Generate disavow file
  backlink-analyzer analyze --input backlinks.csv --disavow --output-file disavow.txt`,
}

// AnalyzeCmd analyzes a backlink CSV file.
var AnalyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Analyze a backlink CSV file",
	Long: `Analyze a backlink CSV file from Ahrefs, Moz, Majestic, or Google Search Console.

The tool will automatically detect the CSV format based on the headers.

Supported formats:
- Ahrefs: Referring domains, Backlinks, URL Rating, Domain Rating
- Moz: Domain Authority, Page Authority, Spam Score
- Majestic: Trust Flow, Citation Flow, Topical Trust Flow
- Google Search Console: Source, Target, Anchor

Examples:
  # Analyze with default settings
  backlink-analyzer analyze --input backlinks.csv

  # Analyze with custom spam threshold
  backlink-analyzer analyze --input backlinks.csv --spam-threshold 50

  # Output as CSV
  backlink-analyzer analyze --input backlinks.csv --output csv --output-file report.csv`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Validate input
		if inputFile == "" {
			return fmt.Errorf("input file is required")
		}

		// Check if file exists
		if _, err := os.Stat(inputFile); os.IsNotExist(err) {
			return fmt.Errorf("input file not found: %s", inputFile)
		}

		// Create analyzer
		analyzer := core.NewAnalyzer()
		analyzer.SetSpamScoreThreshold(spamThreshold)
		analyzer.SetMinDomainRating(minDomainRating)
		analyzer.SetLogger(func(format string, args ...interface{}) {
			fmt.Fprintf(os.Stderr, "[INFO] "+format+"\n", args...)
		})

		// Perform analysis
		result, err := analyzer.Analyze(inputFile)
		if err != nil {
			return fmt.Errorf("analysis failed: %w", err)
		}

		// Output results
		if generateDisavow {
			if err := outputDisavow(result); err != nil {
				return fmt.Errorf("output disavow: %w", err)
			}
		} else {
			if err := outputResult(result, outputFormat, outputFile); err != nil {
				return fmt.Errorf("output result: %w", err)
			}
		}

		return nil
	},
}

func init() {
	RootCmd.AddCommand(AnalyzeCmd)

	AnalyzeCmd.Flags().StringVarP(&inputFile, "input", "i", "", "Input CSV file path")
	AnalyzeCmd.Flags().StringVarP(&outputFormat, "output", "o", "table", "Output format: table, json, csv")
	AnalyzeCmd.Flags().IntVar(&spamThreshold, "spam-threshold", 30, "Spam score threshold for toxic link classification")
	AnalyzeCmd.Flags().IntVar(&minDomainRating, "min-domain-rating", 20, "Minimum domain rating for quality classification")
	AnalyzeCmd.Flags().StringVarP(&outputFile, "output-file", "f", "", "Output file path (default: stdout)")
	AnalyzeCmd.Flags().BoolVarP(&generateDisavow, "disavow", "d", false, "Generate disavow file instead of analysis report")

	// Mark required flags
	AnalyzeCmd.MarkFlagRequired("input")
}

// outputResult outputs the analysis result in the specified format.
func outputResult(result *models.AnalysisResult, format, filePath string) error {
	var output io.Writer
	var file *os.File
	var err error

	if filePath != "" {
		file, err = os.Create(filePath)
		if err != nil {
			return fmt.Errorf("create output file: %w", err)
		}
		defer file.Close()
		output = file
	} else {
		output = os.Stdout
	}

	switch format {
	case "json":
		return outputJSON(result, output)
	case "csv":
		return outputCSV(result, output)
	case "table":
		return outputTable(result, output)
	default:
		return fmt.Errorf("unsupported output format: %s", format)
	}
}

// outputJSON outputs the result as JSON.
func outputJSON(result interface{}, output io.Writer) error {
	encoder := json.NewEncoder(output)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}

// outputCSV outputs the result as CSV.
func outputCSV(result *models.AnalysisResult, output io.Writer) error {
	writer := csv.NewWriter(output)
	defer writer.Flush()

	// Write header
	header := []string{
		"Source File",
		"Source Type",
		"Total Backlinks",
		"Total Referring Domains",
		"New Links (30d)",
		"Lost Links (30d)",
		"Avg Domain Rating",
		"Avg Spam Score",
		"Dofollow %",
		"Toxic Links",
		"Toxic %",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("write header: %w", err)
	}

	// Write data row
	record := []string{
		result.SourceFile,
		result.SourceType,
		fmt.Sprintf("%d", result.Metrics.TotalBacklinks),
		fmt.Sprintf("%d", result.Metrics.TotalReferringDomains),
		fmt.Sprintf("%d", result.Metrics.NewLinks30Days),
		fmt.Sprintf("%d", result.Metrics.LostLinks30Days),
		fmt.Sprintf("%.1f", result.Metrics.AvgDomainRating),
		fmt.Sprintf("%.1f", result.Metrics.AvgSpamScore),
		fmt.Sprintf("%.1f%%", result.Metrics.DofollowPercentage),
		fmt.Sprintf("%d", result.Metrics.ToxicLinks),
		fmt.Sprintf("%.1f%%", result.Metrics.ToxicPercentage),
	}
	if err := writer.Write(record); err != nil {
		return fmt.Errorf("write record: %w", err)
	}

	return nil
}

// outputTable outputs the result as a formatted table.
func outputTable(result *models.AnalysisResult, output io.Writer) error {
	fmt.Fprintf(output, "\n")
	fmt.Fprintf(output, "═══════════════════════════════════════════════════════════════\n")
	fmt.Fprintf(output, "  BACKLINK PROFILE ANALYSIS REPORT\n")
	fmt.Fprintf(output, "═══════════════════════════════════════════════════════════════\n")
	fmt.Fprintf(output, "\n")

	// Basic info
	fmt.Fprintf(output, "Source File:     %s\n", result.SourceFile)
	fmt.Fprintf(output, "Source Type:    %s\n", result.SourceType)
	fmt.Fprintf(output, "Analyzed At:    %s\n", result.AnalyzedAt.Format("2006-01-02 15:04:05"))
	fmt.Fprintf(output, "\n")

	// Metrics
	fmt.Fprintf(output, "┌─────────────────────────────────────────────────────────────┐\n")
	fmt.Fprintf(output, "│ OVERALL METRICS                                        │\n")
	fmt.Fprintf(output, "├─────────────────────────────────────────────────────────────┤\n")
	fmt.Fprintf(output, "│ Total Backlinks:            %-20d │\n", result.Metrics.TotalBacklinks)
	fmt.Fprintf(output, "│ Total Referring Domains:   %-20d │\n", result.Metrics.TotalReferringDomains)
	fmt.Fprintf(output, "│ New Links (30d):           %-20d │\n", result.Metrics.NewLinks30Days)
	fmt.Fprintf(output, "│ Lost Links (30d):          %-20d │\n", result.Metrics.LostLinks30Days)
	fmt.Fprintf(output, "│ Avg Domain Rating:         %-20.1f │\n", result.Metrics.AvgDomainRating)
	fmt.Fprintf(output, "│ Avg Spam Score:            %-20.1f │\n", result.Metrics.AvgSpamScore)
	fmt.Fprintf(output, "│ Dofollow Percentage:       %-20.1f%% │\n", result.Metrics.DofollowPercentage)
	fmt.Fprintf(output, "│ Toxic Links:               %-20d │\n", result.Metrics.ToxicLinks)
	fmt.Fprintf(output, "│ Toxic Percentage:          %-20.1f%% │\n", result.Metrics.ToxicPercentage)
	fmt.Fprintf(output, "└─────────────────────────────────────────────────────────────┘\n")
	fmt.Fprintf(output, "\n")

	// Top referring domains
	fmt.Fprintf(output, "┌─────────────────────────────────────────────────────────────┐\n")
	fmt.Fprintf(output, "│ TOP REFERRING DOMAINS (by backlink count)               │\n")
	fmt.Fprintf(output, "├─────────────────────────────────────────────────────────────┤\n")
	fmt.Fprintf(output, "│ %-30s │ %-6s │ %-6s │ %-6s │\n", "Domain", "Links", "DR", "Spam")
	fmt.Fprintf(output, "├─────────────────────────────────────────────────────────────┤\n")
	for i, rd := range result.TopReferringDomains {
		if i >= 10 {
			break
		}
		domain := rd.Domain
		if len(domain) > 28 {
			domain = domain[:28] + ".."
		}
		fmt.Fprintf(output, "│ %-30s │ %-6d │ %-6d │ %-6d │\n",
			domain, rd.BacklinkCount, rd.DomainRating, rd.SpamScore)
	}
	fmt.Fprintf(output, "└─────────────────────────────────────────────────────────────┘\n")
	fmt.Fprintf(output, "\n")

	// Anchor text distribution
	fmt.Fprintf(output, "┌─────────────────────────────────────────────────────────────┐\n")
	fmt.Fprintf(output, "│ TOP ANCHOR TEXTS (by frequency)                          │\n")
	fmt.Fprintf(output, "├─────────────────────────────────────────────────────────────┤\n")
	for i, at := range result.AnchorTexts {
		if i >= 10 {
			break
		}
		text := at.Text
		if len(text) > 40 {
			text = text[:40] + ".."
		}
		fmt.Fprintf(output, "│ %-45s %-5.1f%% │\n", text, at.Percentage)
	}
	fmt.Fprintf(output, "└─────────────────────────────────────────────────────────────┘\n")
	fmt.Fprintf(output, "\n")

	// Link growth trend
	if len(result.LinkGrowth) > 0 {
		fmt.Fprintf(output, "┌─────────────────────────────────────────────────────────────┐\n")
		fmt.Fprintf(output, "│ LINK GROWTH TREND (last 6 months)                       │\n")
		fmt.Fprintf(output, "├─────────────────────────────────────────────────────────────┤\n")
		fmt.Fprintf(output, "│ %-10s │ %-8s │ %-8s │ %-8s │ %-8s │\n", "Month", "New", "Lost", "Net", "Total")
		fmt.Fprintf(output, "├─────────────────────────────────────────────────────────────┤\n")
		for _, lg := range result.LinkGrowth {
			fmt.Fprintf(output, "│ %-10s │ %-8d │ %-8d │ %-8d │ %-8d │\n",
				lg.Month, lg.New, lg.Lost, lg.Net, lg.Total)
		}
		fmt.Fprintf(output, "└─────────────────────────────────────────────────────────────┘\n")
	}

	return nil
}

// outputDisavow outputs a disavow file.
func outputDisavow(result *models.AnalysisResult) error {
	var output io.Writer = os.Stdout

	if outputFile != "" {
		file, err := os.Create(outputFile)
		if err != nil {
			return fmt.Errorf("create disavow file: %w", err)
		}
		defer file.Close()
		output = file
	}

	// Write disavow file header
	fmt.Fprintln(output, "# Disavow file generated by Backlink Profile Analyzer")
	fmt.Fprintln(output, "# Generated on:", result.AnalyzedAt.Format("2006-01-02 15:04:05"))
	fmt.Fprintln(output, "# Source:", result.SourceFile)
	fmt.Fprintln(output, "# Spam score threshold:", result.Metrics.ToxicPercentage)
	fmt.Fprintln(output)

	// Write disavow entries
	for _, entry := range result.DisavowRecommendations {
		fmt.Fprintf(output, "%s: %s\n", entry.Type, entry.Target)
	}

	return nil
}

// Execute runs the CLI.
func Execute() {
	if err := RootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
