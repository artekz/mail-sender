package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestHelper provides utilities for testing
type TestHelper struct {
	TempDir string
	t       *testing.T
}

// NewTestHelper creates a new test helper
func NewTestHelper(t *testing.T) *TestHelper {
	return &TestHelper{
		TempDir: t.TempDir(),
		t:       t,
	}
}

// CreateConfigFile creates a temporary config file for testing
func (th *TestHelper) CreateConfigFile(config Config, filename string) string {
	configPath := filepath.Join(th.TempDir, filename)

	configJSON, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		th.t.Fatalf("Failed to marshal config: %v", err)
	}

	err = os.WriteFile(configPath, configJSON, 0644)
	if err != nil {
		th.t.Fatalf("Failed to write config file: %v", err)
	}

	return configPath
}

// CreateAttachmentStructure creates a test attachment folder structure
func (th *TestHelper) CreateAttachmentStructure(baseName, monthYear string, files []string) string {
	attachmentDir := filepath.Join(th.TempDir, baseName)
	monthDir := filepath.Join(attachmentDir, monthYear)

	err := os.MkdirAll(monthDir, 0755)
	if err != nil {
		th.t.Fatalf("Failed to create attachment directory: %v", err)
	}

	for _, filename := range files {
		filePath := filepath.Join(monthDir, filename)
		err = os.WriteFile(filePath, []byte("test content for "+filename), 0644)
		if err != nil {
			th.t.Fatalf("Failed to create test file %s: %v", filename, err)
		}
	}

	return attachmentDir
}

// CreateEmptyDir creates an empty directory for testing
func (th *TestHelper) CreateEmptyDir(name string) string {
	dirPath := filepath.Join(th.TempDir, name)
	err := os.MkdirAll(dirPath, 0755)
	if err != nil {
		th.t.Fatalf("Failed to create empty directory: %v", err)
	}
	return dirPath
}

// errorContains checks if error contains expected message
func errorContains(err error, substr string) bool {
	return err != nil && strings.Contains(err.Error(), substr)
}

// ValidTestConfig returns a valid configuration for testing
func ValidTestConfig() Config {
	return Config{
		SMTP: SMTPConfig{
			Host:     "smtp.test.com",
			Port:     587,
			Username: "test@example.com",
			Password: "testpass",
		},
		Year: "2025",
		Emails: []EmailConfig{
			{
				To:          []string{"recipient@example.com"},
				Subject:     "Test {{.Month}} {{.Year}}",
				Content:     "Test content for {{.Month}}",
				ContentType: "text/plain",
			},
		},
	}
}

// ConfigWithAttachments returns a configuration with attachment settings
func (th *TestHelper) ConfigWithAttachments(attachmentPath string) Config {
	config := ValidTestConfig()
	config.Emails[0].Attachments = attachmentPath
	return config
}

// AssertErrorContains checks if an error contains a specific substring
func AssertErrorContains(t *testing.T, err error, expectedSubstring string) {
	t.Helper()
	if err == nil {
		t.Errorf("Expected error containing '%s', but got no error", expectedSubstring)
		return
	}
	if !errorContains(err, expectedSubstring) {
		t.Errorf("Expected error containing '%s', got: %v", expectedSubstring, err)
	}
}

// AssertNoError checks that no error occurred
func AssertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("Expected no error, but got: %v", err)
	}
}

// AssertEqual checks if two values are equal
func AssertEqual(t *testing.T, expected, actual interface{}) {
	t.Helper()
	if expected != actual {
		t.Errorf("Expected %v, got %v", expected, actual)
	}
}

// TestEdgeCasesWithHelper demonstrates using the test helper
func TestEdgeCasesWithHelper(t *testing.T) {
	helper := NewTestHelper(t)

	// Test valid config with attachments
	attachmentDir := helper.CreateAttachmentStructure("test_attachments", "Maj 2025",
		[]string{"file1.txt", "file2.pdf"})

	config := helper.ConfigWithAttachments(attachmentDir)
	configFile := helper.CreateConfigFile(config, "test_config.json")

	loadedConfig, err := loadAndValidateConfig(configFile)
	AssertNoError(t, err)
	AssertEqual(t, config.SMTP.Host, loadedConfig.SMTP.Host)
	AssertEqual(t, config.Year, loadedConfig.Year)

	// Use helper to verify attachment directory was created
	if _, err := os.Stat(attachmentDir); os.IsNotExist(err) {
		t.Errorf("Attachment directory was not created: %s", attachmentDir)
	}
}

// TestMonthValidationEdgeCases tests additional edge cases for month validation
func TestMonthValidationEdgeCases(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedMonth string
		expectError   bool
	}{
		{"Leading zero month", "01", "styczeń", false},
		{"Month with whitespace", " 5 ", "", true}, // Should fail due to extra whitespace
		{"Decimal month", "5.0", "", true},
		{"Very large number", "999999999999", "", true},
		{"Negative zero", "-0", "", true},
		{"Plus sign", "+5", "", true},
		{"Hexadecimal", "0x5", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := validateAndGetPolishMonth(tt.input)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error for input %q, but got none", tt.input)
				}
			} else {
				AssertNoError(t, err)
				AssertEqual(t, tt.expectedMonth, result)
			}
		})
	}
}

// TestConfigValidationEdgeCases tests additional config validation scenarios
func TestConfigValidationEdgeCases(t *testing.T) {
	// We don't need the helper for these tests since we're not creating files
	tests := []struct {
		name        string
		configSetup func() Config
		expectError bool
		errorMsg    string
	}{
		{
			name: "Config with extremely long email list",
			configSetup: func() Config {
				config := ValidTestConfig()
				// Create a large number of recipients
				largeToList := make([]string, 1000)
				for i := 0; i < 1000; i++ {
					largeToList[i] = "user" + string(rune(i)) + "@example.com"
				}
				config.Emails[0].To = largeToList
				return config
			},
			expectError: false,
		},
		{
			name: "Config with zero port",
			configSetup: func() Config {
				config := ValidTestConfig()
				config.SMTP.Port = 0
				return config
			},
			expectError: true,
			errorMsg:    "port must be a positive number",
		},
		{
			name: "Config with extremely long subject",
			configSetup: func() Config {
				config := ValidTestConfig()
				// Create a 10KB subject line
				longSubject := make([]byte, 10240)
				for i := range longSubject {
					longSubject[i] = 'A'
				}
				config.Emails[0].Subject = string(longSubject)
				return config
			},
			expectError: false, // Should be valid, even if impractical
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := tt.configSetup()
			err := validateConfig(&config)

			if tt.expectError {
				AssertErrorContains(t, err, tt.errorMsg)
			} else {
				AssertNoError(t, err)
			}
		})
	}
}

// BenchmarkTestHelperOperations benchmarks test helper operations
func BenchmarkTestHelperOperations(b *testing.B) {
	b.Run("CreateConfigFile", func(b *testing.B) {
		config := ValidTestConfig()
		for i := 0; i < b.N; i++ {
			helper := &TestHelper{TempDir: b.TempDir()}
			helper.CreateConfigFile(config, "bench_config.json")
		}
	})

	b.Run("CreateAttachmentStructure", func(b *testing.B) {
		files := []string{"file1.txt", "file2.pdf", "file3.docx"}
		for i := 0; i < b.N; i++ {
			helper := &TestHelper{TempDir: b.TempDir()}
			helper.CreateAttachmentStructure("bench_attachments", "Maj 2025", files)
		}
	})
}
