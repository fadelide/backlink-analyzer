// Package core implements the backlink analysis engine.
package core

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/seo-tools-factory/backlink-analyzer/internal/models"
)

// Analyzer performs backlink profile analysis.
type Analyzer struct {
	// Spam score threshold for toxic link classification
	SpamScoreThreshold int
	// Minimum domain rating for quality classification
	MinDomainRating int
	// Logger for output
	Logger func(format string, args ...interface{})
}

// NewAnalyzer creates a new Analyzer with default thresholds.
func NewAnalyzer() *Analyzer {
	return &Analyzer{
		SpamScoreThreshold: 30, // Spam score >= 30 is considered toxic
		MinDomainRating:    20, // Domain rating < 20 is considered low quality
		Logger:             func(format string, args ...interface{}) {},
	}
}

// SetSpamScoreThreshold sets the spam score threshold.
func (a *Analyzer) SetSpamScoreThreshold(threshold int) {
	a.SpamScoreThreshold = threshold
}

// SetMinDomainRating sets the minimum domain rating.
func (a *Analyzer) SetMinDomainRating(rating int) {
	a.MinDomainRating = rating
}

// SetLogger sets the logger function.
func (a *Analyzer) SetLogger(logger func(format string, args ...interface{})) {
	a.Logger = logger
}

// Analyze performs a complete backlink profile analysis.
func (a *Analyzer) Analyze(filePath string) (*models.AnalysisResult, error) {
	// Detect CSV format
	csvFormat, headers, err := a.detectCSVFormat(filePath)
	if err != nil {
		return nil, fmt.Errorf("detect CSV format: %w", err)
	}

	a.Logger("Detected CSV format: %s", csvFormat.String())

	// Parse CSV file
	backlinks, err := a.parseCSV(filePath, csvFormat, headers)
	if err != nil {
		return nil, fmt.Errorf("parse CSV: %w", err)
	}

	a.Logger("Parsed %d backlinks", len(backlinks))

	// Calculate metrics
	metrics := a.calculateMetrics(backlinks)

	// Analyze referring domains
	referringDomains := a.analyzeReferringDomains(backlinks)

	// Analyze anchor text distribution
	anchorTexts := a.analyzeAnchorTexts(backlinks)

	// Identify toxic links
	toxicLinks := a.identifyToxicLinks(backlinks)

	// Generate disavow recommendations
	disavowRecommendations := a.generateDisavowRecommendations(toxicLinks)

	// Calculate link growth trend (simplified for now)
	linkGrowth := a.calculateLinkGrowth(backlinks)

	return &models.AnalysisResult{
		SourceFile:             filepath.Base(filePath),
		SourceType:             csvFormat.String(),
		AnalyzedAt:             time.Now().UTC(),
		Metrics:                *metrics,
		TopReferringDomains:    referringDomains,
		AnchorTexts:            anchorTexts,
		ToxicLinks:             toxicLinks,
		DisavowRecommendations: disavowRecommendations,
		LinkGrowth:             linkGrowth,
	}, nil
}

// detectCSVFormat detects the CSV format from the file.
func (a *Analyzer) detectCSVFormat(filePath string) (models.CSVFormat, []string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return models.CSVFormatUnknown, nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	// Read just the header
	headers, err := reader.Read()
	if err != nil {
		return models.CSVFormatUnknown, nil, fmt.Errorf("read headers: %w", err)
	}

	csvFormat := models.DetectCSVFormat(headers)
	return csvFormat, headers, nil
}

// parseCSV parses a CSV file based on the detected format.
func (a *Analyzer) parseCSV(filePath string, csvFormat models.CSVFormat, headers []string) ([]models.Backlink, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Skip header (already read)
	_, err = reader.Read()
	if err != nil && err != io.EOF {
		// If we can't read, it might be because we already read the header
		// Try to reset the reader
		file.Seek(0, io.SeekStart)
		reader = csv.NewReader(file)
		// Skip header again
		_, _ = reader.Read()
	}

	var backlinks []models.Backlink

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			// Log and continue on parse errors
			a.Logger("Warning: error reading record: %v", err)
			continue
		}

		// Skip empty records
		if len(record) == 0 {
			continue
		}

		backlink, err := a.parseRecord(record, csvFormat, headers)
		if err != nil {
			a.Logger("Warning: error parsing record: %v", err)
			continue
		}

		backlinks = append(backlinks, *backlink)
	}

	return backlinks, nil
}

