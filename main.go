package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"gopkg.in/gomail.v2"
)

// Constants
const (
	minMonth = 1
	maxMonth = 12

	// Default configuration
	defaultConfigFile  = "config.json"
	defaultContentType = "text/plain"

	// Template delimiters
	templateOpenDelim = "{{"

	// UI symbols
	iconEmail      = "📧"
	iconSubject    = "📋"
	iconContent    = "📄"
	iconPreview    = "📝"
	iconAttachment = "📎"
	iconSuccess    = "✅"
	iconError      = "❌"
	iconWarning    = "⚠️"
	iconSkipped    = "⏭️"
)

// Polish month names
var polishMonths = []string{
	"styczeń",     // 1
	"luty",        // 2
	"marzec",      // 3
	"kwiecień",    // 4
	"maj",         // 5
	"czerwiec",    // 6
	"lipiec",      // 7
	"sierpień",    // 8
	"wrzesień",    // 9
	"październik", // 10
	"listopad",    // 11
	"grudzień",    // 12
}

// EmailConfig represents the configuration for a single email
type EmailConfig struct {
	To          []string `json:"to"`
	CC          []string `json:"cc,omitempty"`
	BCC         []string `json:"bcc,omitempty"`
	Subject     string   `json:"subject"`
	Content     string   `json:"content"`
	ContentType string   `json:"content_type,omitempty"` // "text/plain" or "text/html"
	Attachments string   `json:"attachments,omitempty"`  // path to folder with attachments
}

// SMTPConfig represents SMTP server configuration
type SMTPConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
}

// Config represents the main configuration structure
type Config struct {
	SMTP   SMTPConfig    `json:"smtp"`
	Year   string        `json:"year"`
	Emails []EmailConfig `json:"emails"`
}

// TemplateVars represents variables for template replacement
type TemplateVars struct {
	Month string
	Year  string
	// Add more template variables here as needed
}

// CLIArgs represents command line arguments
type CLIArgs struct {
	EmailIndex int
	ListEmails bool
	ShowHelp   bool
	Month      string
	ForceEmpty bool
}

func main() {
	fmt.Println("=== Gmail Email Sender ===")
	fmt.Println()

	// Parse command line arguments
	args := parseCLIArgs()

	// Handle help command
	if args.ShowHelp {
		showUsageHelp()
		return
	}

	// Load and validate configuration
	config, err := loadAndValidateConfig(defaultConfigFile)
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	// Validate month and get Polish month name
	polishMonth, err := validateAndGetPolishMonth(args.Month)
	if err != nil {
		log.Fatalf("Month validation failed: %v", err)
	}

	printConfigInfo(config)

	// Handle list command
	if args.ListEmails {
		listAvailableEmails(config.Emails)
		return
	}

	// Create template variables with capitalized month
	templateVars := TemplateVars{
		Month: capitalizeFirst(polishMonth),
		Year:  config.Year,
	}

	// Run email sending process
	err = runEmailSending(config, args, templateVars)
	if err != nil {
		log.Fatalf("Email sending failed: %v", err)
	}
}

// parseCLIArgs parses command line arguments and returns CLIArgs struct
func parseCLIArgs() CLIArgs {
	var args CLIArgs
	flag.IntVar(&args.EmailIndex, "email", -1, "Index of the email to send (1-based, 0 for all emails)")
	flag.BoolVar(&args.ListEmails, "list", false, "List all available emails without sending")
	flag.BoolVar(&args.ShowHelp, "help", false, "Show help information")
	flag.StringVar(&args.Month, "month", "", "Month number (1-12) to replace {{.Month}} placeholder with Polish month name")
	flag.BoolVar(&args.ForceEmpty, "force", false, "Force sending emails even when attachment folders are empty")
	flag.Parse()
	return args
}

// loadAndValidateConfig loads and validates configuration from file
func loadAndValidateConfig(filename string) (*Config, error) {
	config, err := loadConfig(filename)
	if err != nil {
		return nil, fmt.Errorf("error loading configuration: %w", err)
	}

	if err := validateConfig(config); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return config, nil
}

