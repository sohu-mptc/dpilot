package fileutils

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

var (
	ErrPathTraversal = errors.New("path traversal detected")
	ErrInvalidPath   = errors.New("invalid path")
)

// ValidatePath checks if a path is safe and doesn't contain path traversal attempts
func ValidatePath(basePath, targetPath string) error {
	if targetPath == "" {
		return ErrInvalidPath
	}

	// Check for null bytes
	if strings.Contains(targetPath, "\x00") {
		return ErrInvalidPath
	}

	// Clean the paths
	cleanBase := filepath.Clean(basePath)
	cleanTarget := filepath.Clean(targetPath)

	// Make absolute if not already
	if !filepath.IsAbs(cleanTarget) {
		cleanTarget = filepath.Join(cleanBase, cleanTarget)
	}

	// Check if target is within base
	relPath, err := filepath.Rel(cleanBase, cleanTarget)
	if err != nil {
		return fmt.Errorf("failed to get relative path: %w", err)
	}

	// Check for path traversal
	if strings.HasPrefix(relPath, "..") || strings.Contains(relPath, string(filepath.Separator)+"..") {
		return ErrPathTraversal
	}

	return nil
}

// SafeJoin safely joins path components and validates the result
func SafeJoin(basePath string, components ...string) (string, error) {
	result := basePath
	for _, component := range components {
		// Check each component for dangerous patterns
		if strings.Contains(component, "..") {
			return "", ErrPathTraversal
		}
		if strings.Contains(component, "\x00") {
			return "", ErrInvalidPath
		}
		result = filepath.Join(result, component)
	}

	// Validate the final path
	if err := ValidatePath(basePath, result); err != nil {
		return "", err
	}

	return result, nil
}

// IsPathWithinBase checks if a path is within a base directory
func IsPathWithinBase(basePath, targetPath string) bool {
	cleanBase := filepath.Clean(basePath)
	cleanTarget := filepath.Clean(targetPath)

	// Make absolute
	if !filepath.IsAbs(cleanTarget) {
		cleanTarget = filepath.Join(cleanBase, cleanTarget)
	}

	relPath, err := filepath.Rel(cleanBase, cleanTarget)
	if err != nil {
		return false
	}

	// Check if relative path goes outside base
	return !strings.HasPrefix(relPath, "..") && !strings.Contains(relPath, string(filepath.Separator)+"..")
}
