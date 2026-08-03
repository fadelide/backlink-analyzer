package models

import (
	"testing"
)

func TestBacklinkStruct(t *testing.T) {
	bl := Backlink{
		SourceURL:    "https://example.com",
		TargetURL:    "https://target.com",
		AnchorText:   "Example",
		IsDofollow:   true,
		Domain:       "example.com",
		DomainRating: 50,
		SpamScore:    10,
	}

	if bl.SourceURL != "https://example.com" {
		t.Errorf("Expected SourceURL to be 'https://example.com', got '%s'", bl.SourceURL)
	}
}

func TestAnalysisResultStruct(t *testing.T) {
	ar := AnalysisResult{
		TotalBacklinks:     100,
		DofollowPercentage: 60,
		ReferringDomains:   50,
		ToxicLinks:         []Backlink{},
	}

	if ar.TotalBacklinks != 100 {
		t.Errorf("Expected TotalBacklinks to be 100, got %d", ar.TotalBacklinks)
	}
}