// parseRecord parses a single CSV record based on the format.
func (a *Analyzer) parseRecord(record []string, csvFormat models.CSVFormat, headers []string) (*models.Backlink, error) {
	switch csvFormat {
	case models.CSVFormatAhrefs:
		return a.parseAhrefsRecord(record, headers)
	case models.CSVFormatMoz:
		return a.parseMozRecord(record, headers)
	case models.CSVFormatMajestic:
		return a.parseMajesticRecord(record, headers)
	case models.CSVFormatGSC:
		return a.parseGSCRecord(record, headers)
	default:
		return a.parseGenericRecord(record, headers)
	}
}

// parseAhrefsRecord parses an Ahrefs CSV record.
func (a *Analyzer) parseAhrefsRecord(record []string, headers []string) (*models.Backlink, error) {
	bl := &models.Backlink{}

	// Create a map of header to index for easier access
	headerIndex := make(map[string]int)
	for i, h := range headers {
		headerIndex[strings.ToLower(h)] = i
	}

	// Parse common fields
	if idx, ok := headerIndex["source url"]; ok && idx < len(record) {
		bl.SourceURL = strings.TrimSpace(record[idx])
	}
	if idx, ok := headerIndex["target url"]; ok && idx < len(record) {
		bl.TargetURL = strings.TrimSpace(record[idx])
	}
	if idx, ok := headerIndex["anchor"]; ok && idx < len(record) {
		bl.AnchorText = strings.TrimSpace(record[idx])
	}
	if idx, ok := headerIndex["first seen"]; ok && idx < len(record) {
		bl.FirstSeen = parseDate(record[idx])
	}
	if idx, ok := headerIndex["last seen"]; ok && idx < len(record) {
		bl.LastSeen = parseDate(record[idx])
	}
	if idx, ok := headerIndex["status"]; ok && idx < len(record) {
		bl.Status = strings.TrimSpace(record[idx])
	}
	if idx, ok := headerIndex["domain rating"]; ok && idx < len(record) {
		bl.DomainRating = parseInt(record[idx])
	}
	if idx, ok := headerIndex["url rating"]; ok && idx < len(record) {
		bl.URLRating = parseInt(record[idx])
	}
	if idx, ok := headerIndex["dofollow"]; ok && idx < len(record) {
		bl.Dofollow = strings.ToLower(record[idx]) == "yes" || strings.ToLower(record[idx]) == "true"
	}
	// Parse Spam Score from Ahrefs (issue #3)
	if idx, ok := headerIndex["spam score"]; ok && idx < len(record) {
		bl.SpamScore = parseInt(record[idx])
	}

	return bl, nil
}

// parseMozRecord parses a Moz CSV record.
func (a *Analyzer) parseMozRecord(record []string, headers []string) (*models.Backlink, error) {
	bl := &models.Backlink{}

	headerIndex := make(map[string]int)
	for i, h := range headers {
		headerIndex[strings.ToLower(h)] = i
	}

	if idx, ok := headerIndex["source url"]; ok && idx < len(record) {
		bl.SourceURL = strings.TrimSpace(record[idx])
	}
	if idx, ok := headerIndex["target url"]; ok && idx < len(record) {
		bl.TargetURL = strings.TrimSpace(record[idx])
	}
	if idx, ok := headerIndex["anchor text"]; ok && idx < len(record) {
		bl.AnchorText = strings.TrimSpace(record[idx])
	}
	if idx, ok := headerIndex["first seen"]; ok && idx < len(record) {
		bl.FirstSeen = parseDate(record[idx])
	}
	if idx, ok := headerIndex["last seen"]; ok && idx < len(record) {
		bl.LastSeen = parseDate(record[idx])
	}
	if idx, ok := headerIndex["domain authority"]; ok && idx < len(record) {
		bl.DomainRating = parseInt(record[idx])
	}
	if idx, ok := headerIndex["page authority"]; ok && idx < len(record) {
		bl.URLRating = parseInt(record[idx])
	}
	if idx, ok := headerIndex["spam score"]; ok && idx < len(record) {
		bl.SpamScore = parseInt(record[idx])
	}
	if idx, ok := headerIndex["follow"]; ok && idx < len(record) {
		bl.Dofollow = strings.ToLower(record[idx]) == "follow"
	}

	return bl, nil
}

