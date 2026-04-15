package handlers

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	coreerrors "github.com/sohu-mptc/dpilot/server/pkg/core/errors"
	"github.com/sohu-mptc/dpilot/server/pkg/core/storage/dpilotdb/pgmodels"
)

type fakeN8NConfigProvider struct {
	n8nConfig  *pgmodels.N8NConfig
	n8nErr     error
	difyConfig *pgmodels.DifyConfig
	difyErr    error
}

func (m *fakeN8NConfigProvider) GetN8NConfig() (*pgmodels.N8NConfig, error) {
	if m.n8nErr != nil {
		return nil, m.n8nErr
	}
	return m.n8nConfig, nil
}

func (m *fakeN8NConfigProvider) GetDifyConfig() (*pgmodels.DifyConfig, error) {
	if m.difyErr != nil {
		return nil, m.difyErr
	}
	return m.difyConfig, nil
}

func TestJobValidator_ValidateYAMLFormat(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{
			name:    "empty content",
			content: "",
			wantErr: true,
		},
		{
			name: "valid yaml",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, name"
`,
			wantErr: false,
		},
		{
			name:    "invalid yaml",
			content: "invalid: yaml: content:",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := NewJobValidator(tt.content)
			_, err := v.validateYAMLFormat()
			if (err != nil) != tt.wantErr {
				t.Errorf("validateYAMLFormat() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestJobValidator_ValidateBasicFields(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr int // Expected number of errors
	}{
		{
			name: "missing source",
			content: `
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, name"
`,
			wantErr: 1,
		},
		{
			name: "missing sink",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, name"
`,
			wantErr: 1,
		},
		{
			name: "missing transforms",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
`,
			wantErr: 1,
		},
		{
			name: "missing datasource password",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: ""
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, name"
    incremental_field: id
`,
			wantErr: 1,
		},
		{
			name: "invalid datasource host",
			content: `
source:
  type: postgres
  ip: bad host!
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, name"
    incremental_field: id
    incremental_order: ASC
`,
			wantErr: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := NewJobValidator(tt.content)
			job, _ := v.validateYAMLFormat()
			errs := v.validateBasicFields(job)
			if len(errs) != tt.wantErr {
				t.Errorf("validateBasicFields() got %d errors, want %d", len(errs), tt.wantErr)
			}
		})
	}
}

func TestJobValidator_ValidateTransforms(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr int
	}{
		{
			name: "missing source_table",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - sink_table: table2
    projection: "id, name"
    incremental_field: id
`,
			wantErr: 1,
		},
		{
			name: "missing sink_table",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    projection: "id, name"
    incremental_field: id
`,
			wantErr: 1,
		},
		{
			name: "missing projection",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    incremental_field: id
`,
			wantErr: 1,
		},
		{
			name: "missing paging mode",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, name"
`,
			wantErr: 1,
		},
		{
			name: "conflicting paging modes",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, name"
    incremental_field: id
    rownum_order_field: created_at
`,
			wantErr: 1,
		},
		{
			name: "invalid incremental order",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, name"
    incremental_field: id
    incremental_order: SIDEWAYS
`,
			wantErr: 1,
		},
		{
			name: "invalid source table name",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: bad-table
    sink_table: table2
    projection: "id, name"
    incremental_field: id
`,
			wantErr: 1,
		},
		{
			name: "invalid sink table name",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: bad table
    projection: "id, name"
    incremental_field: id
`,
			wantErr: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := NewJobValidator(tt.content)
			job, _ := v.validateYAMLFormat()
			errs := v.validateTransforms(job)
			if len(errs) != tt.wantErr {
				t.Errorf("validateTransforms() got %d errors, want %d", len(errs), tt.wantErr)
			}
		})
	}
}

func TestJobValidator_ValidateProjectionFunctions(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr int
	}{
		{
			name: "undefined function in projection",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, name, undefined_func(score) as score"
workflow_functions: []
`,
			wantErr: 1,
		},
		{
			name: "valid function in projection",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, name, math_add(score) as score"
workflow_functions:
  - name: math_add
    platform: dify
    appid: app123
`,
			wantErr: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := NewJobValidator(tt.content)
			job, _ := v.validateYAMLFormat()
			errs := v.validateProjectionFunctions(job)
			if len(errs) != tt.wantErr {
				t.Errorf("validateProjectionFunctions() got %d errors, want %d", len(errs), tt.wantErr)
			}
		})
	}
}

