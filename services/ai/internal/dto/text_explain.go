package dto

// TextExplainRequest carries the learner's selection and the sentence it came from.
type TextExplainRequest struct {
	SelectedText string `json:"selectedText"`
	ContextText  string `json:"contextText"`
	Source       string `json:"source"`
	EntryWord    string `json:"entryWord,omitempty"`
}

type TextExplainResponse struct {
	Answer string `json:"answer"`
}