// printConfigInfo prints configuration information
func printConfigInfo(config *Config) {
	fmt.Printf("Configuration loaded successfully!\n")
	fmt.Printf("SMTP Server: %s:%d\n", config.SMTP.Host, config.SMTP.Port)
	fmt.Printf("From: %s\n", config.SMTP.Username)
	fmt.Printf("Total emails configured: %d\n", len(config.Emails))
	fmt.Println()
}

// runEmailSending handles the email sending process
func runEmailSending(config *Config, args CLIArgs, templateVars TemplateVars) error {
	// Determine which emails to send
	emailsToSend, emailIndices := selectEmailsToSend(config.Emails, args.EmailIndex)

	// Validate template variables if templates are used
	if err := validateTemplateUsage(emailsToSend, emailIndices, args.Month); err != nil {
		return err
	}

	// Send selected emails
	return sendSelectedEmails(config.SMTP, emailsToSend, emailIndices, templateVars, args.ForceEmpty)
}

// selectEmailsToSend determines which emails to send based on email index
func selectEmailsToSend(emails []EmailConfig, emailIndex int) ([]EmailConfig, []int) {
	if emailIndex == -1 || emailIndex == 0 {
		// Send all emails
		emailIndices := make([]int, len(emails))
		for i := range emails {
			emailIndices[i] = i + 1
		}
		fmt.Println("Sending ALL emails...")
		return emails, emailIndices
	}

	// Send specific email
	if emailIndex < 1 || emailIndex > len(emails) {
		log.Fatalf("Invalid email index: %d. Must be between 1 and %d", emailIndex, len(emails))
	}

	emailsToSend := []EmailConfig{emails[emailIndex-1]}
	emailIndices := []int{emailIndex}
	fmt.Printf("Sending email #%d only...\n", emailIndex)
	fmt.Println()

	return emailsToSend, emailIndices
}

// validateTemplateUsage validates that template parameters are provided when needed
func validateTemplateUsage(emailsToSend []EmailConfig, emailIndices []int, month string) error {
	if month == "" {
		// Check if any email contains template placeholders
		for i, email := range emailsToSend {
			if strings.Contains(email.Subject, templateOpenDelim) || strings.Contains(email.Content, templateOpenDelim) {
				return fmt.Errorf("email #%d contains template placeholders but -month parameter is not provided", emailIndices[i])
			}
		}
	}
	return nil
}

