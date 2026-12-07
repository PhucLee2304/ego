package dto

type WordMeaning struct {
	PartOfSpeech string   `json:"partOfSpeech"`
	Definitions  []string `json:"definitions"`
	Examples     []string `json:"examples"`
	Synonyms     []string `json:"synonyms"`
}

// WordExplainRequest chứa ngữ cảnh từ điển do client cung cấp.
type WordExplainRequest struct {
	Word     string        `json:"word"`
	Phonetic string        `json:"phonetic"`
	Meanings []WordMeaning `json:"meanings"`
}

type WordExplainResponse struct {
	Answer string `json:"answer"`
}
