// Package models defines the data models for the Backlink Profile Analyzer.
package models

import (
	"time"
)

// Backlink represents a single backlink from a CSV export.
type Backlink struct {
	// Source URL (the page linking to us)
	SourceURL string `json:"source_url" csv:"Source URL"`
	// Target URL (our page being linked to)
	TargetURL string `json:"target_url" csv:"Target URL"`
	// Anchor text used in the link
	AnchorText string `json:"anchor_text" csv:"Anchor"`
	// Date the link was first discovered
	FirstSeen time.Time `json:"first_seen" csv:"First seen"`
	// Date the link was last seen
	LastSeen time.Time `json:"last_seen" csv:"Last seen"`
	// Link status (live, lost, new)
	Status string `json:"status" csv:"Status"`
	// Domain Rating (Ahrefs) or Domain Authority (Moz)
	DomainRating int `json:"domain_rating" csv:"Domain Rating"`
	// URL Rating (Ahrefs) or Page Authority (Moz)
	URLRating int `json:"url_rating" csv:"URL Rating"`
	// Spam Score (Moz) or similar metric
	SpamScore int `json:"spam_score" csv:"Spam Score"`
	// Whether the link is dofollow or nofollow
	Dofollow bool `json:"dofollow" csv:"Dofollow"`
	// Link type (text, image, etc.)
	LinkType string `json:"link_type" csv:"Link Type"`
	// IP address of the source
	SourceIP string `json:"source_ip" csv:"Source IP"`
	// Country of the source
	Country string `json:"country" csv:"Country"`
	// Topical Trust Flow (Majestic)
	TopicalTrustFlow int `json:"topical_trust_flow" csv:"Topical Trust Flow"`
	// Citation Flow (Majestic)
	CitationFlow int `json:"citation_flow" csv:"Citation Flow"`
	// Trust Flow (Majestic)
	TrustFlow int `json:"trust_flow" csv:"Trust Flow"`
	// External links on the source page
	ExternalLinks int `json:"external_links" csv:"Ext. Links"`
	// Internal links on the source page
	InternalLinks int `json:"internal_links" csv:"Int. Links"`
}

// ReferringDomain represents a domain that links to us.
type ReferringDomain struct {
	// Domain name
	Domain string `json:"domain"`
	// Number of backlinks from this domain
	BacklinkCount int `json:"backlink_count"`
	// Domain Rating/Authority
	DomainRating int `json:"domain_rating"`
	// Spam Score
	SpamScore int `json:"spam_score"`
	// First seen date
	FirstSeen time.Time `json:"first_seen"`
	// Last seen date
	LastSeen time.Time `json:"last_seen"`
	// Whether domain is active (has live links)
	IsActive bool `json:"is_active"`
	// Top categories of the domain
	Categories []string `json:"categories"`
	// Country
	Country string `json:"country"`
}

// AnchorText represents anchor text distribution.
type AnchorText struct {
	// The anchor text
	Text string `json:"text"`
	// Number of links with this anchor text
	Count int `json:"count"`
	// Percentage of total links
	Percentage float64 `json:"percentage"`
	// Type of anchor (branded, exact match, partial match, generic, naked URL)
	Type string `json:"type"`
}

// LinkMetrics represents aggregated link metrics.
type LinkMetrics struct {
	// Total number of backlinks
	TotalBacklinks int `json:"total_backlinks"`
	// Total number of referring domains
	TotalReferringDomains int `json:"total_referring_domains"`
	// Number of new links in the last 30 days
	NewLinks30Days int `json:"new_links_30d"`
	// Number of lost links in the last 30 days
	LostLinks30Days int `json:"lost_links_30d"`
	// Average Domain Rating
	AvgDomainRating float64 `json:"avg_domain_rating"`
	// Average Spam Score
	AvgSpamScore float64 `json:"avg_spam_score"`
	// Percentage of dofollow links
	DofollowPercentage float64 `json:"dofollow_percentage"`
	// Number of toxic links (based on spam score threshold)
	ToxicLinks int `json:"toxic_links"`
	// Toxic links percentage
	ToxicPercentage float64 `json:"toxic_percentage"`
}

