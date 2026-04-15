package models

import (
	"testing"
)

func TestJob_GetProjections(t *testing.T) {
	tests := []struct {
		name     string
		job      *Job
		expected int // Expected number of Projections returned
		validate func(t *testing.T, projections []*Projection)
	}{
		{
			name:     "空 Job",
			job:      &Job{},
			expected: 0,
			validate: func(t *testing.T, projections []*Projection) {
				if projections != nil && len(projections) != 0 {
					t.Errorf("期望返回 nil 或空切片，实际得到 %d 个元素", len(projections))
				}
			},
		},
		{
			name: "简单字段投影 - 无函数",
			job: &Job{
				Transforms: []*Transform{
					{
						SourceTable: "users.scores01",
						SinkTable:   "users.scores01",
						Projection:  "id, name, score",
					},
				},
				WorkflowFunctions: []*WorkflowFunction{},
			},
			expected: 1,
			validate: func(t *testing.T, projections []*Projection) {
				if len(projections) != 1 {
					t.Fatalf("期望 1 个 Projection，实际得到 %d 个", len(projections))
				}
				p := projections[0]
				if p.Id != 0 {
					t.Errorf("期望 Id = 0，实际得到 %d", p.Id)
				}
				if p.Projection != "id, name, score" {
					t.Errorf("期望 Projection = 'id, name, score'，实际得到 '%s'", p.Projection)
				}
				if len(p.WfFunctions) != 0 {
					t.Errorf("期望 0 个函数，实际得到 %d 个", len(p.WfFunctions))
				}
			},
		},
		{
			name: "星号投影",
			job: &Job{
				Transforms: []*Transform{
					{
						SourceTable: "users.scores01",
						SinkTable:   "users.scores01",
						Projection:  "*",
					},
				},
				WorkflowFunctions: []*WorkflowFunction{},
			},
			expected: 1,
			validate: func(t *testing.T, projections []*Projection) {
				if len(projections) != 1 {
					t.Fatalf("期望 1 个 Projection，实际得到 %d 个", len(projections))
				}
				p := projections[0]
				if p.Projection != "*" {
					t.Errorf("期望 Projection = '*'，实际得到 '%s'", p.Projection)
				}
			},
		},
		{
			name: "单个函数调用",
			job: &Job{
				Transforms: []*Transform{
					{
						SourceTable: "users.scores01",
						SinkTable:   "users.scores01",
						Projection:  "id, name, score, math_add_dpilot(score) as new_score",
					},
				},
				WorkflowFunctions: []*WorkflowFunction{
					{
						Name:     "math_add_dpilot",
						Platform: "dify",
						AppID:    "test-app-id",
					},
				},
			},
			expected: 1,
			validate: func(t *testing.T, projections []*Projection) {
				if len(projections) != 1 {
					t.Fatalf("期望 1 个 Projection，实际得到 %d 个", len(projections))
				}
				p := projections[0]
				if p.Projection != "id, name, score, math_add_dpilot(score) as new_score" {
					t.Errorf("Projection 不匹配")
				}
				if len(p.WfFunctions) != 1 {
					t.Fatalf("期望 1 个函数，实际得到 %d 个", len(p.WfFunctions))
				}
				wf := p.WfFunctions[0]
				if wf.FuncName != "math_add_dpilot" {
					t.Errorf("期望函数名 'math_add_dpilot'，实际得到 '%s'", wf.FuncName)
				}
				if wf.SourceField != "score" {
					t.Errorf("期望源字段 'score'，实际得到 '%s'", wf.SourceField)
				}
				if wf.SinkField != "new_score" {
					t.Errorf("期望目标字段 'new_score'，实际得到 '%s'", wf.SinkField)
				}
				if wf.Platform != "dify" {
					t.Errorf("期望平台 'dify'，实际得到 '%s'", wf.Platform)
				}
			},
		},
		{
			name: "多个函数调用",
			job: &Job{
				Transforms: []*Transform{
					{
						SourceTable: "users.scores01",
						SinkTable:   "users.scores01",
						Projection:  "*, math_add_dpilot(score) as score1, math_add_n8n(score) as score2",
					},
				},
				WorkflowFunctions: []*WorkflowFunction{
					{
						Name:     "math_add_dpilot",
						Platform: "dify",
						AppID:    "test-app-id-1",
					},
					{
						Name:     "math_add_n8n",
						Platform: "n8n",
						AppID:    "test-app-id-2",
					},
				},
			},
			expected: 1,
			validate: func(t *testing.T, projections []*Projection) {
				if len(projections) != 1 {
					t.Fatalf("期望 1 个 Projection，实际得到 %d 个", len(projections))
				}
				p := projections[0]
				if len(p.WfFunctions) != 2 {
					t.Fatalf("期望 2 个函数，实际得到 %d 个", len(p.WfFunctions))
				}

				// Verify function info (order may vary, so use map for lookup)
				funcMap := make(map[string]*WfFunction)
				for _, wf := range p.WfFunctions {
					funcMap[wf.FuncName] = wf
				}

				if wf, ok := funcMap["math_add_dpilot"]; ok {
					if wf.SourceField != "score" {
						t.Errorf("math_add_dpilot: 期望源字段 'score'，实际得到 '%s'", wf.SourceField)
					}
					if wf.SinkField != "score1" {
						t.Errorf("math_add_dpilot: 期望目标字段 'score1'，实际得到 '%s'", wf.SinkField)
					}
					if wf.Platform != "dify" {
						t.Errorf("math_add_dpilot: 期望平台 'dify'，实际得到 '%s'", wf.Platform)
					}
				} else {
					t.Error("未找到 math_add_dpilot 函数")
				}

				if wf, ok := funcMap["math_add_n8n"]; ok {
					if wf.SourceField != "score" {
						t.Errorf("math_add_n8n: 期望源字段 'score'，实际得到 '%s'", wf.SourceField)
					}
					if wf.SinkField != "score2" {
						t.Errorf("math_add_n8n: 期望目标字段 'score2'，实际得到 '%s'", wf.SinkField)
					}
					if wf.Platform != "n8n" {
						t.Errorf("math_add_n8n: 期望平台 'n8n'，实际得到 '%s'", wf.Platform)
					}
				} else {
					t.Error("未找到 math_add_n8n 函数")
				}
			},
		},
		{
			name: "多个 Transform",
			job: &Job{
				Transforms: []*Transform{
					{
						SourceTable: "users.scores01",
						SinkTable:   "users.scores01",
						Projection:  "id, name",
					},
					{
						SourceTable: "users.scores02",
						SinkTable:   "users.scores02",
						Projection:  "id, math_add_dpilot(value) as new_value",
					},
				},
				WorkflowFunctions: []*WorkflowFunction{
					{
						Name:     "math_add_dpilot",
						Platform: "dify",
						AppID:    "test-app-id",
					},
				},
			},
			expected: 2,
			validate: func(t *testing.T, projections []*Projection) {
				if len(projections) != 2 {
					t.Fatalf("期望 2 个 Projection，实际得到 %d 个", len(projections))
				}

				// Verify the first Transform
				p1 := projections[0]
				if p1.Id != 0 {
					t.Errorf("第一个 Projection: 期望 Id = 0，实际得到 %d", p1.Id)
				}
				if len(p1.WfFunctions) != 0 {
					t.Errorf("第一个 Projection: 期望 0 个函数，实际得到 %d 个", len(p1.WfFunctions))
				}

				// Verify the second Transform
				p2 := projections[1]
				if p2.Id != 1 {
					t.Errorf("第二个 Projection: 期望 Id = 1，实际得到 %d", p2.Id)
				}
				if len(p2.WfFunctions) != 1 {
					t.Errorf("第二个 Projection: 期望 1 个函数，实际得到 %d 个", len(p2.WfFunctions))
				}
			},
		},
		{
			name: "nil Transform 元素",
			job: &Job{
				Transforms: []*Transform{
					nil,
					{
						SourceTable: "users.scores01",
						SinkTable:   "users.scores01",
						Projection:  "id, name",
					},
				},
				WorkflowFunctions: []*WorkflowFunction{},
			},
			expected: 1,
			validate: func(t *testing.T, projections []*Projection) {
				if len(projections) != 1 {
					t.Fatalf("期望 1 个 Projection（跳过 nil），实际得到 %d 个", len(projections))
				}
			},
		},
		{
			name: "函数不存在时跳过该 Transform",
			job: &Job{
				Transforms: []*Transform{
					{
						SourceTable: "users.scores01",
						SinkTable:   "users.scores01",
						Projection:  "id, unknown_func(score) as new_score",
					},
					{
						SourceTable: "users.scores02",
						SinkTable:   "users.scores02",
						Projection:  "id, name",
					},
				},
				WorkflowFunctions: []*WorkflowFunction{
					{
						Name:     "math_add_dpilot",
						Platform: "dify",
						AppID:    "test-app-id",
					},
				},
			},
			expected: 1,
			validate: func(t *testing.T, projections []*Projection) {
				if len(projections) != 1 {
					t.Fatalf("期望 1 个 Projection（跳过错误的），实际得到 %d 个", len(projections))
				}
				// Should only have the second Transform
				if projections[0].Id != 1 {
					t.Errorf("期望 Id = 1，实际得到 %d", projections[0].Id)
				}
			},
		},
		{
			name: "空 Projection 字符串",
			job: &Job{
				Transforms: []*Transform{
					{
						SourceTable: "users.scores01",
						SinkTable:   "users.scores01",
						Projection:  "",
					},
				},
				WorkflowFunctions: []*WorkflowFunction{},
			},
			expected: 1,
			validate: func(t *testing.T, projections []*Projection) {
				if len(projections) != 1 {
					t.Fatalf("期望 1 个 Projection，实际得到 %d 个", len(projections))
				}
				if projections[0].Projection != "" {
					t.Errorf("期望空 Projection，实际得到 '%s'", projections[0].Projection)
				}
				if projections[0].SelectStat != "" {
					t.Errorf("期望空 SelectStat，实际得到 '%s'", projections[0].SelectStat)
				}
			},
		},
		{
			name: "复杂场景 - 混合多种情况",
			job: &Job{
				Transforms: []*Transform{
					{
						SourceTable: "users.scores01",
						SinkTable:   "users.scores01",
						Projection:  "*",
					},
					{
						SourceTable: "users.scores02",
						SinkTable:   "users.scores02",
						Projection:  "id, name, math_add_dpilot(score) as score1",
					},
					nil, // nil Transform
					{
						SourceTable: "users.scores03",
						SinkTable:   "users.scores03",
						Projection:  "id, math_add_dpilot(value1) as v1, math_add_n8n(value2) as v2",
					},
				},
				WorkflowFunctions: []*WorkflowFunction{
					{
						Name:     "math_add_dpilot",
						Platform: "dify",
						AppID:    "test-app-id-1",
					},
					{
						Name:     "math_add_n8n",
						Platform: "n8n",
						AppID:    "test-app-id-2",
					},
				},
			},
			expected: 3,
			validate: func(t *testing.T, projections []*Projection) {
				if len(projections) != 3 {
					t.Fatalf("期望 3 个 Projection，实际得到 %d 个", len(projections))
				}

				// Verify the first: star projection
				if projections[0].Projection != "*" {
					t.Errorf("第一个 Projection 应该是 '*'")
				}
				if len(projections[0].WfFunctions) != 0 {
					t.Errorf("第一个 Projection 不应该有函数")
				}

				// Verify the second: single function
				if len(projections[1].WfFunctions) != 1 {
					t.Errorf("第二个 Projection 应该有 1 个函数")
				}

				// Verify the third: multiple functions
				if len(projections[2].WfFunctions) != 2 {
					t.Errorf("第三个 Projection 应该有 2 个函数")
				}
			},
		},
		{
			name: "nil WorkflowFunctions",
			job: &Job{
				Transforms: []*Transform{
					{
						SourceTable: "users.scores01",
						SinkTable:   "users.scores01",
						Projection:  "id, name, score",
					},
				},
				WorkflowFunctions: nil,
			},
			expected: 1,
			validate: func(t *testing.T, projections []*Projection) {
				if len(projections) != 1 {
					t.Fatalf("期望 1 个 Projection，实际得到 %d 个", len(projections))
				}
				if len(projections[0].WfFunctions) != 0 {
					t.Errorf("期望 0 个函数，实际得到 %d 个", len(projections[0].WfFunctions))
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			projections := tt.job.GetProjections()

			if tt.validate != nil {
				tt.validate(t, projections)
			}
		})
	}
}

func TestJob_extractSinkField(t *testing.T) {
	tests := []struct {
		name       string
		projection string
		funcName   string
		expected   string
	}{
		{
			name:       "简单函数调用",
			projection: "math_add_dpilot(score) as new_score",
			funcName:   "math_add_dpilot",
			expected:   "new_score",
		},
		{
			name:       "多个字段中的函数",
			projection: "id, name, math_add_dpilot(score) as score1, age",
			funcName:   "math_add_dpilot",
			expected:   "score1",
		},
		{
			name:       "多个函数调用",
			projection: "math_add_dpilot(score) as score1, math_add_n8n(value) as value1",
			funcName:   "math_add_n8n",
			expected:   "value1",
		},
		{
			name:       "函数名不存在",
			projection: "id, name, score",
			funcName:   "math_add_dpilot",
			expected:   "",
		},
		{
			name:       "没有 as 关键字",
			projection: "math_add_dpilot(score)",
			funcName:   "math_add_dpilot",
			expected:   "",
		},
		{
			name:       "带空格的 as",
			projection: "math_add_dpilot(score)  as  new_score",
			funcName:   "math_add_dpilot",
			expected:   "new_score",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExtractSinkField(tt.projection, tt.funcName)
			if result != tt.expected {
				t.Errorf("期望 '%s'，实际得到 '%s'", tt.expected, result)
			}
		})
	}
}

