package dto

type StudyPlanAttempt struct {
	AttemptID uint    `json:"attemptId"`
	ExamID    uint    `json:"examId"`
	Score     float64 `json:"score"`
	// TotalQuestions counts scored questions represented by Parts.
	TotalQuestions int            `json:"totalQuestions,omitempty"`
	Parts          []ErrorDNAPart `json:"parts"`
}

type StudyPlanRequest struct {
	ExamType        string                     `json:"examType"`
	Attempts        []StudyPlanAttempt         `json:"attempts"`
	Trend           string                     `json:"trend"`
	RepeatedExam    bool                       `json:"repeatedExam"`
	RecurringErrors []StudyPlanRecurringError  `json:"recurringErrors"`
	Samples         []StudyPlanSample          `json:"samples"`
	ErrorDNA        []StudyPlanErrorDNA        `json:"errorDna,omitempty"`
	// DNAUnitEvidence is computed by the server from ErrorDNA; clients must omit it.
	DNAUnitEvidence []StudyPlanDNAUnitEvidence `json:"dnaUnitEvidence,omitempty"`
	GrammarUnits    []ErrorDNAGrammarUnit      `json:"grammarUnits"`
}

// StudyPlanErrorDNA is a previously generated analysis for one included attempt.
type StudyPlanErrorDNA struct {
	AttemptID uint                            `json:"attemptId"`
	Summary   string                          `json:"summary"`
	NextSteps []string                        `json:"nextSteps"`
	Grammar   []ErrorDNAGrammarRecommendation `json:"grammar"`
}

// Computed on the server from distinct question and attempt references.
type StudyPlanDNAUnitEvidence struct {
	UnitID            uint `json:"unitId"`
	Attempts          int  `json:"attempts"`
	DistinctQuestions int  `json:"distinctQuestions"`
	Repeated          bool `json:"repeated"`
}

// StudyPlanSample identifies the attempt so examples can be spread across exams.
// AttemptID is optional for existing callers; new callers should always set it.
type StudyPlanSample struct {
	AttemptID   uint   `json:"attemptId,omitempty"`
	QuestionID  uint   `json:"questionId"`
	Part        string `json:"part"`
	Question    string `json:"question"`
	Selected    string `json:"selected"`
	Correct     string `json:"correct"`
	Explanation string `json:"explanation"`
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
