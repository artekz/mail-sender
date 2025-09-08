package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestIntegrationEmailFlow tests the complete email processing flow
func TestIntegrationEmailFlow(t *testing.T) {
	// Create temporary directory for test files
	tempDir := t.TempDir()

	// Create test configuration
	testConfigData := Config{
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
				CC:          []string{"cc@example.com"},
				Subject:     "{{.Month}} {{.Year}} Report",
				Content:     "This is the {{.Month}} report for {{.Year}}.",
				ContentType: "text/plain",
				Attachments: filepath.Join(tempDir, "attachments"),
			},
		},
	}

	// Write test config file
	configFile := filepath.Join(tempDir, "test_config.json")
	configJSON, err := json.MarshalIndent(testConfigData, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal test config: %v", err)
	}

	err = os.WriteFile(configFile, configJSON, 0644)
	if err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	// Create attachment folder structure
	attachmentDir := filepath.Join(tempDir, "attachments", "Maj 2025")
	err = os.MkdirAll(attachmentDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create attachment directory: %v", err)
	}

	// Create test attachment files
	testFile1 := filepath.Join(attachmentDir, "report.pdf")
	testFile2 := filepath.Join(attachmentDir, "data.xlsx")

	err = os.WriteFile(testFile1, []byte("fake pdf content"), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file 1: %v", err)
	}

	err = os.WriteFile(testFile2, []byte("fake excel content"), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file 2: %v", err)
	}

	// Test complete flow
	t.Run("Complete email processing flow", func(t *testing.T) {
		// Load and validate config
		config, err := loadAndValidateConfig(configFile)
		if err != nil {
			t.Fatalf("Failed to load config: %v", err)
		}

		// Validate month
		polishMonth, err := validateAndGetPolishMonth("5")
		if err != nil {
			t.Fatalf("Failed to validate month: %v", err)
		}

		if polishMonth != "maj" {
			t.Errorf("Expected 'maj', got '%s'", polishMonth)
		}

		// Create template variables
		templateVars := TemplateVars{
			Month: polishMonth,
			Year:  config.Year,
		}

		// Select emails to send
		emailsToSend, emailIndices := selectEmailsToSend(config.Emails, 1)
		if len(emailsToSend) != 1 {
			t.Errorf("Expected 1 email, got %d", len(emailsToSend))
		}

		// Process email templates
		processedEmail, err := processEmailTemplates(emailsToSend[0], templateVars)
		if err != nil {
			t.Fatalf("Failed to process templates: %v", err)
		}

		expectedSubject := "maj 2025 Report"
		if processedEmail.Subject != expectedSubject {
			t.Errorf("Expected subject '%s', got '%s'", expectedSubject, processedEmail.Subject)
		}

		expectedContent := "This is the maj report for 2025."
		if processedEmail.Content != expectedContent {
			t.Errorf("Expected content '%s', got '%s'", expectedContent, processedEmail.Content)
		}

		// Validate template usage
		err = validateTemplateUsage(emailsToSend, emailIndices, "5")
		if err != nil {
			t.Errorf("Template validation failed: %v", err)
		}
	})
}