func TestTransform_GetFunctions(t *testing.T) {
	tests := []struct {
		name          string
		transform     *Transform
		allFunctions  []*WorkflowFunction
		expectSelect  string
		expectFuncMap map[string]string
		expectError   bool
	}{
		{
			name: "无函数调用",
			transform: &Transform{
				Projection: "id, name, score",
			},
			allFunctions:  []*WorkflowFunction{},
			expectSelect:  "id, name, score",
			expectFuncMap: map[string]string{},
			expectError:   false,
		},
		{
			name: "星号投影",
			transform: &Transform{
				Projection: "*",
			},
			allFunctions:  []*WorkflowFunction{},
			expectSelect:  "*",
			expectFuncMap: map[string]string{},
			expectError:   false,
		},
		{
			name: "单个函数调用",
			transform: &Transform{
				Projection: "id, name, math_add_dpilot(score) as new_score",
			},
			allFunctions: []*WorkflowFunction{
				{
					Name:     "math_add_dpilot",
					Platform: "dify",
					AppID:    "test-app-id",
				},
			},
			expectSelect: "id, name, score",
			expectFuncMap: map[string]string{
				"math_add_dpilot": "score",
			},
			expectError: false,
		},
		{
			name: "多个函数调用",
			transform: &Transform{
				Projection: "*, math_add_dpilot(score) as score1, math_add_n8n(value) as value1",
			},
			allFunctions: []*WorkflowFunction{
				{
					Name:     "math_add_dpilot",
					Platform: "dify",
					AppID:    "test-app-id-1",
				},
				{
					Name:     "math_add_n8n",
					Platform: "n8n",
					AppID:    "test-app-id-2",
				},
			},
			expectSelect: "*, score, value",
			expectFuncMap: map[string]string{
				"math_add_dpilot": "score",
				"math_add_n8n":    "value",
			},
			expectError: false,
		},
		{
			name: "函数不存在 - 应返回错误",
			transform: &Transform{
				Projection: "id, math_unknown(score) as new_score",
			},
			allFunctions: []*WorkflowFunction{
				{
					Name:     "math_add_dpilot",
					Platform: "dify",
					AppID:    "test-app-id",
				},
			},
			expectSelect:  "",
			expectFuncMap: nil,
			expectError:   true,
		},
		{
			name: "空 Projection",
			transform: &Transform{
				Projection: "",
			},
			allFunctions:  []*WorkflowFunction{},
			expectSelect:  "",
			expectFuncMap: map[string]string{},
			expectError:   false,
		},
		{
			name: "带空格的函数调用",
			transform: &Transform{
				Projection: "id, math_add_dpilot( score ) as new_score",
			},
			allFunctions: []*WorkflowFunction{
				{
					Name:     "math_add_dpilot",
					Platform: "dify",
					AppID:    "test-app-id",
				},
			},
			expectSelect: "id, score",
			expectFuncMap: map[string]string{
				"math_add_dpilot": "score",
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			selectStat, funcMap, err := tt.transform.GetFunctions(tt.allFunctions)

			if tt.expectError {
				if err == nil {
					t.Error("期望返回错误，但没有错误")
				}
				return
			}

			if err != nil {
				t.Errorf("不期望错误，但得到: %v", err)
				return
			}

			if selectStat != tt.expectSelect {
				t.Errorf("SELECT 语句不匹配\n期望: %q\n实际: %q", tt.expectSelect, selectStat)
			}

			if len(funcMap) != len(tt.expectFuncMap) {
				t.Errorf("函数映射长度不匹配\n期望: %d\n实际: %d", len(tt.expectFuncMap), len(funcMap))
			}

			for key, expectedValue := range tt.expectFuncMap {
				if actualValue, ok := funcMap[key]; !ok {
					t.Errorf("缺少函数 %q", key)
				} else if actualValue != expectedValue {
					t.Errorf("函数 %q 的值不匹配\n期望: %q\n实际: %q", key, expectedValue, actualValue)
				}
			}
		})
	}
}

