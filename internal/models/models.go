package models

// Backlink represents a single backlink entry.
type Backlink struct {
	SourceURL    string
	TargetURL    string
	AnchorText   string
	IsDofollow   bool
	Domain       string
	DomainRating int
	SpamScore    int
}

// AnalysisResult represents the result of a backlink profile analysis.
type AnalysisResult struct {
	TotalBacklinks      int
	DofollowPercentage  int
	ReferringDomains    int
	ToxicLinks          []Backlink
}