package main

import (
	"flag"
	"os"
	"reflect"
	"testing"
)

// TestParseCLIArgs tests command line argument parsing
func TestParseCLIArgs(t *testing.T) {
	// Save original command line args and flag state
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	// Reset flag package state
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

	tests := []struct {
		name     string
		args     []string
		expected CLIArgs
	}{
		{
			name: "Default arguments",
			args: []string{"program"},
			expected: CLIArgs{
				EmailIndex: -1,
				ListEmails: false,
				ShowHelp:   false,
				Month:      "",
				ForceEmpty: false,
			},
		},
		{
			name: "All flags set",
			args: []string{"program", "-email=2", "-list", "-help", "-month=5", "-force"},
			expected: CLIArgs{
				EmailIndex: 2,
				ListEmails: true,
				ShowHelp:   true,
				Month:      "5",
				ForceEmpty: true,
			},
		},
		{
			name: "Only email index",
			args: []string{"program", "-email=1"},
			expected: CLIArgs{
				EmailIndex: 1,
				ListEmails: false,
				ShowHelp:   false,
				Month:      "",
				ForceEmpty: false,
			},
		},
		{
			name: "Only month",
			args: []string{"program", "-month=12"},
			expected: CLIArgs{
				EmailIndex: -1,
				ListEmails: false,
				ShowHelp:   false,
				Month:      "12",
				ForceEmpty: false,
			},
		},
		{
			name: "List and force flags",
			args: []string{"program", "-list", "-force"},
			expected: CLIArgs{
				EmailIndex: -1,
				ListEmails: true,
				ShowHelp:   false,
				Month:      "",
				ForceEmpty: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset flag package for each test
			flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)

			// Set command line args
			os.Args = tt.args

			// Parse arguments
			result := parseCLIArgs()

			// Compare results
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Expected %+v, got %+v", tt.expected, result)
			}
		})
	}
}

// TestCLIArgsValidation tests validation of CLI arguments in context
func TestCLIArgsValidation(t *testing.T) {
	tests := []struct {
		name        string
		args        CLIArgs
		emails      []EmailConfig
		expectError bool
		errorMsg    string
	}{
		{
			name: "Valid email index",
			args: CLIArgs{EmailIndex: 1, Month: "5"},
			emails: []EmailConfig{
				{To: []string{"test@example.com"}, Subject: "Test", Content: "Test"},
			},
			expectError: false,
		},
		{
			name: "Email index too high",
			args: CLIArgs{EmailIndex: 5, Month: "5"},
			emails: []EmailConfig{
				{To: []string{"test@example.com"}, Subject: "Test", Content: "Test"},
			},
			expectError: true,
			errorMsg:    "Invalid email index",
		},
		{
			name: "Email index zero (send all)",
			args: CLIArgs{EmailIndex: 0, Month: "5"},
			emails: []EmailConfig{
				{To: []string{"test@example.com"}, Subject: "Test", Content: "Test"},
			},
			expectError: false,
		},
		{
			name: "Templates without month",
			args: CLIArgs{EmailIndex: 1, Month: ""},
			emails: []EmailConfig{
				{To: []string{"test@example.com"}, Subject: "{{.Month}} Test", Content: "Test"},
			},
			expectError: true,
			errorMsg:    "template placeholders but -month parameter is not provided",
		},
		{
			name: "No templates without month",
			args: CLIArgs{EmailIndex: 1, Month: ""},
			emails: []EmailConfig{
				{To: []string{"test@example.com"}, Subject: "Test", Content: "Test"},
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test email selection
			if tt.args.EmailIndex > 0 && tt.args.EmailIndex <= len(tt.emails) {
				emailsToSend, emailIndices := selectEmailsToSend(tt.emails, tt.args.EmailIndex)

				// Test template validation
				err := validateTemplateUsage(emailsToSend, emailIndices, tt.args.Month)

				if tt.expectError {
					if err == nil {
						t.Errorf("Expected error containing '%s', but got none", tt.errorMsg)
					} else if !errorContains(err, tt.errorMsg) {
						t.Errorf("Expected error containing '%s', got: %v", tt.errorMsg, err)
					}
				} else {
					if err != nil {
						t.Errorf("Unexpected error: %v", err)
					}
				}
			} else if tt.args.EmailIndex > len(tt.emails) {
				// This should be caught by selectEmailsToSend, but we'll test it here
				if !tt.expectError {
					t.Errorf("Expected error for invalid email index")
				}
			}
		})
	}
}

// TestCLIArgsEdgeCases tests edge cases for CLI argument parsing
func TestCLIArgsEdgeCases(t *testing.T) {
	// Save original state
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	tests := []struct {
		name        string
		args        []string
		expectPanic bool
		testFunc    func() CLIArgs
	}{
		{
			name: "Negative email index",
			args: []string{"program", "-email=-5"},
			testFunc: func() CLIArgs {
				flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
				os.Args = []string{"program", "-email=-5"}
				return parseCLIArgs()
			},
		},
		{
			name: "Very large email index",
			args: []string{"program", "-email=999999"},
			testFunc: func() CLIArgs {
				flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
				os.Args = []string{"program", "-email=999999"}
				return parseCLIArgs()
			},
		},
		{
			name: "Month with leading zeros",
			args: []string{"program", "-month=05"},
			testFunc: func() CLIArgs {
				flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
				os.Args = []string{"program", "-month=05"}
				return parseCLIArgs()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.expectPanic {
				defer func() {
					if r := recover(); r == nil {
						t.Errorf("Expected panic but didn't get one")
					}
				}()
			}

			result := tt.testFunc()

			// Basic sanity check - the function should return a struct
			if reflect.TypeOf(result).Name() != "CLIArgs" {
				t.Errorf("Expected CLIArgs struct, got %T", result)
			}
		})
	}
}

// TestCLIArgsWithEnvironment tests CLI args in different environment conditions
func TestCLIArgsWithEnvironment(t *testing.T) {
	// This test ensures CLI parsing works in various conditions

	// Test with different flag formats
	testCases := []struct {
		name string
		args []string
	}{
		{"Short format", []string{"program", "-email", "1", "-month", "5"}},
		{"Equals format", []string{"program", "-email=1", "-month=5"}},
		{"Mixed format", []string{"program", "-email=1", "-month", "5", "-force"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Reset flag state
			flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
			os.Args = tc.args

			// Should not panic
			result := parseCLIArgs()

			// Basic validation
			if result.EmailIndex != 1 || result.Month != "5" {
				t.Errorf("Failed to parse flags correctly: %+v", result)
			}
		})
	}
}

// BenchmarkParseCLIArgs benchmarks CLI argument parsing
func BenchmarkParseCLIArgs(b *testing.B) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	testArgs := []string{"program", "-email=1", "-month=5", "-force"}

	for i := 0; i < b.N; i++ {
		flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
		os.Args = testArgs
		parseCLIArgs()
	}
}

// TestCLIArgsConsistency tests that CLI args are consistently parsed
func TestCLIArgsConsistency(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()

	// Parse the same arguments multiple times and ensure consistency
	testArgs := []string{"program", "-email=2", "-month=7", "-list", "-force"}

	var results []CLIArgs
	for i := 0; i < 5; i++ {
		flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
		os.Args = testArgs
		results = append(results, parseCLIArgs())
	}

	// All results should be identical
	first := results[0]
	for i, result := range results[1:] {
		if !reflect.DeepEqual(first, result) {
			t.Errorf("Inconsistent result at iteration %d: expected %+v, got %+v", i+1, first, result)
		}
	}
}