func TestHelperFunctions(t *testing.T) {
	t.Run("indexFrom", func(t *testing.T) {
		tests := []struct {
			s        string
			substr   string
			start    int
			expected int
		}{
			{"hello world", "world", 0, 6},
			{"hello world", "world", 7, -1},
			{"hello world", "o", 0, 4},
			{"hello world", "o", 5, 7},
			{"hello world", "xyz", 0, -1},
			{"", "test", 0, -1},
			{"test", "", 0, 0},
		}

		for _, tt := range tests {
			result := indexFrom(tt.s, tt.substr, tt.start)
			if result != tt.expected {
				t.Errorf("indexFrom(%q, %q, %d) = %d, 期望 %d",
					tt.s, tt.substr, tt.start, result, tt.expected)
			}
		}
	})

	t.Run("trim", func(t *testing.T) {
		tests := []struct {
			input    string
			expected string
		}{
			{"  hello  ", "hello"},
			{"hello", "hello"},
			{"\thello\t", "hello"},
			{"\nhello\n", "hello"},
			{"  \t\nhello\n\t  ", "hello"},
			{"", ""},
			{"   ", ""},
		}

		for _, tt := range tests {
			result := trim(tt.input)
			if result != tt.expected {
				t.Errorf("trim(%q) = %q, 期望 %q", tt.input, result, tt.expected)
			}
		}
	})
}