package utils

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"k8s.io/klog/v2"
)

var re = regexp.MustCompile(`\{\{#.*?#\}\}`)

// AssignValue replaces placeholders in the text with values from the graph context.
func AssignValue(ctx *context.WorkflowContext, text string) (string, error) {
	var err error
	result := re.ReplaceAllStringFunc(text, func(matchString string) string {
		if err != nil {
			return ""
		}
		keyId := strings.TrimLeft(matchString, "{{#")
		keyId = strings.TrimRight(keyId, "#}}")
		items := strings.Split(keyId, ".")
		val, e := ctx.GetNodeOutputValue(items)
		if err == nil && e != nil {
			err = e
			return ""
		}
		if reflect.TypeOf(val).String() == "string" {
			return val.(string)
		}
		if reflect.TypeOf(val).String() == "float64" {
			if val.(float64) == float64(int(val.(float64))) {
				return strconv.Itoa(int(val.(float64)))
			}
			return fmt.Sprintf("%f", val.(float64))
		}
		marshal, err := json.Marshal(val)
		if err != nil {
			klog.ErrorS(err, "AssignValue", "key", keyId, "value", val)
			return ""
		}
		return string(marshal)
	})
	return result, err
}
