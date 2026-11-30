package dto

type ErrorDNAPart struct {
	Part       string `json:"part"`
	Total      int    `json:"total"`
	Correct    int    `json:"correct"`
	Wrong      int    `json:"wrong"`
	Unanswered int    `json:"unanswered"`
}

type ErrorDNAMistake struct {
	QuestionID  uint   `json:"questionId"`
	Part        string `json:"part"`
	Question    string `json:"question"`
	Selected    string `json:"selected"`
	Correct     string `json:"correct"`
	Explanation string `json:"explanation"`
}

type ErrorDNAGrammarUnit struct {
	ID    uint   `json:"id"`
	Title string `json:"title"`
}

type ErrorDNARequest struct {
	ExamType     string                `json:"examType"`
	Parts        []ErrorDNAPart        `json:"parts"`
	Mistakes     []ErrorDNAMistake     `json:"mistakes"`
	GrammarUnits []ErrorDNAGrammarUnit `json:"grammarUnits"`
}

type ErrorDNAGrammarRecommendation struct {
	UnitID      uint   `json:"unitId"`
	Reason      string `json:"reason"`
	QuestionIDs []uint `json:"questionIds"`
}

type ErrorDNAResponse struct {
	Summary   string                          `json:"summary"`
	NextSteps []string                        `json:"nextSteps"`
	Grammar   []ErrorDNAGrammarRecommendation `json:"grammar"`
}