// TestIntegrationConfigurationErrors tests various configuration error scenarios
func TestIntegrationConfigurationErrors(t *testing.T) {
	tempDir := t.TempDir()

	tests := []struct {
		name           string
		config         Config
		expectError    bool
		errorSubstring string
	}{
		{
			name: "Missing SMTP password",
			config: Config{
				SMTP: SMTPConfig{
					Host:     "smtp.test.com",
					Port:     587,
					Username: "test@example.com",
					Password: "", // Missing password
				},
				Emails: []EmailConfig{
					{To: []string{"test@example.com"}, Subject: "Test", Content: "Test"},
				},
			},
			expectError:    true,
			errorSubstring: "password is required",
		},
		{
			name: "No emails configured",
			config: Config{
				SMTP: SMTPConfig{
					Host:     "smtp.test.com",
					Port:     587,
					Username: "test@example.com",
					Password: "testpass",
				},
				Emails: []EmailConfig{}, // No emails
			},
			expectError:    true,
			errorSubstring: "at least one email",
		},
		{
			name: "Email with empty content",
			config: Config{
				SMTP: SMTPConfig{
					Host:     "smtp.test.com",
					Port:     587,
					Username: "test@example.com",
					Password: "testpass",
				},
				Emails: []EmailConfig{
					{To: []string{"test@example.com"}, Subject: "Test", Content: ""}, // Empty content
				},
			},
			expectError:    true,
			errorSubstring: "content is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Write test config
			configFile := filepath.Join(tempDir, tt.name+"_config.json")
			configJSON, err := json.MarshalIndent(tt.config, "", "  ")
			if err != nil {
				t.Fatalf("Failed to marshal config: %v", err)
			}

			err = os.WriteFile(configFile, configJSON, 0644)
			if err != nil {
				t.Fatalf("Failed to write config: %v", err)
			}

			// Test loading and validation
			_, err = loadAndValidateConfig(configFile)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if !strings.Contains(err.Error(), tt.errorSubstring) {
					t.Errorf("Expected error containing '%s', got: %v", tt.errorSubstring, err)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

// TestIntegrationTemplateFlow tests the complete template processing flow
func TestIntegrationTemplateFlow(t *testing.T) {
	tests := []struct {
		name            string
		monthInput      string
		expectedMonth   string
		emailSubject    string
		emailContent    string
		expectedSubject string
		expectedContent string
	}{
		{
			name:            "January processing",
			monthInput:      "1",
			expectedMonth:   "styczeń",
			emailSubject:    "{{.Month}} {{.Year}} Newsletter",
			emailContent:    "Welcome to the {{.Month}} edition!",
			expectedSubject: "styczeń 2025 Newsletter",
			expectedContent: "Welcome to the styczeń edition!",
		},
		{
			name:            "December processing",
			monthInput:      "12",
			expectedMonth:   "grudzień",
			emailSubject:    "{{.Month}} Summary",
			emailContent:    "Year-end {{.Month}} summary.",
			expectedSubject: "grudzień Summary",
			expectedContent: "Year-end grudzień summary.",
		},
		{
			name:            "No templates",
			monthInput:      "6",
			expectedMonth:   "czerwiec",
			emailSubject:    "Static Subject",
			emailContent:    "Static content with no templates.",
			expectedSubject: "Static Subject",
			expectedContent: "Static content with no templates.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Validate and get Polish month
			polishMonth, err := validateAndGetPolishMonth(tt.monthInput)
			if err != nil {
				t.Fatalf("Month validation failed: %v", err)
			}

			if polishMonth != tt.expectedMonth {
				t.Errorf("Expected month '%s', got '%s'", tt.expectedMonth, polishMonth)
			}

			// Create template variables
			templateVars := TemplateVars{
				Month: polishMonth,
				Year:  "2025",
			}

			// Create email config
			email := EmailConfig{
				To:      []string{"test@example.com"},
				Subject: tt.emailSubject,
				Content: tt.emailContent,
			}

			// Process templates
			processedEmail, err := processEmailTemplates(email, templateVars)
			if err != nil {
				t.Fatalf("Template processing failed: %v", err)
			}

			if processedEmail.Subject != tt.expectedSubject {
				t.Errorf("Expected subject '%s', got '%s'", tt.expectedSubject, processedEmail.Subject)
			}

			if processedEmail.Content != tt.expectedContent {
				t.Errorf("Expected content '%s', got '%s'", tt.expectedContent, processedEmail.Content)
			}
		})
	}
}

// TestIntegrationEmailSelection tests email selection scenarios
func TestIntegrationEmailSelection(t *testing.T) {
	emails := []EmailConfig{
		{To: []string{"user1@example.com"}, Subject: "Email 1", Content: "Content 1"},
		{To: []string{"user2@example.com"}, Subject: "Email 2", Content: "Content 2"},
		{To: []string{"user3@example.com"}, Subject: "Email 3", Content: "Content 3"},
	}

	tests := []struct {
		name               string
		emailIndex         int
		expectedEmailCount int
		expectedFirstEmail string // Subject of the first email in selection
	}{
		{
			name:               "Select all emails",
			emailIndex:         -1,
			expectedEmailCount: 3,
			expectedFirstEmail: "Email 1",
		},
		{
			name:               "Select first email",
			emailIndex:         1,
			expectedEmailCount: 1,
			expectedFirstEmail: "Email 1",
		},
		{
			name:               "Select second email",
			emailIndex:         2,
			expectedEmailCount: 1,
			expectedFirstEmail: "Email 2",
		},
		{
			name:               "Select third email",
			emailIndex:         3,
			expectedEmailCount: 1,
			expectedFirstEmail: "Email 3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			selectedEmails, indices := selectEmailsToSend(emails, tt.emailIndex)

			if len(selectedEmails) != tt.expectedEmailCount {
				t.Errorf("Expected %d emails, got %d", tt.expectedEmailCount, len(selectedEmails))
			}

			if len(indices) != tt.expectedEmailCount {
				t.Errorf("Expected %d indices, got %d", tt.expectedEmailCount, len(indices))
			}

			if selectedEmails[0].Subject != tt.expectedFirstEmail {
				t.Errorf("Expected first email '%s', got '%s'", tt.expectedFirstEmail, selectedEmails[0].Subject)
			}
		})
	}
}

// BenchmarkIntegrationFullFlow benchmarks the complete email processing flow
func BenchmarkIntegrationFullFlow(b *testing.B) {
	// Setup
	tempDir := b.TempDir()

	config := Config{
		SMTP: SMTPConfig{
			Host: "smtp.test.com", Port: 587,
			Username: "test@example.com", Password: "testpass",
		},
		Year: "2025",
		Emails: []EmailConfig{
			{
				To:      []string{"test@example.com"},
				Subject: "{{.Month}} {{.Year}} Report",
				Content: "Report for {{.Month}} {{.Year}}",
			},
		},
	}

	configFile := filepath.Join(tempDir, "bench_config.json")
	configJSON, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		b.Fatalf("Failed to marshal config: %v", err)
	}

	err = os.WriteFile(configFile, configJSON, 0644)
	if err != nil {
		b.Fatalf("Failed to write config: %v", err)
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		// Load config
		config, err := loadAndValidateConfig(configFile)
		if err != nil {
			b.Fatalf("Config load failed: %v", err)
		}

		// Process month
		polishMonth, err := validateAndGetPolishMonth("5")
		if err != nil {
			b.Fatalf("Month validation failed: %v", err)
		}

		// Create template vars
		templateVars := TemplateVars{Month: polishMonth, Year: config.Year}

		// Select emails
		emailsToSend, _ := selectEmailsToSend(config.Emails, 1)

		// Process templates
		_, err = processEmailTemplates(emailsToSend[0], templateVars)
		if err != nil {
			b.Fatalf("Template processing failed: %v", err)
		}
	}
}