// sendSelectedEmails sends the selected emails and returns summary
func sendSelectedEmails(smtpConfig SMTPConfig, emailsToSend []EmailConfig, emailIndices []int, templateVars TemplateVars, forceEmpty bool) error {
	successCount := 0

	for i, emailConfig := range emailsToSend {
		emailNum := emailIndices[i]
		fmt.Printf("\n[Email #%d] Preparing...\n", emailNum)

		// Process templates in email
		processedEmail, err := processEmailTemplates(emailConfig, templateVars)
		if err != nil {
			log.Printf("  %s Template processing error: %v\n", iconError, err)
			continue
		}

		// Show detailed email information
		fmt.Printf("  %s Recipients:\n", iconEmail)
		fmt.Printf("     To: %s\n", strings.Join(processedEmail.To, ", "))
		if len(processedEmail.CC) > 0 {
			fmt.Printf("     CC: %s\n", strings.Join(processedEmail.CC, ", "))
		}
		if len(processedEmail.BCC) > 0 {
			fmt.Printf("     BCC: %s\n", strings.Join(processedEmail.BCC, ", "))
		}

		fmt.Printf("  %s Subject: %s\n", iconSubject, processedEmail.Subject)
		fmt.Printf("  %s Content Type: %s\n", iconContent, processedEmail.ContentType)

		// Show content preview
		fmt.Printf("  %s Content Preview:\n     %s\n", iconPreview, getContentPreview(processedEmail.Content))

		// Show attachment information
		if processedEmail.Attachments != "" {
			fmt.Printf("  %s Attachments from: %s\n", iconAttachment, processedEmail.Attachments)
			err := checkAttachments(processedEmail.Attachments, templateVars, forceEmpty)
			if err != nil {
				fmt.Printf("     %s  Attachment warning: %v\n", iconWarning, err)
				if !forceEmpty {
					fmt.Printf("     Use -force flag to send anyway\n")
					continue
				}
			}
		}

		// Ask for confirmation
		fmt.Printf("\n")
		if !askForConfirmation("Do you want to send this email?") {
			fmt.Printf("  %s  Skipped email #%d\n", iconSkipped, emailNum)
			continue
		}

		// Send the email
		fmt.Printf("\n[Email #%d] Sending...\n", emailNum)
		err = sendEmail(smtpConfig, processedEmail, templateVars, forceEmpty)
		if err != nil {
			log.Printf("  %s Error: %v\n", iconError, err)
		} else {
			fmt.Printf("  %s Sent successfully!\n", iconSuccess)
			successCount++
		}
	}

	// Print summary
	fmt.Printf("\n=== Email Sending Summary ===\n")
	fmt.Printf("Total emails processed: %d\n", len(emailsToSend))
	fmt.Printf("Successful: %d\n", successCount)
	fmt.Printf("Failed: %d\n", len(emailsToSend)-successCount)

	return nil
}

// showUsageHelp displays help information
func showUsageHelp() {
	fmt.Println("=== Gmail Email Sender - Help ===")
	fmt.Println()
	fmt.Println("A Go application to send emails from Gmail with support for attachments and multiple recipients.")
	fmt.Println()
	fmt.Println("USAGE:")
	fmt.Println("  .\\mail-sender.exe [options]")
	fmt.Println()
	fmt.Println("OPTIONS:")
	fmt.Println("  -email=<number>   Send a specific email by index (1-based)")
	fmt.Println("  -month=<number>   Month number (1-12) to replace {{.Month}} placeholder")
	fmt.Println("                    1=Styczeń, 2=Luty, 3=Marzec, 4=Kwiecień, 5=Maj, 6=Czerwiec,")
	fmt.Println("                    7=Lipiec, 8=Sierpień, 9=Wrzesień, 10=Październik, 11=Listopad, 12=Grudzień")
	fmt.Println("  -force            Force sending emails even when attachment folders are empty")
	fmt.Println("  -list             List all available emails without sending")
	fmt.Println("  -help             Show this help information")
	fmt.Println()
	fmt.Println("EXAMPLES:")
	fmt.Println("  .\\mail-sender.exe                        # Send all emails (with confirmation)")
	fmt.Println("  .\\mail-sender.exe -list                  # List available emails")
	fmt.Println("  .\\mail-sender.exe -email=1 -month=9     # Send email #1 with month=Wrzesień")
	fmt.Println("  .\\mail-sender.exe -month=10             # Send all emails with month=Październik")
	fmt.Println("  .\\mail-sender.exe -email=1 -month=5 -force  # Send email #1 even if attachments are empty")
	fmt.Println("  .\\mail-sender.exe -help                  # Show this help")
	fmt.Println()
	fmt.Println("CONFIGURATION:")
	fmt.Println("  Edit config.json to configure SMTP settings, year, and email content.")
	fmt.Println("  Use config.template.json as a starting point.")
	fmt.Println("  Year is set in configuration file and available as {{.Year}} in templates.")
	fmt.Println()
	fmt.Println("REQUIREMENTS:")
	fmt.Println("  - Gmail account with 2-Factor Authentication enabled")
	fmt.Println("  - Gmail App Password (not your regular password)")
	fmt.Println("  - Valid config.json file")
}