// parseMajesticRecord parses a Majestic CSV record.
func (a *Analyzer) parseMajesticRecord(record []string, headers []string) (*models.Backlink, error) {
	bl := &models.Backlink{}

	headerIndex := make(map[string]int)
	for i, h := range headers {
		headerIndex[strings.ToLower(h)] = i
	}

	if idx, ok := headerIndex["sourceurl"]; ok && idx < len(record) {
		bl.SourceURL = strings.TrimSpace(record[idx])
	}
	if idx, ok := headerIndex["targeturl"]; ok && idx < len(record) {
		bl.TargetURL = strings.TrimSpace(record[idx])
	}
	if idx, ok := headerIndex["anchortext"]; ok && idx < len(record) {
		bl.AnchorText = strings.TrimSpace(record[idx])
	}
	if idx, ok := headerIndex["firstseen"]; ok && idx < len(record) {
		bl.FirstSeen = parseDate(record[idx])
	}
	if idx, ok := headerIndex["lastseen"]; ok && idx < len(record) {
		bl.LastSeen = parseDate(record[idx])
	}
	if idx, ok := headerIndex["trustflow"]; ok && idx < len(record) {
		bl.TrustFlow = parseInt(record[idx])
	}
	if idx, ok := headerIndex["citationflow"]; ok && idx < len(record) {
		bl.CitationFlow = parseInt(record[idx])
	}
	if idx, ok := headerIndex["topicaltrustflow"]; ok && idx < len(record) {
		bl.TopicalTrustFlow = parseInt(record[idx])
	}

	return bl, nil
}

// parseGSCRecord parses a Google Search Console links record.
func (a *Analyzer) parseGSCRecord(record []string, headers []string) (*models.Backlink, error) {
	bl := &models.Backlink{}

	headerIndex := make(map[string]int)
	for i, h := range headers {
		headerIndex[strings.ToLower(h)] = i
	}

	if idx, ok := headerIndex["source"]; ok && idx < len(record) {
		bl.SourceURL = strings.TrimSpace(record[idx])
	}
	if idx, ok := headerIndex["target"]; ok && idx < len(record) {
		bl.TargetURL = strings.TrimSpace(record[idx])
	}
	if idx, ok := headerIndex["anchor"]; ok && idx < len(record) {
		bl.AnchorText = strings.TrimSpace(record[idx])
	}

	// GSC doesn't provide dates in the same way, use current time
	bl.FirstSeen = time.Now().UTC()
	bl.LastSeen = time.Now().UTC()
	bl.Dofollow = true // Assume dofollow unless specified

	return bl, nil
}

// parseGenericRecord parses a generic CSV record with best-effort field matching.
func (a *Analyzer) parseGenericRecord(record []string, headers []string) (*models.Backlink, error) {
	bl := &models.Backlink{}

	headerIndex := make(map[string]int)
	for i, h := range headers {
		headerIndex[strings.ToLower(h)] = i
	}

	// Try various common header names
	for _, field := range []struct {
		name    string
		setters []func(*models.Backlink, string)
	}{
		{"source", []func(*models.Backlink, string){
			func(b *models.Backlink, v string) { b.SourceURL = strings.TrimSpace(v) },
		}},
		{"target", []func(*models.Backlink, string){
			func(b *models.Backlink, v string) { b.TargetURL = strings.TrimSpace(v) },
		}},
		{"anchor", []func(*models.Backlink, string){
			func(b *models.Backlink, v string) { b.AnchorText = strings.TrimSpace(v) },
		}},
	} {
		if idx, ok := headerIndex[field.name]; ok && idx < len(record) {
			for _, setter := range field.setters {
				setter(bl, record[idx])
			}
		}
	}

	return bl, nil
}

