package claudecode

import (
	"encoding/json"
	"time"
)

type row struct {
	Type           string          `json:"type"`
	SessionID      string          `json:"sessionId"`
	AgentID        string          `json:"agentId"`
	Cwd            string          `json:"cwd"`
	GitBranch      string          `json:"gitBranch"`
	Timestamp      time.Time       `json:"timestamp"`
	PermissionMode string          `json:"permissionMode"`
	Effort         string          `json:"effort"`
	Message        json.RawMessage `json:"message"`
	ToolUseResult  json.RawMessage `json:"toolUseResult"`
}

type assistantMessage struct {
	ID      string  `json:"id"`
	Model   string  `json:"model"`
	Content []block `json:"content"`
	Usage   usage   `json:"usage"`
}

type userMessage struct {
	Content json.RawMessage `json:"content"`
}

type block struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
}

type usage struct {
	InputTokens         int64 `json:"input_tokens"`
	OutputTokens        int64 `json:"output_tokens"`
	OutputTokensDetails struct {
		ThinkingTokens int64 `json:"thinking_tokens"`
	} `json:"output_tokens_details"`
	CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
	CacheCreation            *struct {
		Ephemeral5m int64 `json:"ephemeral_5m_input_tokens"`
		Ephemeral1h int64 `json:"ephemeral_1h_input_tokens"`
	} `json:"cache_creation"`
	Speed         string `json:"speed"`
	InferenceGeo  string `json:"inference_geo"`
	ServerToolUse struct {
		WebSearchRequests int64 `json:"web_search_requests"`
		WebFetchRequests  int64 `json:"web_fetch_requests"`
	} `json:"server_tool_use"`
}

type toolResultMeta struct {
	Status string `json:"status"`
}

type subagentMeta struct {
	AgentType string `json:"agentType"`
	Name      string `json:"name"`
}

type forkedSkill struct {
	SkillName string `json:"skillName"`
}