// listAvailableEmails displays all configured emails with their details
func listAvailableEmails(emails []EmailConfig) {
	fmt.Println("=== Available Emails ===")
	for i, email := range emails {
		fmt.Printf("\nEmail #%d:\n", i+1)
		fmt.Printf("  To: %s\n", strings.Join(email.To, ", "))
		if len(email.CC) > 0 {
			fmt.Printf("  CC: %s\n", strings.Join(email.CC, ", "))
		}
		if len(email.BCC) > 0 {
			fmt.Printf("  BCC: %s\n", strings.Join(email.BCC, ", "))
		}
		fmt.Printf("  Subject: %s\n", email.Subject)
		fmt.Printf("  Content Type: %s\n", email.ContentType)
		if email.Attachments != "" {
			fmt.Printf("  Attachments: %s\n", email.Attachments)
		}

		// Show content preview (first 100 characters)
		content := email.Content
		if len(content) > 100 {
			content = content[:100] + "..."
		}
		fmt.Printf("  Content Preview: %s\n", content)
	}
	fmt.Printf("\nTotal: %d email(s) configured\n", len(emails))
	fmt.Println("\nUsage:")
	fmt.Println("  Send all emails: .\\mail-sender.exe -month=<1-12>")
	fmt.Println("  Send specific email: .\\mail-sender.exe -email=<number> -month=<1-12>")
	fmt.Println("  Examples:")
	fmt.Println("    .\\mail-sender.exe -email=1 -month=9")
	fmt.Println("    .\\mail-sender.exe -month=12")
	fmt.Println("    .\\mail-sender.exe -email=2 -month=5 -force")
}

// loadConfig loads the configuration from a JSON file
func loadConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("error reading config file: %w", err)
	}

	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("error parsing config JSON: %w", err)
	}

	// Set default content type if not specified
	for i := range config.Emails {
		if config.Emails[i].ContentType == "" {
			config.Emails[i].ContentType = defaultContentType
		}
	}

	return &config, nil
}

// validateConfig validates the configuration structure
func validateConfig(config *Config) error {
	// Validate SMTP configuration
	if config.SMTP.Host == "" {
		return fmt.Errorf("SMTP host is required")
	}
	if config.SMTP.Port <= 0 {
		return fmt.Errorf("SMTP port must be a positive number")
	}
	if config.SMTP.Username == "" {
		return fmt.Errorf("SMTP username is required")
	}
	if config.SMTP.Password == "" {
		return fmt.Errorf("SMTP password is required")
	}

	// Validate emails
	if len(config.Emails) == 0 {
		return fmt.Errorf("at least one email configuration is required")
	}

	for i, email := range config.Emails {
		if len(email.To) == 0 {
			return fmt.Errorf("email %d: at least one recipient is required", i+1)
		}
		if email.Subject == "" {
			return fmt.Errorf("email %d: subject is required", i+1)
		}
		if email.Content == "" {
			return fmt.Errorf("email %d: content is required", i+1)
		}

		// Validate attachment folder if specified
		if email.Attachments != "" {
			if _, err := os.Stat(email.Attachments); os.IsNotExist(err) {
				return fmt.Errorf("email %d: attachment folder does not exist: %s", i+1, email.Attachments)
			}
		}
	}

	return nil
}

// validateAndGetPolishMonth validates month number and returns Polish month name
// validateAndGetPolishMonth validates month parameter and returns Polish month name
func validateAndGetPolishMonth(monthStr string) (string, error) {
	if monthStr == "" {
		return "", nil // Empty month is allowed when no templates are used
	}

	monthNum, err := parseMonthNumber(monthStr)
	if err != nil {
		return "", err
	}

	if !isValidMonth(monthNum) {
		return "", fmt.Errorf("invalid month number: %d. Must be between %d and %d", monthNum, minMonth, maxMonth)
	}

	return polishMonths[monthNum-1], nil
}

