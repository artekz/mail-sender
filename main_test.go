package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Test data for configuration testing
var testConfig = Config{
	SMTP: SMTPConfig{
		Host:     "smtp.gmail.com",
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

// TestValidateAndGetPolishMonth tests month validation and conversion
func TestValidateAndGetPolishMonth(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectedMonth string
		expectError   bool
	}{
		{"Valid month 1", "1", "styczeń", false},
		{"Valid month 5", "5", "maj", false},
		{"Valid month 12", "12", "grudzień", false},
		{"Empty string", "", "", false},
		{"Invalid month 0", "0", "", true},
		{"Invalid month 13", "13", "", true},
		{"Non-numeric", "abc", "", true},
		{"Negative number", "-1", "", true},
		{"Valid month 7", "7", "lipiec", false},
		{"Valid month 9", "9", "wrzesień", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := validateAndGetPolishMonth(tt.input)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error for input %q, but got none", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for input %q: %v", tt.input, err)
				}
				if result != tt.expectedMonth {
					t.Errorf("Expected %q, got %q for input %q", tt.expectedMonth, result, tt.input)
				}
			}
		})
	}
}

// TestCapitalizeFirst tests the capitalization function
func TestCapitalizeFirst(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Normal word", "hello", "Hello"},
		{"Already capitalized", "Hello", "Hello"},
		{"Polish month", "styczeń", "Styczeń"},
		{"Polish with special chars", "wrzesień", "Wrzesień"},
		{"Empty string", "", ""},
		{"Single char", "a", "A"},
		{"Number", "5test", "5test"},
		{"Special characters", "ąęć", "Ąęć"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := capitalizeFirst(tt.input)
			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
		})
	}
}

// TestProcessTemplate tests template processing
func TestProcessTemplate(t *testing.T) {
	templateVars := TemplateVars{
		Month: "styczeń",
		Year:  "2025",
	}

	tests := []struct {
		name        string
		template    string
		expected    string
		expectError bool
	}{
		{"Simple template", "Hello {{.Month}}", "Hello styczeń", false},
		{"Multiple variables", "{{.Month}} {{.Year}}", "styczeń 2025", false},
		{"No template", "Plain text", "Plain text", false},
		{"Complex template", "Report for {{.Month}} {{.Year}} is ready", "Report for styczeń 2025 is ready", false},
		{"Invalid template", "{{.InvalidVar}}", "", true},
		{"Malformed template", "{{Month}}", "", true},
		{"Empty template", "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := processTemplate(tt.template, templateVars)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error for template %q, but got none", tt.template)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for template %q: %v", tt.template, err)
				}
				if result != tt.expected {
					t.Errorf("Expected %q, got %q", tt.expected, result)
				}
			}
		})
	}
}

// TestProcessEmailTemplates tests email template processing
func TestProcessEmailTemplates(t *testing.T) {
	templateVars := TemplateVars{
		Month: "maj",
		Year:  "2025",
	}

	email := EmailConfig{
		To:      []string{"test@example.com"},
		Subject: "{{.Month}} {{.Year}} Newsletter",
		Content: "Welcome to {{.Month}} newsletter!",
	}

	result, err := processEmailTemplates(email, templateVars)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	expectedSubject := "maj 2025 Newsletter"
	expectedContent := "Welcome to maj newsletter!"

	if result.Subject != expectedSubject {
		t.Errorf("Expected subject %q, got %q", expectedSubject, result.Subject)
	}

	if result.Content != expectedContent {
		t.Errorf("Expected content %q, got %q", expectedContent, result.Content)
	}

	// Ensure other fields are preserved
	if !reflect.DeepEqual(result.To, email.To) {
		t.Errorf("To field was modified")
	}
}

