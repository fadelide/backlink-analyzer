package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seo-tools-factory/backlink-analyzer/internal/models"
)

// TestNewAnalyzer tests the NewAnalyzer function
func TestNewAnalyzer(t *testing.T) {
	a := NewAnalyzer()
	if a.SpamScoreThreshold != 30 {
		t.Errorf("Expected SpamScoreThreshold=30, got %d", a.SpamScoreThreshold)
	}
	if a.MinDomainRating != 20 {
		t.Errorf("Expected MinDomainRating=20, got %d", a.MinDomainRating)
	}
}

// TestSetSpamScoreThreshold tests the SetSpamScoreThreshold function
func TestSetSpamScoreThreshold(t *testing.T) {
	a := NewAnalyzer()
	a.SetSpamScoreThreshold(50)
	if a.SpamScoreThreshold != 50 {
		t.Errorf("Expected SpamScoreThreshold=50, got %d", a.SpamScoreThreshold)
	}
}

// TestSetMinDomainRating tests the SetMinDomainRating function
func TestSetMinDomainRating(t *testing.T) {
	a := NewAnalyzer()
	a.SetMinDomainRating(10)
	if a.MinDomainRating != 10 {
		t.Errorf("Expected MinDomainRating=10, got %d", a.MinDomainRating)
	}
}

// TestExtractDomain tests the extractDomain helper function
func TestExtractDomain(t *testing.T) {
	tests := []struct {
		url      string
		expected string
	}{
		{"https://example.com/page", "example.com"},
		{"http://example.com", "example.com"},
		{"example.com", "example.com"},
		{"https://sub.example.com/path", "sub.example.com"},
		{"", ""},
		{"not-a-url", "not-a-url"},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			result := extractDomain(tt.url)
			if result != tt.expected {
				t.Errorf("extractDomain(%q) = %q, want %q", tt.url, result, tt.expected)
			}
		})
	}
}

