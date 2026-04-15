package dify_builtin_agent

import "testing"

func TestGetFirstBusinessOutput(t *testing.T) {
	tests := []struct {
		name    string
		outputs map[string]interface{}
		wantOK  bool
		wantVal interface{}
	}{
		{
			name:    "empty outputs",
			outputs: map[string]interface{}{},
			wantOK:  false,
		},
		{
			name: "only metadata outputs",
			outputs: map[string]interface{}{
				"app_id":          "app-1",
				"workflow_run_id": "run-1",
			},
			wantOK: false,
		},
		{
			name: "nil business output",
			outputs: map[string]interface{}{
				"result": nil,
			},
			wantOK: false,
		},
		{
			name: "has business output",
			outputs: map[string]interface{}{
				"app_id": "app-1",
				"result": "ok",
			},
			wantOK:  true,
			wantVal: "ok",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotVal, gotOK := getFirstBusinessOutput(tt.outputs)
			if gotOK != tt.wantOK {
				t.Fatalf("getFirstBusinessOutput() ok=%v, want %v", gotOK, tt.wantOK)
			}
			if gotVal != tt.wantVal {
				t.Fatalf("getFirstBusinessOutput() value=%v, want %v", gotVal, tt.wantVal)
			}
		})
	}
}
