package models

import (
	"testing"
	"time"
)

func TestDetectCSVFormat(t *testing.T) {
	tests := []struct {
		name     string
		headers  []string
		expected CSVFormat
	}{
		{
			name:     "Ahrefs format",
			headers:  []string{"Referring domains", "Backlinks", "URL Rating", "Domain Rating"},
			expected: CSVFormatAhrefs,
		},
		{
			name:     "Moz format",
			headers:  []string{"Domain Authority", "Page Authority", "Spam Score"},
			expected: CSVFormatMoz,
		},
		{
			name:     "Majestic format",
			headers:  []string{"Trust Flow", "Citation Flow", "Topical Trust Flow"},
			expected: CSVFormatMajestic,
		},
		{
			name:     "GSC format",
			headers:  []string{"Source", "Target", "Anchor"},
			expected: CSVFormatGSC,
		},
		{
			name:     "Unknown format",
			headers:  []string{"Column1", "Column2", "Column3"},
			expected: CSVFormatUnknown,
		},
		{
			name:     "Empty headers",
			headers:  []string{},
			expected: CSVFormatUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DetectCSVFormat(tt.headers)
			if result != tt.expected {
				t.Errorf("DetectCSVFormat() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCSVFormatString(t *testing.T) {
	tests := []struct {
		format   CSVFormat
		expected string
	}{
		{CSVFormatUnknown, "unknown"},
		{CSVFormatAhrefs, "ahrefs"},
		{CSVFormatMoz, "moz"},
		{CSVFormatMajestic, "majestic"},
		{CSVFormatGSC, "gsc"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := tt.format.String()
			if result != tt.expected {
				t.Errorf("String() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestParseCSVFormat(t *testing.T) {
	tests := []struct {
		input    string
		expected CSVFormat
	}{
		{"ahrefs", CSVFormatAhrefs},
		{"Ahrefs", CSVFormatAhrefs},
		{"AHREFS", CSVFormatAhrefs},
		{"moz", CSVFormatMoz},
		{"Moz", CSVFormatMoz},
		{"MOZ", CSVFormatMoz},
		{"majestic", CSVFormatMajestic},
		{"Majestic", CSVFormatMajestic},
		{"MAJESTIC", CSVFormatMajestic},
		{"gsc", CSVFormatGSC},
		{"GSC", CSVFormatGSC},
		{"Google Search Console", CSVFormatGSC},
		{"unknown", CSVFormatUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := ParseCSVFormat(tt.input)
			if result != tt.expected {
				t.Errorf("ParseCSVFormat() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestBacklinkStruct(t *testing.T) {
	now := time.Now().UTC()
	backlink := Backlink{
		SourceURL:    "https://example.com/page1",
		TargetURL:    "https://my-site.com/page2",
		AnchorText:   "Example anchor",
		FirstSeen:    now,
		LastSeen:     now,
		Status:       "live",
		DomainRating: 50,
		URLRating:    30,
		SpamScore:    5,
		Dofollow:     true,
	}

	if backlink.SourceURL != "https://example.com/page1" {
		t.Errorf("SourceURL = %v, want %v", backlink.SourceURL, "https://example.com/page1")
	}
	if backlink.TargetURL != "https://my-site.com/page2" {
		t.Errorf("TargetURL = %v, want %v", backlink.TargetURL, "https://my-site.com/page2")
	}
	if backlink.AnchorText != "Example anchor" {
		t.Errorf("AnchorText = %v, want %v", backlink.AnchorText, "Example anchor")
	}
	if !backlink.Dofollow {
		t.Error("Dofollow should be true")
	}
	if backlink.DomainRating != 50 {
		t.Errorf("DomainRating = %v, want %v", backlink.DomainRating, 50)
	}
}

func TestReferringDomainStruct(t *testing.T) {
	now := time.Now().UTC()
	rd := ReferringDomain{
		Domain:        "example.com",
		BacklinkCount: 100,
		DomainRating:  75,
		SpamScore:     3,
		FirstSeen:     now,
		LastSeen:      now,
		IsActive:      true,
		Categories:    []string{"Technology", "SEO"},
		Country:       "US",
	}

	if rd.Domain != "example.com" {
		t.Errorf("Domain = %v, want %v", rd.Domain, "example.com")
	}
	if rd.BacklinkCount != 100 {
		t.Errorf("BacklinkCount = %v, want %v", rd.BacklinkCount, 100)
	}
	if !rd.IsActive {
		t.Error("IsActive should be true")
	}
}

func TestAnchorTextStruct(t *testing.T) {
	at := AnchorText{
		Text:       "SEO Tools",
		Count:      50,
		Percentage: 25.5,
		Type:       "branded",
	}

	if at.Text != "SEO Tools" {
		t.Errorf("Text = %v, want %v", at.Text, "SEO Tools")
	}
	if at.Count != 50 {
		t.Errorf("Count = %v, want %v", at.Count, 50)
	}
	if at.Percentage != 25.5 {
		t.Errorf("Percentage = %v, want %v", at.Percentage, 25.5)
	}
	if at.Type != "branded" {
		t.Errorf("Type = %v, want %v", at.Type, "branded")
	}
}

func TestLinkMetricsStruct(t *testing.T) {
	metrics := LinkMetrics{
		TotalBacklinks:        1000,
		TotalReferringDomains: 200,
		NewLinks30Days:        50,
		LostLinks30Days:       10,
		AvgDomainRating:       45.5,
		AvgSpamScore:          12.3,
		DofollowPercentage:    85.5,
		ToxicLinks:            25,
		ToxicPercentage:       2.5,
	}

	if metrics.TotalBacklinks != 1000 {
		t.Errorf("TotalBacklinks = %v, want %v", metrics.TotalBacklinks, 1000)
	}
	if metrics.TotalReferringDomains != 200 {
		t.Errorf("TotalReferringDomains = %v, want %v", metrics.TotalReferringDomains, 200)
	}
	if metrics.AvgDomainRating != 45.5 {
		t.Errorf("AvgDomainRating = %v, want %v", metrics.AvgDomainRating, 45.5)
	}
}

func TestDisavowEntryStruct(t *testing.T) {
	entry := DisavowEntry{
		Target:    "spam-site.com",
		Type:      "domain",
		Reason:    "High spam score",
		SpamScore: 80,
	}

	if entry.Target != "spam-site.com" {
		t.Errorf("Target = %v, want %v", entry.Target, "spam-site.com")
	}
	if entry.Type != "domain" {
		t.Errorf("Type = %v, want %v", entry.Type, "domain")
	}
	if entry.SpamScore != 80 {
		t.Errorf("SpamScore = %v, want %v", entry.SpamScore, 80)
	}
}

func TestAnalysisResultStruct(t *testing.T) {
	now := time.Now().UTC()
	result := AnalysisResult{
		SourceFile: "test.csv",
		SourceType: "ahrefs",
		AnalyzedAt: now,
		Metrics: LinkMetrics{
			TotalBacklinks: 100,
		},
		TopReferringDomains:    []ReferringDomain{},
		AnchorTexts:            []AnchorText{},
		ToxicLinks:             []Backlink{},
		DisavowRecommendations: []DisavowEntry{},
		LinkGrowth: []struct {
			Month string `json:"month"`
			New   int    `json:"new"`
			Lost  int    `json:"lost"`
			Net   int    `json:"net"`
			Total int    `json:"total"`
		}{},
	}

	if result.SourceFile != "test.csv" {
		t.Errorf("SourceFile = %v, want %v", result.SourceFile, "test.csv")
	}
	if result.SourceType != "ahrefs" {
		t.Errorf("SourceType = %v, want %v", result.SourceType, "ahrefs")
	}
}
