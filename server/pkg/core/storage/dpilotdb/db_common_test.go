package dpilotdb

import (
	"testing"
)

func TestGetDriverName(t *testing.T) {
	tests := []struct {
		name     string
		dbType   string
		expected string
	}{
		{
			name:     "postgres driver",
			dbType:   DBTypePostgres,
			expected: "postgres",
		},
		{
			name:     "mysql driver",
			dbType:   DBTypeMySQL,
			expected: "mysql",
		},
		{
			name:     "sqlite driver",
			dbType:   DBTypeSQLite,
			expected: "sqlite",
		},
		{
			name:     "unknown defaults to sqlite",
			dbType:   "unknown",
			expected: "sqlite",
		},
		{
			name:     "empty defaults to sqlite",
			dbType:   "",
			expected: "sqlite",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getDriverName(tt.dbType)
			if result != tt.expected {
				t.Errorf("getDriverName(%q) = %q, want %q", tt.dbType, result, tt.expected)
			}
		})
	}
}

func TestIsDigit(t *testing.T) {
	tests := []struct {
		name     string
		c        byte
		expected bool
	}{
		{name: "0 is digit", c: '0', expected: true},
		{name: "5 is digit", c: '5', expected: true},
		{name: "9 is digit", c: '9', expected: true},
		{name: "a is not digit", c: 'a', expected: false},
		{name: "space is not digit", c: ' ', expected: false},
		{name: "symbol is not digit", c: '$', expected: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isDigit(tt.c)
			if result != tt.expected {
				t.Errorf("isDigit(%q) = %v, want %v", tt.c, result, tt.expected)
			}
		})
	}
}

func TestReplacePlaceholders(t *testing.T) {
	tests := []struct {
		name     string
		sqlStr   string
		expected string
	}{
		{
			name:     "simple select",
			sqlStr:   "SELECT * FROM users WHERE id = $1",
			expected: "SELECT * FROM users WHERE id = ?",
		},
		{
			name:     "multiple placeholders",
			sqlStr:   "SELECT * FROM users WHERE id = $1 AND name = $2",
			expected: "SELECT * FROM users WHERE id = ? AND name = ?",
		},
		{
			name:     "insert statement",
			sqlStr:   "INSERT INTO users (name, email) VALUES ($1, $2)",
			expected: "INSERT INTO users (name, email) VALUES (?, ?)",
		},
		{
			name:     "placeholder in single quote - should not replace",
			sqlStr:   "SELECT * FROM users WHERE name = '$1'",
			expected: "SELECT * FROM users WHERE name = '$1'",
		},
		{
			name:     "placeholder in double quote - should not replace",
			sqlStr:   `SELECT * FROM users WHERE name = "$1"`,
			expected: `SELECT * FROM users WHERE name = "$1"`,
		},
		{
			name:     "mixed quoted and unquoted",
			sqlStr:   "SELECT * FROM users WHERE id = $1 AND name = '$2'",
			expected: "SELECT * FROM users WHERE id = ? AND name = '$2'",
		},
		{
			name:     "no placeholders",
			sqlStr:   "SELECT * FROM users",
			expected: "SELECT * FROM users",
		},
		{
			name:     "dollar sign not followed by digit",
			sqlStr:   "SELECT * FROM users WHERE name = $test",
			expected: "SELECT * FROM users WHERE name = $test",
		},
		{
			name:     "multi-digit placeholders",
			sqlStr:   "SELECT * FROM users WHERE id = $10 AND status = $11",
			expected: "SELECT * FROM users WHERE id = ? AND status = ?",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := replacePlaceholders(tt.sqlStr)
			if result != tt.expected {
				t.Errorf("replacePlaceholders(%q) = %q, want %q", tt.sqlStr, result, tt.expected)
			}
		})
	}
}

func TestManagedRows(t *testing.T) {
	// Test ManagedRows methods behavior when rows is nil
	// This test mainly verifies the safety of Close() method
	mr := &ManagedRows{
		rows: nil,
		db:   nil,
	}

	// Test that Rows() returns nil
	if mr.Rows() != nil {
		t.Error("Rows() should return nil when rows is nil")
	}

	// Test that Close() does not panic when nil
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Close() panicked: %v", r)
			}
		}()
		err := mr.Close()
		if err != nil {
			t.Errorf("Close() returned error: %v", err)
		}
	}()
}