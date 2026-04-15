package models

type Choice struct {
	Index        int    `json:"index"`
	Delta        Delta  `json:"delta"`
	FinishReason string `json:"finish_reason,omitempty"`
}

type Delta struct {
	Content string `json:"content,omitempty"`
	Role    string `json:"role,omitempty"`
}

type Usage struct {
	CompletionTokens int `json:"completion_tokens"`
	PromptTokens     int `json:"prompt_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

type ErrorMsg struct {
	Param string `json:"param"`
	Code  string `json:"code"`
}

type ErrorDetail struct {
	Error ErrorMsg `json:"error"`
}

type Error struct {
	ErrorCode int    `json:"error_code"`
	Error     string `json:"error"`
}

type ChatCompletion struct {
	ID                string   `json:"id"`
	Model             string   `json:"model"`
	Object            string   `json:"object"`
	Choices           []Choice `json:"choices"`
	Created           int64    `json:"created"`
	SystemFingerprint string   `json:"system_fingerprint,omitempty"`
	Usage             *Usage   `json:"usage,omitempty"`
	Error             *Error   `json:"error,omitempty"`
}