func TestJobValidator_ValidateProjectionSyntax(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		wantCode string
	}{
		{
			name: "invalid field name",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, user-name, score"
    incremental_field: id
`,
			wantCode: "job.validation.projection_field_invalid",
		},
		{
			name: "invalid alias name",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "math_add(score) as score-result"
    incremental_field: id
workflow_functions:
  - name: math_add
    platform: dify
    appid: app123
`,
			wantCode: "job.validation.projection_alias_invalid",
		},
		{
			name: "function alias required",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, math_add(score)"
    incremental_field: id
workflow_functions:
  - name: math_add
    platform: dify
    appid: app123
`,
			wantCode: "job.validation.projection_function_alias_required",
		},
		{
			name: "invalid function item",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, math_add(score as score1"
    incremental_field: id
workflow_functions:
  - name: math_add
    platform: dify
    appid: app123
`,
			wantCode: "job.validation.projection_item_invalid",
		},
		{
			name: "function arg required",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "math_add() as score1"
    incremental_field: id
workflow_functions:
  - name: math_add
    platform: dify
    appid: app123
`,
			wantCode: "job.validation.projection_function_arg_required",
		},
		{
			name: "invalid function arg field",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "math_add(user-score) as score1"
    incremental_field: id
workflow_functions:
  - name: math_add
    platform: dify
    appid: app123
`,
			wantCode: "job.validation.projection_field_invalid",
		},
		{
			name: "empty item between commas",
			content: `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id,,score"
    incremental_field: id
`,
			wantCode: "job.validation.projection_item_invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := NewJobValidator(tt.content)
			job, _ := v.validateYAMLFormat()
			errs := v.validateProjectionSyntax(job)
			found := false
			for _, err := range errs {
				if err.Code == tt.wantCode {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("validateProjectionSyntax() got %v, want issue %s", errs, tt.wantCode)
			}
		})
	}
}

func TestJobValidator_WorkflowFunctionValidation(t *testing.T) {
	t.Run("invalid workflow function name", func(t *testing.T) {
		content := `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, name"
    incremental_field: id
workflow_functions:
  - name: math-add
    platform: dify
    appid: app-1
`
		v := NewJobValidator(content)
		job, _ := v.validateYAMLFormat()
		errs := v.validateWorkflowFunctions(job)
		if len(errs) != 1 {
			t.Errorf("validateWorkflowFunctions() got %d errors, want 1", len(errs))
		}
	})

	t.Run("duplicate workflow function name", func(t *testing.T) {
		content := `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, name, math_add(score) as score"
    incremental_field: id
workflow_functions:
  - name: math_add
    platform: dify
    appid: app-1
  - name: math_add
    platform: n8n
    appid: app-2
`
		v := NewJobValidator(content)
		job, _ := v.validateYAMLFormat()
		errs := v.validateWorkflowFunctionUniqueness(job)
		if len(errs) != 1 {
			t.Errorf("validateWorkflowFunctionUniqueness() got %d errors, want 1", len(errs))
		}
	})
}

