package record

import "time"

type Category string

const (
	Development   Category = "development"
	TestExecution Category = "test_execution"
	Lint          Category = "lint"
	CodeReview    Category = "code_review"
	Planning      Category = "planning"
)

// Record is one model inference as sent over the wire. It must never carry
// content: no prompts, code, commands or ticket text.
type Record struct {
	ID           string    `json:"id"`
	SessionID    string    `json:"session_id"`
	Agent        string    `json:"agent"`
	SubagentID   string    `json:"subagent_id,omitempty"`
	SubagentType string    `json:"subagent_type,omitempty"`
	Skill        string    `json:"skill,omitempty"`
	Repo         string    `json:"repo,omitempty"`
	WorkItemKey  string    `json:"work_item_key,omitempty"`
	Model        string    `json:"model"`
	Timestamp    time.Time `json:"timestamp"`

	// Main-session inferences are classified on the client; subagent
	// inferences leave these empty and the server maps (Agent, SubagentType, Skill).
	InputCategory  Category `json:"input_category,omitempty"`
	OutputCategory Category `json:"output_category,omitempty"`

	Usage
}

type Usage struct {
	InputTokens        int64 `json:"input_tokens"`
	OutputTokens       int64 `json:"output_tokens"`
	CacheWrite5mTokens int64 `json:"cache_write_5m_tokens"`
	CacheWrite1hTokens int64 `json:"cache_write_1h_tokens"`
	CacheReadTokens    int64 `json:"cache_read_tokens"`
	WebSearchRequests  int64 `json:"web_search_requests"`
	WebFetchRequests   int64 `json:"web_fetch_requests"`
}
