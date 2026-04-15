package limiterutils

import (
	"sync"
)

type LlmLimiterManager struct {
	limiterMap map[string]*LlmLimiter
}

var once sync.Once
var instance *LlmLimiterManager

func GetLlmLimiterManager(limiterRateMap map[string]float64) *LlmLimiterManager {
	once.Do(func() {
		limiterMap := make(map[string]*LlmLimiter)
		for llmName, rateValue := range limiterRateMap {
			if rateValue <= 0 {
				limiterMap[llmName] = nil
				continue
			}
			limiterMap[llmName] = NewLlmLimiter(llmName, rateValue)
		}
		instance = &LlmLimiterManager{
			limiterMap: limiterMap,
		}
	})
	return instance
}

func (m *LlmLimiterManager) GetLimiter(llmName string) *LlmLimiter {
	limiter, found := m.limiterMap[llmName]
	if !found {
		m.limiterMap[llmName] = nil
		return nil
	}
	return limiter
}