// parseMonthNumber parses month string to integer
func parseMonthNumber(monthStr string) (int, error) {
	var monthNum int
	_, err := fmt.Sscanf(monthStr, "%d", &monthNum)
	if err != nil {
		return 0, fmt.Errorf("invalid month format: '%s'. Must be a number between %d and %d", monthStr, minMonth, maxMonth)
	}
	return monthNum, nil
}

// isValidMonth checks if month number is within valid range
func isValidMonth(monthNum int) bool {
	return monthNum >= minMonth && monthNum <= maxMonth
}

// getContentPreview returns a truncated preview of email content
func getContentPreview(content string) string {
	const maxPreviewLength = 200
	if len(content) > maxPreviewLength {
		return content[:maxPreviewLength] + "..."
	}
	return content
}

// processTemplate processes a template string with the given variables
func processTemplate(templateStr string, vars TemplateVars) (string, error) {
	tmpl, err := template.New("email").Parse(templateStr)
	if err != nil {
		return "", fmt.Errorf("error parsing template: %w", err)
	}

	var buf bytes.Buffer
	err = tmpl.Execute(&buf, vars)
	if err != nil {
		return "", fmt.Errorf("error executing template: %w", err)
	}

	return buf.String(), nil
}

// processEmailTemplates processes all template placeholders in an email configuration
func processEmailTemplates(emailConfig EmailConfig, vars TemplateVars) (EmailConfig, error) {
	processedConfig := emailConfig

	// Process subject
	processedSubject, err := processTemplate(emailConfig.Subject, vars)
	if err != nil {
		return emailConfig, fmt.Errorf("error processing subject template: %w", err)
	}
	processedConfig.Subject = processedSubject

	// Process content
	processedContent, err := processTemplate(emailConfig.Content, vars)
	if err != nil {
		return emailConfig, fmt.Errorf("error processing content template: %w", err)
	}
	processedConfig.Content = processedContent

	return processedConfig, nil
}

// sendEmail sends a single email based on the configuration
func sendEmail(smtpConfig SMTPConfig, emailConfig EmailConfig, vars TemplateVars, forceEmpty bool) error {
	m := gomail.NewMessage()

	// Set sender
	m.SetHeader("From", smtpConfig.Username)

	// Set recipients
	if len(emailConfig.To) == 0 {
		return fmt.Errorf("no recipients specified")
	}
	m.SetHeader("To", emailConfig.To...)

	// Set CC if specified
	if len(emailConfig.CC) > 0 {
		m.SetHeader("Cc", emailConfig.CC...)
	}

	// Set BCC if specified
	if len(emailConfig.BCC) > 0 {
		m.SetHeader("Bcc", emailConfig.BCC...)
	}

	// Set subject
	m.SetHeader("Subject", emailConfig.Subject)

	// Set body content
	if strings.ToLower(emailConfig.ContentType) == "text/html" {
		m.SetBody("text/html", emailConfig.Content)
	} else {
		m.SetBody("text/plain", emailConfig.Content)
	}

	// Add attachments if specified
	if emailConfig.Attachments != "" {
		fmt.Printf("  Adding attachments from: %s\n", emailConfig.Attachments)
		err := addAttachments(m, emailConfig.Attachments, vars, forceEmpty)
		if err != nil {
			return fmt.Errorf("error adding attachments: %w", err)
		}
	}

	// Create SMTP dialer
	d := gomail.NewDialer(smtpConfig.Host, smtpConfig.Port, smtpConfig.Username, smtpConfig.Password)

	// Send the email
	if err := d.DialAndSend(m); err != nil {
		return fmt.Errorf("error sending email: %w", err)
	}

	return nil
}

// capitalizeFirst capitalizes the first letter of a string
func capitalizeFirst(s string) string {
	if len(s) == 0 {
		return s
	}
	// Convert to runes to handle Polish characters properly
	runes := []rune(s)
	runes[0] = []rune(strings.ToUpper(string(runes[0])))[0]
	return string(runes)
}

