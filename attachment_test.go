package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/gomail.v2"
)

// TestAddAttachments tests the attachment functionality
func TestAddAttachments(t *testing.T) {
	// Create temporary directory structure
	tempDir := t.TempDir()
	attachmentDir := filepath.Join(tempDir, "attachments")
	err := os.MkdirAll(attachmentDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create attachment directory: %v", err)
	}

	// Test data
	templateVars := TemplateVars{
		Month: "maj",
		Year:  "2025",
	}

	tests := []struct {
		name          string
		setupFunc     func() string // Returns the folder path to test
		expectError   bool
		forceEmpty    bool
		errorContains string
	}{
		{
			name: "Valid attachments folder with files",
			setupFunc: func() string {
				// Create month/year subfolder with files
				subDir := filepath.Join(attachmentDir, "Maj 2025")
				err := os.MkdirAll(subDir, 0755)
				if err != nil {
					t.Fatalf("Failed to create subfolder: %v", err)
				}

				// Create test files
				testFile1 := filepath.Join(subDir, "test1.txt")
				testFile2 := filepath.Join(subDir, "test2.pdf")

				err = os.WriteFile(testFile1, []byte("test content 1"), 0644)
				if err != nil {
					t.Fatalf("Failed to create test file 1: %v", err)
				}

				err = os.WriteFile(testFile2, []byte("test content 2"), 0644)
				if err != nil {
					t.Fatalf("Failed to create test file 2: %v", err)
				}

				return attachmentDir
			},
			expectError: false,
		},
		{
			name: "Empty attachments folder without force",
			setupFunc: func() string {
				emptyDir := filepath.Join(tempDir, "empty_attachments")
				err := os.MkdirAll(emptyDir, 0755)
				if err != nil {
					t.Fatalf("Failed to create empty attachment directory: %v", err)
				}

				// Create empty month/year subfolder
				subDir := filepath.Join(emptyDir, "Maj 2025")
				err = os.MkdirAll(subDir, 0755)
				if err != nil {
					t.Fatalf("Failed to create empty subfolder: %v", err)
				}

				return emptyDir
			},
			expectError:   true,
			forceEmpty:    false,
			errorContains: "attachment folder is empty",
		},
		{
			name: "Empty attachments folder with force",
			setupFunc: func() string {
				forceDir := filepath.Join(tempDir, "force_attachments")
				err := os.MkdirAll(forceDir, 0755)
				if err != nil {
					t.Fatalf("Failed to create force attachment directory: %v", err)
				}

				// Create empty month/year subfolder
				subDir := filepath.Join(forceDir, "Maj 2025")
				err = os.MkdirAll(subDir, 0755)
				if err != nil {
					t.Fatalf("Failed to create force subfolder: %v", err)
				}

				return forceDir
			},
			expectError: false,
			forceEmpty:  true,
		},
		{
			name: "Nonexistent base folder",
			setupFunc: func() string {
				return "/nonexistent/path"
			},
			expectError:   true,
			errorContains: "attachment folder does not exist",
		},
		{
			name: "Nonexistent month/year subfolder",
			setupFunc: func() string {
				noSubDir := filepath.Join(tempDir, "no_sub_attachments")
				err := os.MkdirAll(noSubDir, 0755)
				if err != nil {
					t.Fatalf("Failed to create no-sub attachment directory: %v", err)
				}
				return noSubDir
			},
			expectError:   true,
			errorContains: "month/year subfolder does not exist",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			folderPath := tt.setupFunc()

			// Create a test gomail message
			m := gomail.NewMessage()

			err := addAttachments(m, folderPath, templateVars, tt.forceEmpty)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if tt.errorContains != "" && !errorContains(err, tt.errorContains) {
					t.Errorf("Expected error to contain %q, got: %v", tt.errorContains, err)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}
		})
	}
}

// TestAddAttachmentsWithSubdirectories tests that subdirectories are ignored
func TestAddAttachmentsWithSubdirectories(t *testing.T) {
	tempDir := t.TempDir()
	attachmentDir := filepath.Join(tempDir, "mixed_attachments")

	// Create month/year subfolder
	subDir := filepath.Join(attachmentDir, "Maj 2025")
	err := os.MkdirAll(subDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create subfolder: %v", err)
	}

	// Create a file and a subdirectory
	testFile := filepath.Join(subDir, "test.txt")
	err = os.WriteFile(testFile, []byte("test content"), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	testSubDir := filepath.Join(subDir, "subdir")
	err = os.MkdirAll(testSubDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create test subdirectory: %v", err)
	}

	templateVars := TemplateVars{Month: "maj", Year: "2025"}
	m := gomail.NewMessage()

	err = addAttachments(m, attachmentDir, templateVars, false)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	// We can't easily verify the exact attachments without accessing gomail internals,
	// but we can verify no error occurred and the function completed successfully
}

// TestCapitalizeFirstEdgeCases tests edge cases for capitalization
func TestCapitalizeFirstEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Empty string", "", ""},
		{"Single lowercase", "a", "A"},
		{"Single uppercase", "A", "A"},
		{"Polish ą", "ąb", "Ąb"},
		{"Polish ę", "ęć", "Ęć"},
		{"Polish ł", "łódź", "Łódź"},
		{"Polish ń", "ńć", "Ńć"},
		{"Polish ó", "ółówka", "Ółówka"},
		{"Polish ś", "ślimak", "Ślimak"},
		{"Polish ź", "źrebak", "Źrebak"},
		{"Polish ż", "żółw", "Żółw"},
		{"Number first", "1abc", "1abc"},
		{"Space first", " abc", " abc"},
		{"Special char first", "!abc", "!abc"},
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

// BenchmarkAddAttachments benchmarks the attachment function
func BenchmarkAddAttachments(b *testing.B) {
	// Setup
	tempDir := b.TempDir()
	attachmentDir := filepath.Join(tempDir, "bench_attachments")
	subDir := filepath.Join(attachmentDir, "Maj 2025")
	err := os.MkdirAll(subDir, 0755)
	if err != nil {
		b.Fatalf("Failed to create subfolder: %v", err)
	}

	// Create multiple test files
	for i := 0; i < 10; i++ {
		testFile := filepath.Join(subDir, fmt.Sprintf("test%d.txt", i))
		err = os.WriteFile(testFile, []byte("test content"), 0644)
		if err != nil {
			b.Fatalf("Failed to create test file: %v", err)
		}
	}

	templateVars := TemplateVars{Month: "maj", Year: "2025"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		m := gomail.NewMessage()
		addAttachments(m, attachmentDir, templateVars, false)
	}
}

// TestAttachmentFolderCaseSensitivity tests case sensitivity of folder names
func TestAttachmentFolderCaseSensitivity(t *testing.T) {
	tempDir := t.TempDir()
	attachmentDir := filepath.Join(tempDir, "case_test")

	// Create properly capitalized folder
	subDir := filepath.Join(attachmentDir, "Maj 2025")
	err := os.MkdirAll(subDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create subfolder: %v", err)
	}

	testFile := filepath.Join(subDir, "test.txt")
	err = os.WriteFile(testFile, []byte("test content"), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Test with properly capitalized month
	templateVars := TemplateVars{Month: "maj", Year: "2025"}
	m := gomail.NewMessage()

	err = addAttachments(m, attachmentDir, templateVars, false)
	if err != nil {
		t.Errorf("Unexpected error with proper capitalization: %v", err)
	}
}