// DisavowEntry represents an entry in a disavow file.
type DisavowEntry struct {
	// URL or domain to disavow
	Target string `json:"target"`
	// Type: domain or url
	Type string `json:"type"`
	// Reason for disavowal
	Reason string `json:"reason"`
	// Spam score
	SpamScore int `json:"spam_score"`
}

// AnalysisResult represents the complete analysis result.
type AnalysisResult struct {
	// Source file information
	SourceFile string `json:"source_file"`
	// Source type (ahrefs, moz, majestic, gsc)
	SourceType string `json:"source_type"`
	// Analysis timestamp
	AnalyzedAt time.Time `json:"analyzed_at"`
	// Link metrics
	Metrics LinkMetrics `json:"metrics"`
	// Top referring domains
	TopReferringDomains []ReferringDomain `json:"top_referring_domains"`
	// Anchor text distribution
	AnchorTexts []AnchorText `json:"anchor_texts"`
	// Toxic links
	ToxicLinks []Backlink `json:"toxic_links"`
	// Disavow recommendations
	DisavowRecommendations []DisavowEntry `json:"disavow_recommendations"`
	// Link growth trend (last 6 months)
	LinkGrowth []struct {
		Month string `json:"month"`
		New   int    `json:"new"`
		Lost  int    `json:"lost"`
		Net   int    `json:"net"`
		Total int    `json:"total"`
	} `json:"link_growth"`
}

// CSVFormat defines the expected CSV format for different sources.
type CSVFormat int

const (
	// CSVFormatUnknown is an unknown format
	CSVFormatUnknown CSVFormat = iota
	// CSVFormatAhrefs is the Ahrefs CSV export format
	CSVFormatAhrefs
	// CSVFormatMoz is the Moz CSV export format
	CSVFormatMoz
	// CSVFormatMajestic is the Majestic CSV export format
	CSVFormatMajestic
	// CSVFormatGSC is the Google Search Console links format
	CSVFormatGSC
)

// String returns the string representation of the CSV format.
func (cf CSVFormat) String() string {
	switch cf {
	case CSVFormatAhrefs:
		return "ahrefs"
	case CSVFormatMoz:
		return "moz"
	case CSVFormatMajestic:
		return "majestic"
	case CSVFormatGSC:
		return "gsc"
	default:
		return "unknown"
	}
}

// ParseCSVFormat parses a string into a CSVFormat.
func ParseCSVFormat(s string) CSVFormat {
	switch s {
	case "ahrefs", "Ahrefs", "AHREFS":
		return CSVFormatAhrefs
	case "moz", "Moz", "MOZ":
		return CSVFormatMoz
	case "majestic", "Majestic", "MAJESTIC":
		return CSVFormatMajestic
	case "gsc", "GSC", "Google Search Console", "search console":
		return CSVFormatGSC
	default:
		return CSVFormatUnknown
	}
}

// DetectCSVFormat detects the CSV format from headers.
func DetectCSVFormat(headers []string) CSVFormat {
	// Ahrefs typically has: Referring domains, Backlinks, etc.
	// Moz typically has: Domain Authority, Spam Score, etc.
	// Majestic typically has: Trust Flow, Citation Flow, etc.
	// GSC typically has: Source, Target, etc.

	headerMap := make(map[string]bool)
	for _, h := range headers {
		headerMap[h] = true
	}

	// Check for Ahrefs-specific headers
	if headerMap["Referring domains"] || headerMap["Backlinks"] || headerMap["URL Rating"] || headerMap["Domain Rating"] {
		return CSVFormatAhrefs
	}

	// Check for Moz-specific headers
	if headerMap["Domain Authority"] || headerMap["Page Authority"] || headerMap["Spam Score"] {
		return CSVFormatMoz
	}

	// Check for Majestic-specific headers
	if headerMap["Trust Flow"] || headerMap["Citation Flow"] || headerMap["Topical Trust Flow"] {
		return CSVFormatMajestic
	}

	// Check for GSC-specific headers
	if headerMap["Source"] && headerMap["Target"] {
		return CSVFormatGSC
	}

	return CSVFormatUnknown
}