// askForConfirmation prompts user for yes/no confirmation
func askForConfirmation(prompt string) bool {
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("%s (y/N): ", prompt)

	response, err := reader.ReadString('\n')
	if err != nil {
		return false
	}

	response = strings.ToLower(strings.TrimSpace(response))
	return response == "y" || response == "yes"
}

// checkAttachments checks attachment folder without actually adding attachments
func checkAttachments(attachmentFolder string, vars TemplateVars, forceEmpty bool) error {
	// Check if the base folder exists
	if _, err := os.Stat(attachmentFolder); os.IsNotExist(err) {
		return fmt.Errorf("attachment folder does not exist: %s", attachmentFolder)
	}

	// Create the subfolder name based on month and year
	subfolderName := fmt.Sprintf("%s %s", vars.Month, vars.Year)
	subfolderPath := filepath.Join(attachmentFolder, subfolderName)

	// Check if the month/year subfolder exists
	if _, err := os.Stat(subfolderPath); os.IsNotExist(err) {
		return fmt.Errorf("month/year subfolder does not exist: %s", subfolderPath)
	}

	fmt.Printf("     Looking for attachments in: %s\n", subfolderName)

	// Read all files from the month/year subfolder
	files, err := os.ReadDir(subfolderPath)
	if err != nil {
		return fmt.Errorf("error reading month/year subfolder: %w", err)
	}

	attachmentCount := 0
	// Count files and show them
	for _, file := range files {
		if !file.IsDir() {
			fmt.Printf("     - %s\n", file.Name())
			attachmentCount++
		}
	}

	// Check if folder is empty and handle according to force flag
	if attachmentCount == 0 {
		if !forceEmpty {
			return fmt.Errorf("attachment folder is empty: %s. Use -force flag to send emails with empty attachment folders", subfolderName)
		}
		fmt.Printf("     ⚠️  No files found in month/year subfolder (will be forced to continue)\n")
	} else {
		fmt.Printf("     ✅ Found %d attachment(s) in %s\n", attachmentCount, subfolderName)
	}

	return nil
}

// addAttachments adds all files from the specified folder as attachments
// It looks for a subfolder named "{Month} {Year}" (e.g., "Maj 2025") and attaches files from there
func addAttachments(m *gomail.Message, attachmentFolder string, vars TemplateVars, forceEmpty bool) error {
	// Check if the base folder exists
	if _, err := os.Stat(attachmentFolder); os.IsNotExist(err) {
		return fmt.Errorf("attachment folder does not exist: %s", attachmentFolder)
	}

	// Create the subfolder name based on month and year
	// Month is already capitalized in template variables
	subfolderName := fmt.Sprintf("%s %s", vars.Month, vars.Year)
	subfolderPath := filepath.Join(attachmentFolder, subfolderName)

	// Check if the month/year subfolder exists
	if _, err := os.Stat(subfolderPath); os.IsNotExist(err) {
		return fmt.Errorf("month/year subfolder does not exist: %s", subfolderPath)
	}

	fmt.Printf("    Looking for attachments in: %s\n", subfolderName)

	// Read all files from the month/year subfolder
	files, err := os.ReadDir(subfolderPath)
	if err != nil {
		return fmt.Errorf("error reading month/year subfolder: %w", err)
	}

	attachmentCount := 0
	// Add each file as an attachment
	for _, file := range files {
		if !file.IsDir() {
			filePath := filepath.Join(subfolderPath, file.Name())
			m.Attach(filePath)
			fmt.Printf("    - %s\n", file.Name())
			attachmentCount++
		}
	}

	// Check if folder is empty and handle according to force flag
	if attachmentCount == 0 {
		if !forceEmpty {
			return fmt.Errorf("attachment folder is empty: %s. Use -force flag to send emails with empty attachment folders", subfolderName)
		}
		fmt.Printf("    ⚠️  No files found in month/year subfolder (forced to continue)\n")
	} else {
		fmt.Printf("    Added %d attachment(s) from %s\n", attachmentCount, subfolderName)
	}

	return nil
}