// TestValidateConfig tests configuration validation
func TestValidateConfig(t *testing.T) {
	// Create a temporary directory for attachment testing
	tempDir := t.TempDir()

	tests := []struct {
		name        string
		config      *Config
		expectError bool
		setupFunc   func() string // Returns path to setup
	}{
		{
			name:        "Valid config",
			config:      &testConfig,
			expectError: false,
		},
		{
			name: "Missing SMTP host",
			config: &Config{
				SMTP:   SMTPConfig{Port: 587, Username: "test", Password: "pass"},
				Emails: []EmailConfig{{To: []string{"test@example.com"}, Subject: "Test", Content: "Test"}},
			},
			expectError: true,
		},
		{
			name: "Invalid SMTP port",
			config: &Config{
				SMTP:   SMTPConfig{Host: "smtp.gmail.com", Port: -1, Username: "test", Password: "pass"},
				Emails: []EmailConfig{{To: []string{"test@example.com"}, Subject: "Test", Content: "Test"}},
			},
			expectError: true,
		},
		{
			name: "Missing recipients",
			config: &Config{
				SMTP:   SMTPConfig{Host: "smtp.gmail.com", Port: 587, Username: "test", Password: "pass"},
				Emails: []EmailConfig{{To: []string{}, Subject: "Test", Content: "Test"}},
			},
			expectError: true,
		},
		{
			name: "Missing subject",
			config: &Config{
				SMTP:   SMTPConfig{Host: "smtp.gmail.com", Port: 587, Username: "test", Password: "pass"},
				Emails: []EmailConfig{{To: []string{"test@example.com"}, Subject: "", Content: "Test"}},
			},
			expectError: true,
		},
		{
			name: "Invalid attachment folder",
			config: &Config{
				SMTP: SMTPConfig{Host: "smtp.gmail.com", Port: 587, Username: "test", Password: "pass"},
				Emails: []EmailConfig{{
					To:          []string{"test@example.com"},
					Subject:     "Test",
					Content:     "Test",
					Attachments: "/nonexistent/path",
				}},
			},
			expectError: true,
		},
		{
			name: "Valid attachment folder",
			config: &Config{
				SMTP: SMTPConfig{Host: "smtp.gmail.com", Port: 587, Username: "test", Password: "pass"},
				Emails: []EmailConfig{{
					To:          []string{"test@example.com"},
					Subject:     "Test",
					Content:     "Test",
					Attachments: tempDir,
				}},
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateConfig(tt.config)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

// TestSelectEmailsToSend tests email selection logic
func TestSelectEmailsToSend(t *testing.T) {
	emails := []EmailConfig{
		{To: []string{"test1@example.com"}, Subject: "Email 1"},
		{To: []string{"test2@example.com"}, Subject: "Email 2"},
		{To: []string{"test3@example.com"}, Subject: "Email 3"},
	}

	tests := []struct {
		name          string
		emailIndex    int
		expectedCount int
		expectedIndex int // For single email selection
	}{
		{"Send all emails (-1)", -1, 3, -1},
		{"Send all emails (0)", 0, 3, -1},
		{"Send first email", 1, 1, 0},
		{"Send second email", 2, 1, 1},
		{"Send third email", 3, 1, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			selectedEmails, indices := selectEmailsToSend(emails, tt.emailIndex)

			if len(selectedEmails) != tt.expectedCount {
				t.Errorf("Expected %d emails, got %d", tt.expectedCount, len(selectedEmails))
			}

			if len(indices) != tt.expectedCount {
				t.Errorf("Expected %d indices, got %d", tt.expectedCount, len(indices))
			}

			if tt.expectedIndex != -1 {
				// Single email test
				if selectedEmails[0].Subject != emails[tt.expectedIndex].Subject {
					t.Errorf("Expected email %d, got different email", tt.expectedIndex)
				}
				if indices[0] != tt.emailIndex {
					t.Errorf("Expected index %d, got %d", tt.emailIndex, indices[0])
				}
			}
		})
	}
}

// TestValidateTemplateUsage tests template usage validation
func TestValidateTemplateUsage(t *testing.T) {
	emailsWithTemplates := []EmailConfig{
		{Subject: "{{.Month}} Report", Content: "Report for {{.Year}}"},
		{Subject: "Plain subject", Content: "Plain content"},
	}

	emailsWithoutTemplates := []EmailConfig{
		{Subject: "Plain subject", Content: "Plain content"},
	}

	indices := []int{1, 2}

	tests := []struct {
		name        string
		emails      []EmailConfig
		indices     []int
		month       string
		expectError bool
	}{
		{"Templates with month provided", emailsWithTemplates, indices, "5", false},
		{"Templates without month", emailsWithTemplates, indices, "", true},
		{"No templates without month", emailsWithoutTemplates, []int{1}, "", false},
		{"No templates with month", emailsWithoutTemplates, []int{1}, "5", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTemplateUsage(tt.emails, tt.indices, tt.month)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

// TestLoadConfig tests configuration loading
func TestLoadConfig(t *testing.T) {
	// Create a temporary config file
	tempDir := t.TempDir()
	configFile := filepath.Join(tempDir, "test_config.json")

	// Valid config JSON
	validJSON, err := json.MarshalIndent(testConfig, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal test config: %v", err)
	}

	err = os.WriteFile(configFile, validJSON, 0644)
	if err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	// Test valid config
	config, err := loadConfig(configFile)
	if err != nil {
		t.Errorf("Unexpected error loading valid config: %v", err)
	}

	if config.SMTP.Host != testConfig.SMTP.Host {
		t.Errorf("Expected host %q, got %q", testConfig.SMTP.Host, config.SMTP.Host)
	}

	// Test default content type setting
	if config.Emails[0].ContentType != "text/plain" {
		t.Errorf("Expected default content type to be set")
	}

	// Test nonexistent file
	_, err = loadConfig("/nonexistent/file.json")
	if err == nil {
		t.Errorf("Expected error for nonexistent file")
	}

	// Test invalid JSON
	invalidJSONFile := filepath.Join(tempDir, "invalid.json")
	err = os.WriteFile(invalidJSONFile, []byte("invalid json"), 0644)
	if err != nil {
		t.Fatalf("Failed to write invalid JSON file: %v", err)
	}

	_, err = loadConfig(invalidJSONFile)
	if err == nil {
		t.Errorf("Expected error for invalid JSON")
	}
}

// Benchmark tests
func BenchmarkValidateAndGetPolishMonth(b *testing.B) {
	for i := 0; i < b.N; i++ {
		validateAndGetPolishMonth("5")
	}
}

func BenchmarkProcessTemplate(b *testing.B) {
	templateVars := TemplateVars{Month: "maj", Year: "2025"}
	template := "{{.Month}} {{.Year}} Newsletter"

	for i := 0; i < b.N; i++ {
		processTemplate(template, templateVars)
	}
}

func BenchmarkCapitalizeFirst(b *testing.B) {
	for i := 0; i < b.N; i++ {
		capitalizeFirst("wrzesień")
	}
}

// TestErrorMessages tests specific error message content
func TestErrorMessages(t *testing.T) {
	// Test month validation error messages
	_, err := validateAndGetPolishMonth("13")
	if !errorContains(err, "Must be between 1 and 12") {
		t.Errorf("Expected range error message, got: %v", err)
	}

	_, err = validateAndGetPolishMonth("abc")
	if !errorContains(err, "Must be a number") {
		t.Errorf("Expected format error message, got: %v", err)
	}

	// Test template error
	_, err = processTemplate("{{.InvalidVar}}", TemplateVars{})
	if err == nil {
		t.Errorf("Expected template error for invalid variable")
	}
}
