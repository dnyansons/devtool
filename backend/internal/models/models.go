package models

import "time"

// Category constants for the programming interview platform.
const (
	CategoryGo                = "go"
	CategoryPHP               = "php"
	CategorySQL               = "sql"
	CategoryReact             = "react"
	CategoryNodeJS            = "nodejs"
	CategoryCodingChallenge   = "coding_challenge"
	CategoryOutputPrediction  = "output_prediction"
	CategoryPracticalExercise = "practical_exercise"
)

// TestCase represents a single verification case for coding or practical exercises.
type TestCase struct {
	Name           string `json:"name"`
	Input          string `json:"input,omitempty"`
	ExpectedOutput string `json:"expected_output"`
	Description    string `json:"description,omitempty"`
}

// MCQOption represents a selectable answer for output prediction or concept questions.
type MCQOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Code  string `json:"code,omitempty"`
}

// InterviewQuestion models any item across the 6 interview platform categories.
type InterviewQuestion struct {
	ID             int64       `json:"id"`
	Slug           string      `json:"slug"`
	Category       string      `json:"category"`
	Title          string      `json:"title"`
	Difficulty     string      `json:"difficulty"`
	Language       string      `json:"language"`
	Tags           []string    `json:"tags"`
	Summary        string      `json:"summary"`
	Prompt         string      `json:"prompt,omitempty"`
	CodeSnippet    string      `json:"code_snippet,omitempty"`
	Options        []MCQOption `json:"options,omitempty"`
	CorrectOption  string      `json:"correct_option,omitempty"`
	StarterCode    string      `json:"starter_code,omitempty"`
	SolutionCode   string      `json:"solution_code,omitempty"`
	ExpectedOutput string      `json:"expected_output,omitempty"`
	Explanation    string      `json:"explanation,omitempty"`
	Hints          []string    `json:"hints,omitempty"`
	TestCases      []TestCase  `json:"test_cases,omitempty"`
	CreatedAt      time.Time   `json:"created_at"`
	Progress       *Progress   `json:"progress,omitempty"`
}

// Progress stores per-session user status, bookmarks, saved code, and notes.
type Progress struct {
	QuestionID int64     `json:"question_id"`
	Status     string    `json:"status"` // unsolved | attempted | solved
	Bookmarked bool      `json:"bookmarked"`
	UserCode   string    `json:"user_code,omitempty"`
	Notes      string    `json:"notes,omitempty"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// ToolSnippet stores saved developer tool inputs or presets in MySQL.
type ToolSnippet struct {
	ID         int64     `json:"id"`
	SessionKey string    `json:"session_key"`
	ToolSlug   string    `json:"tool_slug"`
	Title      string    `json:"title"`
	Input      string    `json:"input"`
	ConfigJSON string    `json:"config_json"`
	CreatedAt  time.Time `json:"created_at"`
}

// CategoryStats aggregates solved and total counts per category.
type CategoryStats struct {
	Category string `json:"category"`
	Total    int    `json:"total"`
	Solved   int    `json:"solved"`
	Attempt  int    `json:"attempted"`
	Bookmarks int   `json:"bookmarks"`
}

// DashboardStats summarizes overall interview platform progress.
type DashboardStats struct {
	TotalQuestions int             `json:"total_questions"`
	TotalSolved    int             `json:"total_solved"`
	TotalBookmarks int             `json:"total_bookmarks"`
	Categories     []CategoryStats `json:"categories"`
}

// TestCaseResult holds execution result for one test case.
type TestCaseResult struct {
	Name     string `json:"name"`
	Passed   bool   `json:"passed"`
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
	Error    string `json:"error,omitempty"`
}

// RunResult is returned when executing code or verifying an answer.
type RunResult struct {
	Passed     bool             `json:"passed"`
	Output     string           `json:"output"`
	Error      string           `json:"error,omitempty"`
	DurationMs int64            `json:"duration_ms"`
	Tests      []TestCaseResult `json:"tests,omitempty"`
	Explain    string           `json:"explain,omitempty"`
}

// ComparisonRow represents a single criterion row in a side-by-side comparison table.
type ComparisonRow struct {
	Criterion string `json:"criterion"`
	Left      string `json:"left"`
	Right     string `json:"right"`
	Winner    string `json:"winner,omitempty"` // left | right | tie
}

// TechComparison models an engineering comparison guide stored in MySQL.
type TechComparison struct {
	ID           int64           `json:"id"`
	Slug         string          `json:"slug"`
	Title        string          `json:"title"`
	Category     string          `json:"category"`
	LeftName     string          `json:"left_name"`
	RightName    string          `json:"right_name"`
	Summary      string          `json:"summary"`
	Verdict      string          `json:"verdict"`
	LeftCode     string          `json:"left_code"`
	RightCode    string          `json:"right_code"`
	CodeLanguage string          `json:"code_language"`
	Rows         []ComparisonRow `json:"rows"`
	ChooseLeft   []string        `json:"choose_left"`
	ChooseRight  []string        `json:"choose_right"`
	Tags         []string        `json:"tags"`
	CreatedAt    time.Time       `json:"created_at"`
}

// ContactInquiry stores inbound software/web project inquiries from the company homepage.
type ContactInquiry struct {
	ID         int64     `json:"id"`
	SessionKey string    `json:"session_key,omitempty"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Company    string    `json:"company,omitempty"`
	Service    string    `json:"service"`
	TechStack  string    `json:"tech_stack,omitempty"`
	Budget     string    `json:"budget,omitempty"`
	Message    string    `json:"message"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// StudySection represents a structured lesson unit within a study guide.
type StudySection struct {
	Heading     string `json:"heading"`
	Body        string `json:"body"`
	CodeSnippet string `json:"code_snippet,omitempty"`
	Language    string `json:"language,omitempty"`
	KeyTakeaway string `json:"key_takeaway,omitempty"`
}

// StudyGuide models a stack-specific study guide and cheatsheet stored in MySQL.
type StudyGuide struct {
	ID                int64          `json:"id"`
	Slug              string         `json:"slug"`
	Title             string         `json:"title"`
	Stack             string         `json:"stack"`
	Level             string         `json:"level"`
	ReadMinutes       int            `json:"read_minutes"`
	Summary           string         `json:"summary"`
	Sections          []StudySection `json:"sections"`
	Cheatsheet        []string       `json:"cheatsheet"`
	Tags              []string       `json:"tags"`
	InterviewCategory string         `json:"interview_category,omitempty"`
	RelatedToolID     string         `json:"related_tool_id,omitempty"`
	RelatedComparison string         `json:"related_comparison,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
}