func TestJobValidator_ValidateN8NWorkflowPlatformURL(t *testing.T) {
	contentWithN8N := `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, call_n8n(score) as result"
    incremental_field: id
workflow_functions:
  - name: call_n8n
    platform: n8n
    appid: /webhook/demo
`

	contentWithoutN8N := `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, call_dify(score) as result"
    incremental_field: id
workflow_functions:
  - name: call_dify
    platform: dify
    appid: app-1
`

	contentWithDify := `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, call_dify(score) as result"
    incremental_field: id
workflow_functions:
  - name: call_dify
    platform: dify
    appid: app-1
`

	contentWithDPilot := `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, call_dpilot(score) as result"
    incremental_field: id
workflow_functions:
  - name: call_dpilot
    platform: dpilot
    appid: app-2
`

	tests := []struct {
		name     string
		content  string
		provider platformConfigProvider
		wantCode string
	}{
		{
			name:    "n8n workflow without saved n8n config should fail",
			content: contentWithN8N,
			provider: &fakeN8NConfigProvider{
				n8nErr: coreerrors.ErrN8NConfigNotFound,
			},
			wantCode: "job.validation.n8n_platform_url_not_configured",
		},
		{
			name:    "n8n workflow with empty platform url should fail",
			content: contentWithN8N,
			provider: &fakeN8NConfigProvider{
				n8nConfig: &pgmodels.N8NConfig{PlatformURL: "   "},
			},
			wantCode: "job.validation.n8n_platform_url_not_configured",
		},
		{
			name:    "n8n workflow with configured platform url should pass",
			content: contentWithN8N,
			provider: &fakeN8NConfigProvider{
				n8nConfig: &pgmodels.N8NConfig{PlatformURL: "https://n8n.example.com"},
			},
		},
		{
			name:    "job without n8n workflow should pass even without n8n config",
			content: contentWithoutN8N,
			provider: &fakeN8NConfigProvider{
				n8nErr: coreerrors.ErrN8NConfigNotFound,
				difyConfig: &pgmodels.DifyConfig{
					PlatformURL: "https://dify.example.com",
				},
			},
		},
		{
			name:    "dify workflow without saved dify config should fail",
			content: contentWithDify,
			provider: &fakeN8NConfigProvider{
				difyErr: coreerrors.ErrDifyConfigNotFound,
			},
			wantCode: "job.validation.dify_platform_url_not_configured",
		},
		{
			name:    "dpilot workflow without saved dify config should fail",
			content: contentWithDPilot,
			provider: &fakeN8NConfigProvider{
				difyErr: coreerrors.ErrDifyConfigNotFound,
			},
			wantCode: "job.validation.dify_platform_url_not_configured",
		},
		{
			name:    "dify workflow with empty platform url should fail",
			content: contentWithDify,
			provider: &fakeN8NConfigProvider{
				difyConfig: &pgmodels.DifyConfig{PlatformURL: " "},
			},
			wantCode: "job.validation.dify_platform_url_not_configured",
		},
		{
			name:    "dpilot workflow with configured dify platform url should pass",
			content: contentWithDPilot,
			provider: &fakeN8NConfigProvider{
				difyConfig: &pgmodels.DifyConfig{PlatformURL: "https://dify.example.com"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issues, err := ValidateJobContentWithPlatformConfig(tt.content, tt.provider)
			if err != nil {
				t.Fatalf("ValidateJobContentWithPlatformConfig() error = %v", err)
			}

			if tt.wantCode == "" {
				for _, issue := range issues {
					if issue.Code == "job.validation.n8n_platform_url_not_configured" || issue.Code == "job.validation.dify_platform_url_not_configured" {
						t.Fatalf("unexpected issue: %+v", issue)
					}
				}
				return
			}

			for _, issue := range issues {
				if issue.Code == tt.wantCode {
					return
				}
			}
			t.Fatalf("issues = %+v, want code %s", issues, tt.wantCode)
		})
	}
}

func TestValidateJobStart(t *testing.T) {
	originalDialTimeout := netDialTimeout
	netDialTimeout = func(network, address string, timeout time.Duration) (net.Conn, error) {
		return noopConn{}, nil
	}
	defer func() {
		netDialTimeout = originalDialTimeout
	}()

	contentWithN8N := `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, call_n8n(score) as result"
    incremental_field: id
workflow_functions:
  - name: call_n8n
    platform: n8n
    appid: /webhook/demo
`

	contentWithoutN8N := `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, score"
    incremental_field: id
`

	contentWithDify := `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, call_dify(score) as result"
    incremental_field: id
workflow_functions:
  - name: call_dify
    platform: dify
    appid: app-1
`

	contentWithDPilot := `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, call_dpilot(score) as result"
    incremental_field: id
workflow_functions:
  - name: call_dpilot
    platform: dpilot
    appid: app-2
`

	tests := []struct {
		name     string
		content  string
		provider platformConfigProvider
		wantErr  string
	}{
		{
			name:    "start should fail when n8n config is missing",
			content: contentWithN8N,
			provider: &fakeN8NConfigProvider{
				n8nErr: coreerrors.ErrN8NConfigNotFound,
			},
			wantErr: "job.start.n8n_platform_url_not_configured",
		},
		{
			name:    "start should fail when n8n platform url is empty",
			content: contentWithN8N,
			provider: &fakeN8NConfigProvider{
				n8nConfig: &pgmodels.N8NConfig{PlatformURL: ""},
			},
			wantErr: "job.start.n8n_platform_url_not_configured",
		},
		{
			name:    "start should pass when n8n platform url exists",
			content: contentWithN8N,
			provider: &fakeN8NConfigProvider{
				n8nConfig: &pgmodels.N8NConfig{PlatformURL: "https://n8n.example.com"},
			},
		},
		{
			name:    "start should pass when job does not use n8n",
			content: contentWithoutN8N,
			provider: &fakeN8NConfigProvider{
				n8nErr: coreerrors.ErrN8NConfigNotFound,
			},
		},
		{
			name:    "invalid yaml should still return parse error",
			content: "invalid: yaml: [",
			provider: &fakeN8NConfigProvider{
				n8nConfig: &pgmodels.N8NConfig{PlatformURL: "https://n8n.example.com"},
			},
			wantErr: "yaml:",
		},
		{
			name:    "unexpected n8n config fetch error should still block start",
			content: contentWithN8N,
			provider: &fakeN8NConfigProvider{
				n8nErr: errors.New("db unavailable"),
			},
			wantErr: "job.start.n8n_platform_url_not_configured",
		},
		{
			name:    "start should fail when dify config is missing",
			content: contentWithDify,
			provider: &fakeN8NConfigProvider{
				difyErr: coreerrors.ErrDifyConfigNotFound,
			},
			wantErr: "job.start.dify_platform_url_not_configured",
		},
		{
			name:    "start should fail when dify platform url is empty for dpilot workflow",
			content: contentWithDPilot,
			provider: &fakeN8NConfigProvider{
				difyConfig: &pgmodels.DifyConfig{PlatformURL: " "},
			},
			wantErr: "job.start.dify_platform_url_not_configured",
		},
		{
			name:    "start should pass when dify platform url exists for dify workflow",
			content: contentWithDify,
			provider: &fakeN8NConfigProvider{
				difyConfig: &pgmodels.DifyConfig{PlatformURL: "https://dify.example.com"},
			},
		},
		{
			name:    "unexpected dify config fetch error should still block start",
			content: contentWithDPilot,
			provider: &fakeN8NConfigProvider{
				difyErr: errors.New("db unavailable"),
			},
			wantErr: "job.start.dify_platform_url_not_configured",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateJobStart(tt.content, tt.provider)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidateJobStart() error = %v, want nil", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("ValidateJobStart() error = nil, want %s", tt.wantErr)
			}

			if tt.wantErr == "yaml:" {
				if len(err.Error()) < len(tt.wantErr) || err.Error()[:len(tt.wantErr)] != tt.wantErr {
					t.Fatalf("ValidateJobStart() error = %q, want prefix %q", err.Error(), tt.wantErr)
				}
				return
			}

			if err.Error() != tt.wantErr {
				t.Fatalf("ValidateJobStart() error = %q, want %q", err.Error(), tt.wantErr)
			}
		})
	}
}