// calculateMetrics calculates aggregated link metrics.
func (a *Analyzer) calculateMetrics(backlinks []models.Backlink) *models.LinkMetrics {
	metrics := &models.LinkMetrics{
		TotalBacklinks: len(backlinks),
		ToxicLinks:     0,
	}

	// Count referring domains
	domainMap := make(map[string]bool)
	for _, bl := range backlinks {
		if bl.SourceURL != "" {
			// Extract domain from URL
			domain := extractDomain(bl.SourceURL)
			if domain != "" {
				domainMap[domain] = true
			}
		}
	}
	metrics.TotalReferringDomains = len(domainMap)

	// Count new and lost links (last 30 days)
	now := time.Now().UTC()
	thirtyDaysAgo := now.Add(-30 * 24 * time.Hour)

	for _, bl := range backlinks {
		if bl.FirstSeen.After(thirtyDaysAgo) {
			metrics.NewLinks30Days++
		}
		if bl.Status == "lost" && bl.LastSeen.After(thirtyDaysAgo) {
			metrics.LostLinks30Days++
		}

		// Calculate average domain rating
		if bl.DomainRating > 0 {
			// Will calculate average later
		}

		// Count dofollow links
		if bl.Dofollow {
			// Will calculate percentage later
		}

		// Count toxic links
		if bl.SpamScore >= a.SpamScoreThreshold {
			metrics.ToxicLinks++
		}
	}

	// Calculate averages
	var domainRatingSum, spamScoreSum int
	var dofollowCount int
	for _, bl := range backlinks {
		if bl.DomainRating > 0 {
			domainRatingSum += bl.DomainRating
		}
		if bl.SpamScore > 0 {
			spamScoreSum += bl.SpamScore
		}
		if bl.Dofollow {
			dofollowCount++
		}
	}

	if len(backlinks) > 0 {
		metrics.AvgDomainRating = float64(domainRatingSum) / float64(len(backlinks))
		metrics.AvgSpamScore = float64(spamScoreSum) / float64(len(backlinks))
		metrics.DofollowPercentage = float64(dofollowCount) / float64(len(backlinks)) * 100
		metrics.ToxicPercentage = float64(metrics.ToxicLinks) / float64(len(backlinks)) * 100
	}

	return metrics
}

// analyzeReferringDomains analyzes referring domains.
func (a *Analyzer) analyzeReferringDomains(backlinks []models.Backlink) []models.ReferringDomain {
	domainMap := make(map[string]*models.ReferringDomain)

	for _, bl := range backlinks {
		if bl.SourceURL == "" {
			continue
		}

		domain := extractDomain(bl.SourceURL)
		if domain == "" {
			continue
		}

		if _, ok := domainMap[domain]; !ok {
			domainMap[domain] = &models.ReferringDomain{
				Domain:    domain,
				FirstSeen: bl.FirstSeen,
				LastSeen:  bl.LastSeen,
			}
		}

		rd := domainMap[domain]
		rd.BacklinkCount++

		// Update domain metrics
		if bl.DomainRating > rd.DomainRating {
			rd.DomainRating = bl.DomainRating
		}
		if bl.SpamScore > rd.SpamScore {
			rd.SpamScore = bl.SpamScore
		}

		if bl.LastSeen.After(rd.LastSeen) {
			rd.LastSeen = bl.LastSeen
		}
		if bl.FirstSeen.Before(rd.FirstSeen) || rd.FirstSeen.IsZero() {
			rd.FirstSeen = bl.FirstSeen
		}

		rd.IsActive = bl.Status == "live"
	}

	// Convert to slice and sort by backlink count
	var domains []models.ReferringDomain
	for _, rd := range domainMap {
		domains = append(domains, *rd)
	}

	// Sort by backlink count descending
	sort.Slice(domains, func(i, j int) bool {
		return domains[i].BacklinkCount > domains[j].BacklinkCount
	})

	// Return top 20
	if len(domains) > 20 {
		domains = domains[:20]
	}

	return domains
}

