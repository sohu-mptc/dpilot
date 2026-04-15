package conditionnode

import (
	"testing"

	"github.com/sohu-mptc/dpilot/server/pkg/core/difyengine/constant"
)

func TestDoNumberCompare(t *testing.T) {
	tests := []struct {
		name    string
		left    string
		right   string
		op      string
		want    bool
		wantErr bool
	}{
		{"exists_true", "1", "", constant.Exists.String(), true, false},
		{"exists_false", "", "", constant.Exists.String(), false, false},
		{"notexists_true", "", "", constant.NotExists.String(), true, false},
		{"equal_true", "2.5", "2.5", constant.Equal.String(), true, false},
		{"notequal_true", "2.5", "3.5", constant.NotEqual.String(), true, false},
		{"greater_true", "5", "3", constant.Greater.String(), true, false},
		{"less_true", "1", "3", constant.Less.String(), true, false},
		{"greater_equal_true", "3", "3", constant.GreaterEqual.String(), true, false},
		{"less_equal_true", "2", "2", constant.LessEqual.String(), true, false},
		{"invalid_left", "abc", "1", constant.Equal.String(), false, true},
		{"invalid_operator", "1", "1", "unknown_op", false, true},
	}

	for _, tc := range tests {
		got, err := doNumberCompare(tc.left, tc.right, tc.op, nil)
		if (err != nil) != tc.wantErr {
			t.Fatalf("%s: unexpected error state: %v", tc.name, err)
		}
		if got != tc.want {
			t.Fatalf("%s: want %v got %v", tc.name, tc.want, got)
		}
	}
}

func TestDoStringCompare(t *testing.T) {
	tests := []struct {
		name    string
		left    string
		right   string
		op      string
		want    bool
		wantErr bool
	}{
		{"contains_true", "hello world", "world", constant.Contains.String(), true, false},
		{"notcontains_true", "hello", "world", constant.NotContains.String(), true, false},
		{"startwith_true", "prefix_value", "prefix", constant.StartWith.String(), true, false},
		{"endwith_true", "value_suffix", "suffix", constant.EndWith.String(), true, false},
		{"is_true", "same", "same", constant.Is.String(), true, false},
		{"isnot_true", "a", "b", constant.IsNot.String(), true, false},
		{"empty_true", "", "", constant.Empty.String(), true, false},
		{"notempty_true", "x", "", constant.NotEmpty.String(), true, false},
		{"invalid_operator", "a", "b", "unknown_op", false, true},
	}

	for _, tc := range tests {
		got, err := doStringCompare(tc.left, tc.right, tc.op, nil)
		if (err != nil) != tc.wantErr {
			t.Fatalf("%s: unexpected error state: %v", tc.name, err)
		}
		if got != tc.want {
			t.Fatalf("%s: want %v got %v", tc.name, tc.want, got)
		}
	}
}

func TestDoGroupCompareAndContains(t *testing.T) {
	// contains helper
	arr := []string{"a", "b", "c"}
	if !contains(arr, "b") {
		t.Fatalf("contains: expected true for value 'b'")
	}
	if contains(arr, "x") {
		t.Fatalf("contains: expected false for value 'x'")
	}

	tests := []struct {
		name    string
		left    string
		right   string
		op      string
		want    bool
		wantErr bool
	}{
		{"in_true", "a", `["a","b"]`, constant.In.String(), true, false},
		{"notin_true", "x", `["a","b"]`, constant.NotIn.String(), true, false},
		{"invalid_json", "a", `notjson`, constant.In.String(), false, true},
		{"other_operator", "a", `["a"]`, "unknown_op", false, false}, // returns false,nil for unknown operators
	}

	for _, tc := range tests {
		got, err := doGroupCompare(tc.left, tc.right, tc.op)
		if (err != nil) != tc.wantErr {
			t.Fatalf("%s: unexpected error state: %v", tc.name, err)
		}
		if got != tc.want {
			t.Fatalf("%s: want %v got %v", tc.name, tc.want, got)
		}
	}
}
