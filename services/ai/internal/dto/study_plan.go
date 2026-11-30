package dto

type StudyPlanAttempt struct {
	AttemptID uint           `json:"attemptId"`
	ExamID    uint           `json:"examId"`
	Score     float64        `json:"score"`
	Parts     []ErrorDNAPart `json:"parts"`
}

type StudyPlanRequest struct {
	ExamType        string                    `json:"examType"`
	Attempts        []StudyPlanAttempt        `json:"attempts"`
	Trend           string                    `json:"trend"`
	RepeatedExam    bool                      `json:"repeatedExam"`
	RecurringErrors []StudyPlanRecurringError `json:"recurringErrors"`
	Samples         []ErrorDNAMistake         `json:"samples"`
	GrammarUnits    []ErrorDNAGrammarUnit     `json:"grammarUnits"`
}

type StudyPlanRecurringError struct {
	Part       string `json:"part"`
	Attempts   int    `json:"attempts"`
	Wrong      int    `json:"wrong"`
	Unanswered int    `json:"unanswered"`
}

type StudyPlanStep struct {
	Title         string `json:"title"`
	Reason        string `json:"reason"`
	GrammarUnitID *uint  `json:"grammarUnitId,omitempty"`
}

type StudyPlanResponse struct {
	Overview string          `json:"overview"`
	Steps    []StudyPlanStep `json:"steps"`
}
