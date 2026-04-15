package response

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type ValidationIssue struct {
	Code    string                 `json:"code"`
	Params  map[string]interface{} `json:"params,omitempty"`
	Message string                 `json:"message"`
}

type FailedItem struct {
	ID           int                    `json:"id"`
	Title        string                 `json:"title,omitempty"`
	Reason       string                 `json:"reason"`
	ReasonCode   string                 `json:"reason_code"`
	ReasonParams map[string]interface{} `json:"reason_params,omitempty"`
}

type apiErrorResponse struct {
	Error       string                 `json:"error"`
	ErrorCode   string                 `json:"error_code"`
	ErrorParams map[string]interface{} `json:"error_params,omitempty"`
	Details     []ValidationIssue      `json:"details,omitempty"`
}

type apiMessageResponse struct {
	Message       string                 `json:"message"`
	MessageCode   string                 `json:"message_code"`
	MessageParams map[string]interface{} `json:"message_params,omitempty"`
}

func RespondError(c *gin.Context, status int, code string, params map[string]interface{}) {
	c.JSON(status, apiErrorResponse{
		Error:       Translate(c, code, params),
		ErrorCode:   code,
		ErrorParams: params,
	})
}

func RespondErrorWithDetails(c *gin.Context, status int, code string, params map[string]interface{}, details []ValidationIssue) {
	c.JSON(status, apiErrorResponse{
		Error:       Translate(c, code, params),
		ErrorCode:   code,
		ErrorParams: params,
		Details:     details,
	})
}

func RespondMessage(c *gin.Context, status int, code string, params map[string]interface{}, data gin.H) {
	resp := gin.H{
		"message":        Translate(c, code, params),
		"message_code":   code,
		"message_params": params,
	}
	for k, v := range data {
		resp[k] = v
	}
	c.JSON(status, resp)
}

func NewValidationIssue(c *gin.Context, code string, params map[string]interface{}) ValidationIssue {
	return ValidationIssue{
		Code:    code,
		Params:  params,
		Message: Translate(c, code, params),
	}
}

func NormalizeValidationIssues(c *gin.Context, issues []ValidationIssue) []ValidationIssue {
	if len(issues) == 0 {
		return nil
	}
	out := make([]ValidationIssue, 0, len(issues))
	for _, issue := range issues {
		issue.Message = Translate(c, issue.Code, issue.Params)
		out = append(out, issue)
	}
	return out
}

func NewFailedItem(c *gin.Context, id int, title, code string, params map[string]interface{}) FailedItem {
	return FailedItem{
		ID:           id,
		Title:        title,
		Reason:       Translate(c, code, params),
		ReasonCode:   code,
		ReasonParams: params,
	}
}

func GetLanguage(c *gin.Context) string {
	header := strings.ToLower(c.GetHeader("Accept-Language"))
	if strings.HasPrefix(header, "en") {
		return "en-US"
	}
	return "zh-CN"
}

func AbortUnauthorized(c *gin.Context, code string, params map[string]interface{}) {
	RespondError(c, http.StatusUnauthorized, code, params)
	c.Abort()
}

func AbortForbidden(c *gin.Context, code string, params map[string]interface{}) {
	RespondError(c, http.StatusForbidden, code, params)
	c.Abort()
}

func formatTemplate(tpl string, params map[string]interface{}) string {
	if tpl == "" {
		return ""
	}
	if len(params) == 0 {
		return tpl
	}
	replacer := make([]string, 0, len(params)*2)
	for k, v := range params {
		replacer = append(replacer, "{"+k+"}", fmt.Sprint(v))
	}
	return strings.NewReplacer(replacer...).Replace(tpl)
}
