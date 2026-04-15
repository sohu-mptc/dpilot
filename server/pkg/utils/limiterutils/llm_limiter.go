package limiterutils

import (
	"golang.org/x/time/rate"
)

// LlmLimiter LLMTokenLimiter is a rate limiter for LLM requests.
type LlmLimiter struct {
	LlmName string
	Rate    float64
	Limiter *rate.Limiter
}

func NewLlmLimiter(llmName string, llmRate float64) *LlmLimiter {
	return &LlmLimiter{
		LlmName: llmName,
		Rate:    llmRate,
		Limiter: rate.NewLimiter(rate.Limit(llmRate), 1),
	}
}
