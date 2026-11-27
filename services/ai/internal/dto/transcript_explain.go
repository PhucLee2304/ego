package dto

// TranscriptExplainRequest contains one displayed audio or video transcript segment.
type TranscriptExplainRequest struct {
	Content string `json:"content"`
}

type TranscriptExplainResponse struct {
	Answer string `json:"answer"`
}