func TestValidateJobStartWithDetails(t *testing.T) {
	originalDialTimeout := netDialTimeout
	defer func() {
		netDialTimeout = originalDialTimeout
	}()

	contentWithN8N := `
source:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, call_n8n(score) as result"
    incremental_field: id
workflow_functions:
  - name: call_n8n
    platform: n8n
    appid: /webhook/demo
`

	contentWithUnreachableSource := `
source:
  type: postgres
  ip: 127.0.0.1
  port: 1
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, score"
    incremental_field: id
`

	contentWithInvalidSource := `
source:
  type: postgres
  ip: bad host!
  port: 5432
  username: user
  password: pass
sink:
  type: postgres
  ip: 127.0.0.1
  port: 5432
  username: user
  password: pass
transforms:
  - source_table: table1
    sink_table: table2
    projection: "id, score"
    incremental_field: id
`

	tests := []struct {
		name     string
		content  string
		provider platformConfigProvider
		wantCode string
	}{
		{
			name:     "should return datasource unreachable issue when source cannot connect",
			content:  contentWithUnreachableSource,
			wantCode: "job.validation.datasource_unreachable",
		},
		{
			name:     "should return datasource ip invalid issue when source host is invalid",
			content:  contentWithInvalidSource,
			wantCode: "job.validation.datasource_ip_invalid",
		},
		{
			name:    "should return platform config issue when workflow platform is not configured",
			content: contentWithN8N,
			provider: &fakeN8NConfigProvider{
				n8nErr: coreerrors.ErrN8NConfigNotFound,
			},
			wantCode: "job.start.n8n_platform_url_not_configured",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantCode == "job.validation.datasource_unreachable" {
				netDialTimeout = func(network, address string, timeout time.Duration) (net.Conn, error) {
					return nil, errors.New("connection refused")
				}
			} else {
				netDialTimeout = func(network, address string, timeout time.Duration) (net.Conn, error) {
					return noopConn{}, nil
				}
			}

			issues, err := ValidateJobStartWithDetails(tt.content, tt.provider)
			if err != nil {
				t.Fatalf("ValidateJobStartWithDetails() error = %v", err)
			}
			if len(issues) == 0 {
				t.Fatalf("ValidateJobStartWithDetails() issues = nil, want %s", tt.wantCode)
			}
			if issues[0].Code != tt.wantCode {
				t.Fatalf("ValidateJobStartWithDetails() first issue = %q, want %q", issues[0].Code, tt.wantCode)
			}
		})
	}
}

