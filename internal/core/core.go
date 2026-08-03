package core

import (
	"encoding/csv"
	"errors"
	"io"
	"net/url"
	"strconv"
	"strings"

	"github.com/seo-tools-factory/backlink-analyzer/internal/models"
)

// LoadBacklinksFromCSV loads backlinks from a CSV file based on the provider format.
func LoadBacklinksFromCSV(r io.Reader, provider string) ([]models.Backlink, error) {
	csvReader := csv.NewReader(r)
	records, err := csvReader.ReadAll()
	if err != nil {
		return nil, err
	}

	if len(records) == 0 {
		return nil, errors.New("empty CSV file")
	}

	backlinks := make([]models.Backlink, 0, len(records)-1)
	headers := records[0]

	for _, record := range records[1:] {
		if len(record) < len(headers) {
			continue
		}

		bl := models.Backlink{}

		switch strings.ToLower(provider) {
		case "ahrefs":
			bl = parseAhrefsRecord(record, headers)
		case "semrush":
			bl = parseSEMrushRecord(record, headers)
		case "moz":
			bl = parseMozRecord(record, headers)
		case "screamingfrog":
			bl = parseScreamingFrogRecord(record, headers)
		default:
			return nil, errors.New("unsupported provider")
		}

		backlinks = append(backlinks, bl)
	}

	return backlinks, nil
}

// AnalyzeBacklinkProfile analyzes a backlink profile for a target URL.
func AnalyzeBacklinkProfile(backlinks []models.Backlink, targetURL string) models.AnalysisResult {
	var totalDofollow, toxicCount int
	domains := make(map[string]bool)
	toxicLinks := make([]models.Backlink, 0)

	for _, bl := range backlinks {
		if bl.TargetURL != targetURL {
			continue
		}

		domains[bl.Domain] = true

		if bl.IsDofollow {
			totalDofollow++
		}

		if bl.SpamScore > 70 || bl.DomainRating < 20 {
			toxicLinks = append(toxicLinks, bl)
			toxicCount++
		}
	}

	dofollowPercentage := 0
	if len(backlinks) > 0 {
		dofollowPercentage = (totalDofollow * 100) / len(backlinks)
	}

	return models.AnalysisResult{
		TotalBacklinks:      len(backlinks),
		DofollowPercentage:  dofollowPercentage,
		ReferringDomains:    len(domains),
		ToxicLinks:          toxicLinks,
	}
}

// GenerateDisavowFile generates a disavow file content for toxic links.
func GenerateDisavowFile(toxicLinks []models.Backlink) string {
	domains := make(map[string]bool)

	for _, bl := range toxicLinks {
		domains[bl.Domain] = true
	}

	var sb strings.Builder
	for domain := range domains {
		sb.WriteString("domain:")
		sb.WriteString(domain)
		sb.WriteString("\n")
	}

	return sb.String()
}

// Helper functions for parsing different CSV formats
func parseAhrefsRecord(record, headers []string) models.Backlink {
	bl := models.Backlink{}

	for i, header := range headers {
		if i >= len(record) {
			continue
		}

		value := record[i]
		switch strings.ToLower(header) {
		case "url":
			bl.SourceURL = value
			if u, err := url.Parse(value); err == nil {
				bl.Domain = u.Hostname()
			}
		case "target url":
			bl.TargetURL = value
		case "anchor":
			bl.AnchorText = value
		case "link type":
			bl.IsDofollow = strings.ToLower(value) == "dofollow"
		case "domain rating":
			if dr, err := strconv.Atoi(value); err == nil {
				bl.DomainRating = dr
			}
		case "spam score", "ahrefs spam score":
			if ss, err := strconv.Atoi(value); err == nil {
				bl.SpamScore = ss
			}
		}
	}

	return bl
}

func parseSEMrushRecord(record, headers []string) models.Backlink {
	bl := models.Backlink{}

	for i, header := range headers {
		if i >= len(record) {
			continue
		}

		value := record[i]
		switch strings.ToLower(header) {
		case "source url":
			bl.SourceURL = value
			if u, err := url.Parse(value); err == nil {
				bl.Domain = u.Hostname()
			}
		case "target url":
			bl.TargetURL = value
		case "anchor text":
			bl.AnchorText = value
		case "link type":
			bl.IsDofollow = strings.ToLower(value) == "dofollow"
		}
	}

	return bl
}

func parseMozRecord(record, headers []string) models.Backlink {
	bl := models.Backlink{}

	for i, header := range headers {
		if i >= len(record) {
			continue
		}

		value := record[i]
		switch strings.ToLower(header) {
		case "url":
			bl.SourceURL = value
			if u, err := url.Parse(value); err == nil {
				bl.Domain = u.Hostname()
			}
		case "target":
			bl.TargetURL = value
		case "anchor text":
			bl.AnchorText = value
		case "follow":
			bl.IsDofollow = strings.ToLower(value) == "follow"
		case "spam score":
			if ss, err := strconv.Atoi(value); err == nil {
				bl.SpamScore = ss
			}
		case "pa":
			if pa, err := strconv.Atoi(value); err == nil {
				bl.DomainRating = pa
			}
		}
	}

	return bl
}

func parseScreamingFrogRecord(record, headers []string) models.Backlink {
	bl := models.Backlink{}

	for i, header := range headers {
		if i >= len(record) {
			continue
		}

		value := record[i]
		switch strings.ToLower(header) {
		case "source":
			bl.SourceURL = value
			if u, err := url.Parse(value); err == nil {
				bl.Domain = u.Hostname()
			}
		case "destination":
			bl.TargetURL = value
		case "anchor text":
			bl.AnchorText = value
		case "follow":
			bl.IsDofollow = strings.ToLower(value) == "follow"
		}
	}

	return bl
}