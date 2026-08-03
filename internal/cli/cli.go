package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/seo-tools-factory/backlink-analyzer/internal/core"
	"github.com/spf13/cobra"
)

// NewRootCmd creates the root command for the backlink analyzer.
func NewRootCmd() *cobra.Command {
	var (
		filePath   string
		targetURL  string
		outputFmt  string
		disavowFile string
	)

	cmd := &cobra.Command{
		Use:   "backlink-analyzer",
		Short: "A Go CLI tool to analyze backlink profiles from CSV exports",
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := os.Open(filePath)
			if err != nil {
				return fmt.Errorf("failed to open file: %w", err)
			}
			defer file.Close()

			// Determine provider from file name or extension
			provider := "ahrefs" // default
			if strings.Contains(strings.ToLower(filePath), "semrush") {
				provider = "semrush"
			} else if strings.Contains(strings.ToLower(filePath), "moz") {
				provider = "moz"
			} else if strings.Contains(strings.ToLower(filePath), "screamingfrog") {
				provider = "screamingfrog"
			}

			backlinks, err := core.LoadBacklinksFromCSV(file, provider)
			if err != nil {
				return fmt.Errorf("failed to load backlinks: %w", err)
			}

			result := core.AnalyzeBacklinkProfile(backlinks, targetURL)

			switch outputFmt {
			case "json":
				jsonData, err := json.MarshalIndent(result, "", "  ")
				if err != nil {
					return fmt.Errorf("failed to marshal result: %w", err)
				}
				fmt.Println(string(jsonData))
			case "csv":
				fmt.Println("TotalBacklinks,DofollowPercentage,ReferringDomains,ToxicLinksCount")
				fmt.Printf("%d,%d,%d,%d\\n", result.TotalBacklinks, result.DofollowPercentage, result.ReferringDomains, len(result.ToxicLinks))
			default:
				fmt.Printf("Backlink Profile Analysis for %s\\n", targetURL)
				fmt.Printf("Total Backlinks: %d\\n", result.TotalBacklinks)
				fmt.Printf("Dofollow Percentage: %d%%\\n", result.DofollowPercentage)
				fmt.Printf("Referring Domains: %d\\n", result.ReferringDomains)
				fmt.Printf("Toxic Links: %d\\n", len(result.ToxicLinks))
			}

			if disavowFile != "" {
				disavowContent := core.GenerateDisavowFile(result.ToxicLinks)
				err = os.WriteFile(disavowFile, []byte(disavowContent), 0644)
				if err != nil {
					return fmt.Errorf("failed to write disavow file: %w", err)
				}
				fmt.Printf("Disavow file written to %s\\n", disavowFile)
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&filePath, "file", "f", "", "Path to the backlinks CSV file")
	cmd.Flags().StringVarP(&targetURL, "target", "t", "", "Target URL to analyze")
	cmd.Flags().StringVarP(&outputFmt, "output", "o", "text", "Output format (text, json, csv)")
	cmd.Flags().StringVarP(&disavowFile, "disavow", "d", "", "Generate a disavow file for toxic links")

	cmd.MarkFlagRequired("file")
	cmd.MarkFlagRequired("target")

	return cmd
}