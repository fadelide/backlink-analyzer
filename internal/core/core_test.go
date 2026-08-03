package core

import (
	"bytes"
	"strings"
	"testing"

	"github.com/seo-tools-factory/backlink-analyzer/internal/models"
)

func TestLoadBacklinksFromCSV(t *testing.T) {
	csvData := `url,target url,anchor,link type,domain rating,spam score
https://example.com,https://target.com,Example,dofollow,50,10`
	reader := bytes.NewReader([]byte(csvData))
	backlinks, err := LoadBacklinksFromCSV(reader, "ahrefs")
	if err != nil {
		t.Fatalf("Failed to load backlinks: %v", err)
	}

	if len(backlinks) != 1 {
		t.Errorf("Expected 1 backlink, got %d", len(backlinks))
	}

	bl := backlinks[0]
	if bl.SourceURL != "https://example.com" {
		t.Errorf("Expected SourceURL to be 'https://example.com', got '%s'", bl.SourceURL)
	}
}

func TestAnalyzeBacklinkProfile(t *testing.T) {
	backlinks := []models.Backlink{
		{
			SourceURL:    "https://example.com",
			TargetURL:    "https://target.com",
			AnchorText:   "Example",
			IsDofollow:   true,
			Domain:       "example.com",
			DomainRating: 50,
			SpamScore:    10,
		},
		{
			SourceURL:    "https://spam.com",
			TargetURL:    "https://target.com",
			AnchorText:   "Spam",
			IsDofollow:   true,
			Domain:       "spam.com",
			DomainRating: 10,
			SpamScore:    80,
		},
	}

	result := AnalyzeBacklinkProfile(backlinks, "https://target.com")
	if result.TotalBacklinks != 2 {
		t.Errorf("Expected TotalBacklinks to be 2, got %d", result.TotalBacklinks)
	}
	if result.DofollowPercentage != 100 {
		t.Errorf("Expected DofollowPercentage to be 100, got %d", result.DofollowPercentage)
	}
	if result.ReferringDomains != 2 {
		t.Errorf("Expected ReferringDomains to be 2, got %d", result.ReferringDomains)
	}
	if len(result.ToxicLinks) != 1 {
		t.Errorf("Expected 1 toxic link, got %d", len(result.ToxicLinks))
	}
}

func TestGenerateDisavowFile(t *testing.T) {
	toxicLinks := []models.Backlink{
		{
			Domain: "spam.com",
		},
	}
	disavow := GenerateDisavowFile(toxicLinks)
	expected := "domain:spam.com\n"
	if disavow != expected {
		t.Errorf("Expected disavow file to contain '%s', got '%s'", expected, disavow)
	}
}