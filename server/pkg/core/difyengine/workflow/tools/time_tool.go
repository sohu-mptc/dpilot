package tools

import (
	"strconv"
	"strings"

	"github.com/goccy/go-json"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/nodes"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/difymodels/tools"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/utils"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/base"
	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/workflow/context"
	"github.com/sohu-mptc/dpilot/server/pkg/utils/timeutils"
)

type TimeTool struct {
	base.BaseTool
	ctx            *context.WorkflowContext
	parameters     *tools.TimeToolParameters
	configurations *tools.TimeToolConfigurations
}

func NewTimeTool(toolData *nodes.GraphToolNodeData, ctx *context.WorkflowContext) *TimeTool {
	timeTool := &TimeTool{ctx: ctx}
	if len(toolData.ToolParameters) > 0 {
		dataJson, _ := json.Marshal(toolData.ToolParameters)
		_ = json.Unmarshal(dataJson, &timeTool.parameters)
	}
	if len(toolData.ToolConfigurations) > 0 {
		dataJson, _ := json.Marshal(toolData.ToolConfigurations)
		_ = json.Unmarshal(dataJson, &timeTool.configurations)
	}
	timeTool.BaseTool = timeTool
	return timeTool
}

func (m *TimeTool) RunTool() (any, error) {
	if m.configurations != nil && m.configurations.Format != "" && m.configurations.Timezone != "" {
		return timeutils.GenerateCurrentTimeByPyForm(m.configurations.Format, m.configurations.Timezone)
	}
	if m.parameters != nil && m.parameters.Localtime.Value != "" && m.parameters.Timezone.Type != "" {
		localTime := m.parameters.Localtime.Value
		if strings.Contains(localTime, "{{#") {
			localTimeValue, err := utils.AssignValue(m.ctx, localTime)
			if err != nil {
				return "", err
			}
			localTime = localTimeValue
		}
		timezone := m.parameters.Timezone.Value
		if strings.Contains(timezone, "{{#") {
			timezoneValue, err := utils.AssignValue(m.ctx, timezone)
			if err != nil {
				return "", err
			}
			timezone = timezoneValue
		}
		timestamp, err := timeutils.GenerateCurrentTimestamp(localTime, timezone)
		if err != nil {
			return "", err
		}
		return strconv.FormatInt(timestamp, 10), nil
	}
	return "", nil
}