func TestValidateJobStartWithDetails_FromInvalidFixtures(t *testing.T) {
	originalDialTimeout := netDialTimeout
	defer func() {
		netDialTimeout = originalDialTimeout
	}()

	testCases := []struct {
		name        string
		fixturePath string
		provider    platformConfigProvider
		dialErrAddr string
		wantCode    string
	}{
		{
			name:        "source unreachable on start fixture",
			fixturePath: filepath.Join("..", "..", "..", "..", "..", "testdata", "job-validation", "invalid", "44_start_source_unreachable.yaml"),
			dialErrAddr: "127.0.0.1:65001",
			wantCode:    "job.validation.datasource_unreachable",
		},
		{
			name:        "sink unreachable on start fixture",
			fixturePath: filepath.Join("..", "..", "..", "..", "..", "testdata", "job-validation", "invalid", "45_start_sink_unreachable.yaml"),
			dialErrAddr: "127.0.0.1:65002",
			wantCode:    "job.validation.datasource_unreachable",
		},
	}

	for _, tt := range testCases {
		t.Run(tt.name, func(t *testing.T) {
			contentBytes, err := os.ReadFile(tt.fixturePath)
			if err != nil {
				t.Fatalf("ReadFile() error = %v", err)
			}

			netDialTimeout = func(network, address string, timeout time.Duration) (net.Conn, error) {
				if address == tt.dialErrAddr {
					return nil, errors.New("connection refused")
				}
				return noopConn{}, nil
			}

			issues, err := ValidateJobStartWithDetails(string(contentBytes), tt.provider)
			if err != nil {
				t.Fatalf("ValidateJobStartWithDetails() error = %v", err)
			}
			if len(issues) == 0 {
				t.Fatalf("ValidateJobStartWithDetails() issues = nil, want %s", tt.wantCode)
			}
			if issues[0].Code != tt.wantCode {
				t.Fatalf("ValidateJobStartWithDetails() first issue = %q, want %q", issues[0].Code, tt.wantCode)
			}
		})
	}
}

func TestExtractFunctionsFromProjection(t *testing.T) {
	tests := []struct {
		name       string
		projection string
		want       []string
	}{
		{
			name:       "no functions",
			projection: "id, name, score",
			want:       []string{},
		},
		{
			name:       "single function",
			projection: "id, name, math_add(score) as score",
			want:       []string{"math_add"},
		},
		{
			name:       "multiple functions",
			projection: "id, name, math_add(score) as score1, math_mul(score) as score2",
			want:       []string{"math_add", "math_mul"},
		},
		{
			name:       "with wildcard",
			projection: "*, math_add(score) as score",
			want:       []string{"math_add"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractFunctionsFromProjection(tt.projection)
			if len(got) != len(tt.want) {
				t.Errorf("extractFunctionsFromProjection() got %v, want %v", got, tt.want)
			}
			for i, v := range got {
				if i >= len(tt.want) || v != tt.want[i] {
					t.Errorf("extractFunctionsFromProjection() got %v, want %v", got, tt.want)
					break
				}
			}
		})
	}
}

func TestParseProjectionFields(t *testing.T) {
	tests := []struct {
		name       string
		projection string
		want       []string
	}{
		{
			name:       "simple fields",
			projection: "id, name, score",
			want:       []string{"id", "name", "score"},
		},
		{
			name:       "with function",
			projection: "id, name, math_add(score) as score1",
			want:       []string{"id", "name", "score"},
		},
		{
			name:       "with wildcard",
			projection: "*",
			want:       []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseProjectionFields(tt.projection)
			if len(got) != len(tt.want) {
				t.Errorf("ParseProjectionFields() got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsValidFieldName(t *testing.T) {
	tests := []struct {
		name  string
		field string
		want  bool
	}{
		{
			name:  "valid field",
			field: "user_id",
			want:  true,
		},
		{
			name:  "valid field with numbers",
			field: "field123",
			want:  true,
		},
		{
			name:  "invalid field with space",
			field: "user id",
			want:  false,
		},
		{
			name:  "invalid field with dash",
			field: "user-id",
			want:  false,
		},
		{
			name:  "empty field",
			field: "",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isValidFieldName(tt.field)
			if got != tt.want {
				t.Errorf("isValidFieldName() got %v, want %v", got, tt.want)
			}
		})
	}
}