// analyzeAnchorTexts analyzes anchor text distribution.
func (a *Analyzer) analyzeAnchorTexts(backlinks []models.Backlink) []models.AnchorText {
	anchorMap := make(map[string]*models.AnchorText)

	for _, bl := range backlinks {
		if bl.AnchorText == "" {
			continue
		}

		anchor := strings.TrimSpace(bl.AnchorText)
		if anchor == "" {
			continue
		}

		if _, ok := anchorMap[anchor]; !ok {
			anchorMap[anchor] = &models.AnchorText{
				Text: anchor,
				Type: classifyAnchorText(anchor),
			}
		}

		at := anchorMap[anchor]
		at.Count++
	}

	// Convert to slice and calculate percentages
	var anchors []models.AnchorText
	total := len(backlinks)
	for _, at := range anchorMap {
		at.Percentage = float64(at.Count) / float64(total) * 100
		anchors = append(anchors, *at)
	}

	// Sort by count descending
	sort.Slice(anchors, func(i, j int) bool {
		return anchors[i].Count > anchors[j].Count
	})

	// Return top 20
	if len(anchors) > 20 {
		anchors = anchors[:20]
	}

	return anchors
}

// identifyToxicLinks identifies toxic links based on spam score and other factors.
func (a *Analyzer) identifyToxicLinks(backlinks []models.Backlink) []models.Backlink {
	var toxic []models.Backlink

	for _, bl := range backlinks {
		// Check spam score
		if bl.SpamScore >= a.SpamScoreThreshold {
			toxic = append(toxic, bl)
			continue
		}

		// Check domain rating
		if bl.DomainRating > 0 && bl.DomainRating < a.MinDomainRating {
			toxic = append(toxic, bl)
			continue
		}

		// Check for known spam patterns in URL
		if isSpamURL(bl.SourceURL) {
			toxic = append(toxic, bl)
		}
	}

	return toxic
}

// generateDisavowRecommendations generates disavow file recommendations.
func (a *Analyzer) generateDisavowRecommendations(toxicLinks []models.Backlink) []models.DisavowEntry {
	var recommendations []models.DisavowEntry

	// Group by domain
	domainMap := make(map[string]*models.DisavowEntry)

	for _, bl := range toxicLinks {
		domain := extractDomain(bl.SourceURL)
		if domain == "" {
			continue
		}

		if _, ok := domainMap[domain]; !ok {
			domainMap[domain] = &models.DisavowEntry{
				Target:    domain,
				Type:      "domain",
				Reason:    fmt.Sprintf("Spam score: %d, Domain rating: %d", bl.SpamScore, bl.DomainRating),
				SpamScore: bl.SpamScore,
			}
		} else {
			// Update reason with more info
			entry := domainMap[domain]
			entry.Reason += fmt.Sprintf("; Spam score: %d, Domain rating: %d", bl.SpamScore, bl.DomainRating)
		}
	}

	// Convert to slice
	for _, entry := range domainMap {
		recommendations = append(recommendations, *entry)
	}

	// Sort by spam score descending
	sort.Slice(recommendations, func(i, j int) bool {
		return recommendations[i].SpamScore > recommendations[j].SpamScore
	})

	return recommendations
}

// calculateLinkGrowth calculates link growth trend.
func (a *Analyzer) calculateLinkGrowth(backlinks []models.Backlink) []struct {
	Month string `json:"month"`
	New   int    `json:"new"`
	Lost  int    `json:"lost"`
	Net   int    `json:"net"`
	Total int    `json:"total"`
} {
	// Simplified: group by month from FirstSeen dates
	monthMap := make(map[string]*struct {
		New  int
		Lost int
	})

	for _, bl := range backlinks {
		if bl.FirstSeen.IsZero() {
			continue
		}

		month := bl.FirstSeen.Format("2006-01")
		if _, ok := monthMap[month]; !ok {
			monthMap[month] = &struct {
				New  int
				Lost int
			}{}
		}

		if bl.Status == "new" || bl.Status == "live" {
			monthMap[month].New++
		}
		if bl.Status == "lost" {
			monthMap[month].Lost++
		}
	}

	// Convert to slice and sort by month
	var growth []struct {
		Month string `json:"month"`
		New   int    `json:"new"`
		Lost  int    `json:"lost"`
		Net   int    `json:"net"`
		Total int    `json:"total"`
	}

	// Sort months chronologically
	var months []string
	for m := range monthMap {
		months = append(months, m)
	}
	sort.Strings(months)

	runningTotal := 0
	for _, month := range months {
		data := monthMap[month]
		runningTotal += data.New - data.Lost

		growth = append(growth, struct {
			Month string `json:"month"`
			New   int    `json:"new"`
			Lost  int    `json:"lost"`
			Net   int    `json:"net"`
			Total int    `json:"total"`
		}{
			Month: month,
			New:   data.New,
			Lost:  data.Lost,
			Net:   data.New - data.Lost,
			Total: runningTotal,
		})
	}

	// Return last 6 months
	if len(growth) > 6 {
		growth = growth[len(growth)-6:]
	}

	return growth
}