// TestParseDate tests the parseDate helper function
func TestParseDate(t *testing.T) {
	tests := []struct {
		input    string
		expected time.Time
	}{
		{"2024-01-15", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)},
		{"2024-01-15 10:30:00", time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC)},
		{"", time.Time{}},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := parseDate(tt.input)
			// Compare year, month, day for date-only strings
			if !result.Equal(tt.expected) && tt.input != "" {
				t.Errorf("parseDate(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

// TestParseInt tests the parseInt helper function
func TestParseInt(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"100", 100},
		{"50", 50},
		{"0", 0},
		{"", 0},
		{"invalid", 0},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := parseInt(tt.input)
			if result != tt.expected {
				t.Errorf("parseInt(%q) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}

// TestClassifyAnchorText tests the classifyAnchorText helper function
func TestClassifyAnchorText(t *testing.T) {
	tests := []struct {
		anchor   string
		expected string
	}{
		{"example.com", "naked_url"},        // Fixed: changed from "naked url" to "naked_url" (issue #1)
		{"http://example.com", "naked_url"}, // Fixed: changed from "naked url" to "naked_url" (issue #1)
		{"Example Brand", "branded"},
		{"Click here", "generic"},
		{"read more", "generic"},
		{"custom anchor text", "other"},
	}

	for _, tt := range tests {
		t.Run(tt.anchor, func(t *testing.T) {
			result := classifyAnchorText(tt.anchor)
			if result != tt.expected {
				t.Errorf("classifyAnchorText(%q) = %q, want %q", tt.anchor, result, tt.expected)
			}
		})
	}
}

// TestIsSpamURL tests the isSpamURL helper function
func TestIsSpamURL(t *testing.T) {
	tests := []struct {
		url      string
		expected bool
	}{
		{"http://spam-site.com/poker", true},
		{"http://example.com/viagra", true}, // Fixed: now returns true (issue #2)
		{"http://example.com/casino", true}, // Fixed: now returns true (issue #2)
		{"http://example.com/normal-page", false},
		{"http://example.com", false},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			result := isSpamURL(tt.url)
			if result != tt.expected {
				t.Errorf("isSpamURL(%q) = %v, want %v", tt.url, result, tt.expected)
			}
		})
	}
}

// TestDetectCSVFormat tests CSV format detection
func TestDetectCSVFormat(t *testing.T) {
	tests := []struct {
		headers  []string
		expected models.CSVFormat
	}{
		{
			headers:  []string{"Referring domains", "Backlinks", "URL Rating", "Domain Rating"},
			expected: models.CSVFormatAhrefs,
		},
		{
			headers:  []string{"Domain Authority", "Page Authority", "Spam Score"},
			expected: models.CSVFormatMoz,
		},
		{
			headers:  []string{"Trust Flow", "Citation Flow", "Topical Trust Flow"},
			expected: models.CSVFormatMajestic,
		},
		{
			headers:  []string{"Source", "Target", "Anchor"},
			expected: models.CSVFormatGSC,
		},
		{
			headers:  []string{"Column1", "Column2"},
			expected: models.CSVFormatUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(strings.Join(tt.headers, ","), func(t *testing.T) {
			result := models.DetectCSVFormat(tt.headers)
			if result != tt.expected {
				t.Errorf("DetectCSVFormat(%v) = %v, want %v", tt.headers, result, tt.expected)
			}
		})
	}
}

// TestCalculateMetrics tests the calculateMetrics function
func TestCalculateMetrics(t *testing.T) {
	a := NewAnalyzer()

	backlinks := []models.Backlink{
		{
			SourceURL:    "http://example.com/page1",
			TargetURL:    "http://example.com",
			DomainRating: 30,
			URLRating:    25,
			SpamScore:    5,
			FirstSeen:    time.Now().UTC().Add(-45 * 24 * time.Hour),
			LastSeen:     time.Now().UTC(),
			Dofollow:     true,
		},
		{
			SourceURL:    "http://example.com/page2",
			TargetURL:    "http://example.com",
			DomainRating: 40,
			URLRating:    35,
			SpamScore:    10,
			FirstSeen:    time.Now().UTC().Add(-15 * 24 * time.Hour),
			LastSeen:     time.Now().UTC(),
			Dofollow:     true,
		},
		{
			SourceURL:    "http://spam-site.com/page1",
			TargetURL:    "http://example.com",
			DomainRating: 5,
			URLRating:    5,
			SpamScore:    80,
			FirstSeen:    time.Now().UTC().Add(-10 * 24 * time.Hour),
			LastSeen:     time.Now().UTC(),
			Dofollow:     false,
		},
	}

	metrics := a.calculateMetrics(backlinks)

	if metrics.TotalBacklinks != 3 {
		t.Errorf("Expected TotalBacklinks=3, got %d", metrics.TotalBacklinks)
	}
	if metrics.TotalReferringDomains != 2 {
		t.Errorf("Expected TotalReferringDomains=2, got %d", metrics.TotalReferringDomains)
	}
	if metrics.ToxicLinks != 1 {
		t.Errorf("Expected ToxicLinks=1, got %d", metrics.ToxicLinks)
	}
}

// TestIdentifyToxicLinks tests the identifyToxicLinks function
func TestIdentifyToxicLinks(t *testing.T) {
	a := NewAnalyzer()

	backlinks := []models.Backlink{
		{
			SourceURL:    "http://example.com/page1",
			DomainRating: 30,
			SpamScore:    5,
		},
		{
			SourceURL:    "http://spam-site.com/page1",
			DomainRating: 5,
			SpamScore:    80,
		},
		{
			SourceURL:    "http://low-quality.com/page1",
			DomainRating: 10,
			SpamScore:    5,
		},
	}

	toxicLinks := a.identifyToxicLinks(backlinks)

	// Should identify links with spam score >= 30 OR domain rating < 20
	if len(toxicLinks) != 2 {
		t.Errorf("Expected 2 toxic links, got %d", len(toxicLinks))
	}
}

// TestAnalyzeAnchorTexts tests the analyzeAnchorTexts function
func TestAnalyzeAnchorTexts(t *testing.T) {
	a := NewAnalyzer()

	backlinks := []models.Backlink{
		{AnchorText: "Example Brand"},
		{AnchorText: "Click here"},
		{AnchorText: "http://example.com"},
		{AnchorText: "read more"},
		{AnchorText: "custom text"},
	}

	anchorTexts := a.analyzeAnchorTexts(backlinks)

	if len(anchorTexts) != 5 {
		t.Errorf("Expected 5 anchor texts, got %d", len(anchorTexts))
	}
}

// TestAnalyzeReferringDomains tests the analyzeReferringDomains function
func TestAnalyzeReferringDomains(t *testing.T) {
	a := NewAnalyzer()

	backlinks := []models.Backlink{
		{SourceURL: "http://example.com/page1", DomainRating: 30},
		{SourceURL: "http://example.com/page2", DomainRating: 40},
		{SourceURL: "http://good-site.com/page1", DomainRating: 50},
	}

	domains := a.analyzeReferringDomains(backlinks)

	if len(domains) != 2 {
		t.Errorf("Expected 2 referring domains, got %d", len(domains))
	}
}

// TestCalculateLinkGrowth tests the calculateLinkGrowth function
func TestCalculateLinkGrowth(t *testing.T) {
	a := NewAnalyzer()

	now := time.Now().UTC()
	backlinks := []models.Backlink{
		{FirstSeen: now.Add(-60 * 24 * time.Hour)}, // 60 days ago
		{FirstSeen: now.Add(-30 * 24 * time.Hour)}, // 30 days ago
		{FirstSeen: now.Add(-15 * 24 * time.Hour)}, // 15 days ago
		{FirstSeen: now.Add(-7 * 24 * time.Hour)},  // 7 days ago
	}

	growth := a.calculateLinkGrowth(backlinks)

	// Should have growth data for recent months
	if len(growth) == 0 {
		t.Error("Expected link growth data, got empty")
	}
}

// TestGenerateDisavowRecommendations tests the generateDisavowRecommendations function
func TestGenerateDisavowRecommendations(t *testing.T) {
	a := NewAnalyzer()

	toxicLinks := []models.Backlink{
		{SourceURL: "http://spam-site.com/page1"},
		{SourceURL: "http://spam-site.com/page2"},
		{SourceURL: "http://bad-domain.com/page1"},
	}

	recommendations := a.generateDisavowRecommendations(toxicLinks)

	if len(recommendations) != 2 {
		t.Errorf("Expected 2 disavow recommendations (one per domain), got %d", len(recommendations))
	}
}

// TestParseCSV tests CSV parsing with a temporary file
func TestParseCSV(t *testing.T) {
	a := NewAnalyzer()

	// Create a temporary CSV file
	tmpDir := t.TempDir()
	csvFile := filepath.Join(tmpDir, "test.csv")

	// Write test CSV data (Ahrefs format)
	csvData := "Referring domains,Backlinks,URL Rating,Domain Rating,Source URL,Target URL,Anchor,First seen,Last seen,Status,Dofollow,Spam Score\n" +
		"example.com,100,25,30,http://example.com/page1,http://example.com,Example Brand,2024-01-01,2024-01-15,active,yes,5\n"

	if err := os.WriteFile(csvFile, []byte(csvData), 0644); err != nil {
		t.Fatalf("Failed to write test CSV: %v", err)
	}

	// Detect format
	csvFormat, headers, err := a.detectCSVFormat(csvFile)
	if err != nil {
		t.Fatalf("Failed to detect CSV format: %v", err)
	}

	if csvFormat != models.CSVFormatAhrefs {
		t.Errorf("Expected CSVFormatAhrefs, got %v", csvFormat)
	}

	// Parse CSV
	backlinks, err := a.parseCSV(csvFile, csvFormat, headers)
	if err != nil {
		t.Fatalf("Failed to parse CSV: %v", err)
	}

	if len(backlinks) != 1 {
		t.Errorf("Expected 1 backlink, got %d", len(backlinks))
	}

	if backlinks[0].SourceURL != "http://example.com/page1" {
		t.Errorf("Expected SourceURL='http://example.com/page1', got '%s'", backlinks[0].SourceURL)
	}
	// Verify Spam Score is parsed (issue #3)
	if backlinks[0].SpamScore != 5 {
		t.Errorf("Expected SpamScore=5, got %d", backlinks[0].SpamScore)
	}
}

// TestParseCSVAllFormats tests CSV parsing for all supported formats
func TestParseCSVAllFormats(t *testing.T) {
	a := NewAnalyzer()

	formats := []struct {
		name    string
		headers []string
		data    []string
	}{
		{
			name:    "Ahrefs",
			headers: []string{"Referring domains", "Backlinks", "URL Rating", "Domain Rating", "Source URL", "Target URL", "Anchor", "Spam Score"},
			data:    []string{"100,50,25,30,http://example.com,http://target.com,Example Brand,10"},
		},
		{
			name:    "Moz",
			headers: []string{"Domain Authority", "Page Authority", "Spam Score", "Source URL", "Target URL", "Anchor Text"},
			data:    []string{"30,25,5,http://example.com,http://target.com,Example Brand"},
		},
		{
			name:    "Majestic",
			headers: []string{"Trust Flow", "Citation Flow", "SourceURL", "TargetURL", "AnchorText"},
			data:    []string{"25,30,http://example.com,http://target.com,Example Brand"},
		},
		{
			name:    "GSC",
			headers: []string{"Source", "Target", "Anchor"},
			data:    []string{"http://example.com,http://target.com,Example Brand"},
		},
	}

	for _, f := range formats {
		t.Run(f.name, func(t *testing.T) {
			// Create temporary CSV file
			tmpDir := t.TempDir()
			csvFile := filepath.Join(tmpDir, "test.csv")

			// Write CSV data
			var sb strings.Builder
			sb.WriteString(strings.Join(f.headers, ",") + "\n")
			sb.WriteString(f.data[0] + "\n")

			if err := os.WriteFile(csvFile, []byte(sb.String()), 0644); err != nil {
				t.Fatalf("Failed to write test CSV: %v", err)
			}

			// Detect and parse
			csvFormat, headers, err := a.detectCSVFormat(csvFile)
			if err != nil {
				t.Fatalf("Failed to detect CSV format: %v", err)
			}

			backlinks, err := a.parseCSV(csvFile, csvFormat, headers)
			if err != nil {
				t.Fatalf("Failed to parse CSV: %v", err)
			}

			if len(backlinks) != 1 {
				t.Errorf("Expected 1 backlink, got %d", len(backlinks))
			}
			// For Ahrefs format, verify Spam Score is parsed (issue #3)
			if f.name == "Ahrefs" && backlinks[0].SpamScore != 10 {
				t.Errorf("Expected SpamScore=10 for Ahrefs format, got %d", backlinks[0].SpamScore)
			}
		})
	}
}

// TestAnalyzeEndToEnd tests the complete Analyze function
func TestAnalyzeEndToEnd(t *testing.T) {
	a := NewAnalyzer()

	// Create a temporary CSV file
	tmpDir := t.TempDir()
	csvFile := filepath.Join(tmpDir, "test.csv")

	// Write test CSV data (Ahrefs format)
	csvData := "Referring domains,Backlinks,URL Rating,Domain Rating,Source URL,Target URL,Anchor,First seen,Last seen,Status,Dofollow,Spam Score\n" +
		"example.com,100,25,30,http://example.com/page1,http://example.com,Example Brand,2024-01-01,2024-01-15,active,yes,5\n" +
		"good-site.com,50,20,25,http://good-site.com/page1,http://example.com,Click here,2024-01-02,2024-01-16,active,yes,10\n" +
		"spam-site.com,10,5,5,http://spam-site.com/page1,http://example.com,Viagra,2024-01-03,2024-01-17,active,no,80\n"

	if err := os.WriteFile(csvFile, []byte(csvData), 0644); err != nil {
		t.Fatalf("Failed to write test CSV: %v", err)
	}

	// Analyze
	result, err := a.Analyze(csvFile)
	if err != nil {
		t.Fatalf("Failed to analyze: %v", err)
	}

	// Verify results
	if result.Metrics.TotalBacklinks != 3 {
		t.Errorf("Expected TotalBacklinks=3, got %d", result.Metrics.TotalBacklinks)
	}
	if result.Metrics.TotalReferringDomains != 3 {
		t.Errorf("Expected TotalReferringDomains=3, got %d", result.Metrics.TotalReferringDomains)
	}
	if result.Metrics.ToxicLinks != 1 {
		t.Errorf("Expected ToxicLinks=1, got %d", result.Metrics.ToxicLinks)
	}
	if result.SourceType != "ahrefs" {
		t.Errorf("Expected SourceType='ahrefs', got '%s'", result.SourceType)
	}
	// Verify toxic links include the spam URL (issue #2)
	if len(result.ToxicLinks) != 1 {
		t.Errorf("Expected 1 toxic link, got %d", len(result.ToxicLinks))
	}
	if !strings.Contains(result.ToxicLinks[0].SourceURL, "spam-site.com") {
		t.Errorf("Expected toxic link to be from spam-site.com, got %s", result.ToxicLinks[0].SourceURL)
	}
}