// Helper functions

// extractDomain extracts the domain from a URL.
func extractDomain(url string) string {
	// Simple extraction - remove protocol and path
	url = strings.TrimSpace(url)
	if url == "" {
		return ""
	}

	// Remove protocol
	if strings.HasPrefix(url, "http://") {
		url = url[7:]
	} else if strings.HasPrefix(url, "https://") {
		url = url[8:]
	}

	// Remove path and query
	if idx := strings.Index(url, "/"); idx != -1 {
		url = url[:idx]
	}
	if idx := strings.Index(url, "?"); idx != -1 {
		url = url[:idx]
	}

	// Remove port
	if idx := strings.Index(url, ":"); idx != -1 {
		url = url[:idx]
	}

	return strings.ToLower(url)
}

// parseDate parses a date string in various formats.
func parseDate(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}

	// Try common date formats
	formats := []string{
		"2006-01-02",
		"2006-01-02 15:04:05",
		"01/02/2006",
		"02/01/2006",
		"2006/01/02",
		"Jan 2, 2006",
		"January 2, 2006",
	}

	for _, format := range formats {
		if t, err := time.Parse(format, s); err == nil {
			return t
		}
	}

	return time.Time{}
}

// parseInt parses an integer, returning 0 on error.
func parseInt(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}

	var result int
	if _, err := fmt.Sscanf(s, "%d", &result); err == nil {
		return result
	}

	return 0
}

// classifyAnchorText classifies anchor text type.
func classifyAnchorText(text string) string {
	text = strings.ToLower(strings.TrimSpace(text))

	if text == "" {
		return "empty"
	}

	// Check for naked URLs (URLs without http/https prefix)
	// A naked URL is a domain name or URL path without scheme
	if isNakedURL(text) {
		return "naked_url"
	}

	// Check for exact match keywords (URLs with scheme)
	if strings.HasPrefix(text, "http") || strings.HasPrefix(text, "www") {
		return "naked_url"
	}

	// Check for branded terms
	brandedTerms := []string{"seo", "tools", "factory", "analyzer", "backlink", "example", "brand"}
	for _, term := range brandedTerms {
		if strings.Contains(text, term) {
			return "branded"
		}
	}

	// Check for generic anchors
	genericAnchors := []string{"click here", "read more", "learn more", "this site", "this page", "here", "link"}
	for _, anchor := range genericAnchors {
		if text == anchor {
			return "generic"
		}
	}

	return "other"
}

// isNakedURL checks if text is a naked URL (domain without scheme)
func isNakedURL(text string) bool {
	// Check if it looks like a domain name (contains dots, no spaces, no scheme)
	if strings.Contains(text, " ") {
		return false
	}
	if strings.HasPrefix(text, "http://") || strings.HasPrefix(text, "https://") {
		return false
	}
	if strings.HasPrefix(text, "www.") {
		return true
	}
	// Check if it contains a dot and looks like a domain
	if strings.Contains(text, ".") {
		// Simple check: if it has a dot and no path separators, it's likely a naked domain
		if !strings.Contains(text, "/") && !strings.Contains(text, "?") && !strings.Contains(text, "#") {
			return true
		}
	}
	return false
}

// isSpamURL checks if a URL is from a known spam source.
func isSpamURL(url string) bool {
	// Check for known spam patterns (issue #2 - added viagra and casino patterns)
	spamPatterns := []string{
		"spam",
		"pbn",
		"linkfarm",
		"directory",
		"submit",
		"free",
		"cheap",
		"viagra", // Added for issue #2
		"casino", // Added for issue #2
		"poker",
		"gambling",
		"pharmacy",
		"payday",
		"loan",
		"adult",
		"porn",
		"sex",
		"dating",
		"escort",
		"bitcoin",
		"crypto",
	}

	url = strings.ToLower(url)
	for _, pattern := range spamPatterns {
		if strings.Contains(url, pattern) {
			return true
		}
	}

	return false
}
