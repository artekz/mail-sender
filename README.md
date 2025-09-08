# Gmail Email Sender

A Go application to send emails from a Google account using SMTP with support for multiple recipients, attachments, and HTML content.

## Quick Start

1. **Set up Gmail App Password** (see detailed setup below)
2. **Create config.json** with your SMTP settings and email content
3. **Run the application:**
   ```bash
   # Build the executable (if not already built)
   go build -o mail-sender.exe .
   
   # Send all emails
   .\mail-sender.exe
   
   # Send specific email with month template
   .\mail-sender.exe -email=1 -month=5
   
   # Send specific email with month template (interactive confirmation)
   .\mail-sender.exe -email=1 -month=5
   
   # List available emails
   .\mail-sender.exe -list
   ```

**Why use the executable?**
- ✅ Faster startup (no compilation needed)
- ✅ No Go installation required on deployment machines
- ✅ Easier to distribute and run
- ✅ Better for production use

**Interactive Confirmation:**
By default, the application shows detailed information about each email and asks for confirmation before sending.

## Features

- Send emails via Gmail SMTP
- Support for multiple recipients (To, CC, BCC)
- HTML and plain text email content
- File attachments from specified folders
- JSON configuration for easy email management
- Batch email sending
- **Template support with placeholders (e.g., {{.Month}}, {{.Year}})**
- **Month number parameter (1-12) automatically converted to Polish month names**
- **Interactive confirmation before sending each email**
- Command line parameter substitution

## Setup

### 1. Google Account Setup

To use this application with Gmail, you need to set up an App Password:

1. Enable 2-Factor Authentication on your Google account
2. Go to [Google Account Security](https://myaccount.google.com/security)
3. Under "Signing in to Google", select "2-Step Verification"
4. At the bottom, select "App passwords"
5. Generate a new app password for "Mail"
6. Use this app password in your configuration (not your regular password)

### 2. Install Dependencies

```bash
go mod tidy
```

### 3. Build the Application (Optional - Skip if already built)

You can build the application to create an executable (you've already done this):

```bash
# Build for current platform (already completed)
go build -o mail-sender.exe .

# Or for cross-platform builds
# For Windows:
GOOS=windows GOARCH=amd64 go build -o mail-sender.exe .

# For Linux:
GOOS=linux GOARCH=amd64 go build -o mail-sender .

# For macOS:
GOOS=darwin GOARCH=amd64 go build -o mail-sender .
```

Since you already have the executable, you can run it directly:
```bash
# Windows (your current setup)
.\mail-sender.exe -email=1 -month=5

# Alternative: run with Go (for development)
go run main.go -email=1 -month=5
```

### 4. Configuration

Edit the `config.json` file with your settings:

**Example Configuration:**

```json
{
  "smtp": {
    "host": "smtp.gmail.com",
    "port": 587,
    "username": "your-email@gmail.com",
    "password": "your-app-password"
  },
  "year": "2025",
  "emails": [
    {
      "to": ["recipient@example.com"],
      "subject": "Your Subject",
      "content": "Your email content",
      "content_type": "text/plain",
      "attachments": "./path/to/attachments"
    }
  ]
}
```

#### Configuration Options

**SMTP Configuration:**
- `host`: SMTP server (use "smtp.gmail.com" for Gmail)
- `port`: SMTP port (use 587 for Gmail with TLS)
- `username`: Your Gmail address
- `password`: Your Gmail App Password (not your regular password)

**Email Configuration:**
- `to`: Array of recipient email addresses (required)
- `cc`: Array of CC recipient email addresses (optional)
- `bcc`: Array of BCC recipient email addresses (optional)
- `subject`: Email subject line (required)
- `content`: Email body content (required)
- `content_type`: "text/plain" or "text/html" (optional, defaults to "text/plain")
- `attachments`: Path to folder containing attachment files (optional)

**Global Configuration:**
- `year`: Year value for {{.Year}} template placeholder (required if using year templates)

### 5. Prepare Attachments (Optional)

Create folders for attachments with month/year subfolders:

```bash
mkdir attachments
mkdir "attachments\Maj 2025"
mkdir "attachments\Czerwiec 2025"
mkdir newsletters  
mkdir "newsletters\Maj 2025"
mkdir "newsletters\Czerwiec 2025"
# Add your files to these month/year subfolders
```

**Important:** The application automatically looks for a subfolder named "{Month} {Year}" (e.g., "Maj 2025", "Lipiec 2025") within the attachment directory specified in the email configuration. Files from this specific subfolder will be attached to emails.

### 6. Run the Application

### Command Line Options

| Flag | Description | Example |
|------|-------------|---------|
| `-email=<number>` | Send specific email by index (1-based) | `-email=1` |
| `-month=<number>` | Month number (1-12) for {{.Month}} placeholder | `-month=5` |
| `-force` | Send even if attachment folders are empty | `-force` |
| `-list` | List all emails without sending | `-list` |
| `-help` | Show help information | `-help` |

**Basic Usage:**
```bash
# Send all emails with interactive confirmation
.\mail-sender.exe

# List available emails (without sending)
.\mail-sender.exe -list
# or
go run main.go -list

# Send a specific email by index (1-based) with confirmation
.\mail-sender.exe -email=1
# or  
go run main.go -email=1
```

**Template Examples with Month Numbers:**
```bash
# Send email with May (month 5) - with confirmation prompt
.\mail-sender.exe -email=1 -month=5

# Send email with September (month 9) - with confirmation prompt
.\mail-sender.exe -email=2 -month=9

# Send all emails with December (month 12) - with confirmation for each
.\mail-sender.exe -month=12
# or (alternative with go run)
go run main.go -month=12

# Force sending email even if attachment folder is empty, with confirmation
.\mail-sender.exe -email=1 -month=9 -force
```

**Using the batch file on Windows (if available):**
```cmd
# Interactive menu (if run.bat exists)
run.bat

# List emails (if run.bat exists)
run.bat list

# Send specific email with template (month number) (if run.bat exists)
run.bat email 1 5

# Send all emails with template (month number) (if run.bat exists)
run.bat all 10
```

## Interactive Confirmation

The application includes an interactive confirmation feature for safer email sending. Before sending each email, it displays detailed information and asks for your confirmation.

### Email Preview Information

For each email, the application shows:
- 📧 **Recipients**: To, CC, BCC addresses
- 📋 **Subject**: Processed subject with template variables
- 📄 **Content Type**: Plain text or HTML
- 📝 **Content Preview**: First 200 characters of email content
- 📎 **Attachment Info**: List of files that will be attached

### Confirmation Options

**Interactive Mode (Default):**
```bash
# Shows preview and asks: "Do you want to send this email? (y/N)"
.\mail-sender.exe -email=1 -month=5

# For multiple emails, asks for each one individually
.\mail-sender.exe -month=5
```

### Example Interactive Session

```
[Email #1] Preparing...
  📧 Recipients:
     To: user@example.com
  📋 Subject: Maj 2025 - Monthly Report
  📄 Content Type: text/plain
  📝 Content Preview:
     Hello! This is your monthly report for Maj 2025...
  📎 Attachments from: ./attachments
     ✅ Found 2 attachment(s) in Maj 2025

Do you want to send this email? (y/N): y

[Email #1] Sending...
  ✅ Sent successfully!
```

### Response Options

- **y** or **yes**: Send the email
- **n** or **no** or **Enter**: Skip this email
- **Ctrl+C**: Cancel the entire operation

## Template Support

The application supports Go template syntax in email subjects and content. You can use placeholders that will be replaced with values provided via command line parameters.

**Available Template Variables:**
- `{{.Month}}` - Replaced with Polish month name (automatically converted from month number 1-12)
- `{{.Year}}` - Replaced with year value from configuration file

**Month Number to Polish Name Mapping:**
- 1 = Styczeń, 2 = Luty, 3 = Marzec, 4 = Kwiecień
- 5 = Maj, 6 = Czerwiec, 7 = Lipiec, 8 = Sierpień  
- 9 = Wrzesień, 10 = Październik, 11 = Listopad, 12 = Grudzień

**Template Examples:**
```json
{
  "subject": "{{.Month}} {{.Year}} Newsletter",
  "content": "Witaj w naszym newsletterze za {{.Month}} {{.Year}}!\n\nPozdrawienia z {{.Month}} {{.Year}}!"
}
```

**Important Notes:**
- If your emails contain template placeholders (like `{{.Month}}`), you **must** provide the corresponding parameter
- Month parameter must be a number between 1-12 (automatically converted to Polish month names)
- Templates use Go template syntax - variables must start with a dot (e.g., `{{.Month}}`)
- Template processing happens before sending emails
- **Attachment folders must contain month/year subfolders** (e.g., "Maj 2025", "Lipiec 2025")
- Only files from the matching month/year subfolder will be attached
- **Empty attachment folders will cause an error** - use `-force` flag to bypass this validation

## Attachment Validation

The application validates that attachment folders contain files before sending emails:

- **Default behavior**: If a month/year subfolder is empty, the email sending will fail with an error
- **Force sending**: Use the `-force` flag to send emails even when attachment folders are empty
- **Error message**: "attachment folder is empty: {FolderName}. Use -force flag to send emails with empty attachment folders"

**Examples:**
```bash
# This will show email preview and ask for confirmation
.\mail-sender.exe -email=1 -month=9

# This will fail if "Wrzesień 2025" folder is empty (with confirmation)
.\mail-sender.exe -email=1 -month=9

# This will succeed even if "Wrzesień 2025" folder is empty (with force flag)
.\mail-sender.exe -email=1 -month=9 -force
```

## Example Usage

1. **Simple Text Email:**
```json
{
  "to": ["user@example.com"],
  "subject": "Hello World",
  "content": "This is a simple text email."
}
```

2. **HTML Email with CC:**
```json
{
  "to": ["user@example.com"],
  "cc": ["manager@example.com"],
  "subject": "HTML Newsletter",
  "content": "<h1>Welcome!</h1><p>This is <strong>HTML content</strong>.</p>",
  "content_type": "text/html"
}
```

3. **Email with Month/Year Specific Attachments:**
```json
{
  "to": ["user@example.com"],
  "subject": "{{.Month}} {{.Year}} Report",
  "content": "Dear User,\n\nHere is your {{.Month}} {{.Year}} report.\n\nBest regards",
  "attachments": "./reports"
}
```

Directory structure:
```
reports/
  ├── Maj 2025/
  │   ├── report-maj-2025.pdf
  │   └── summary-maj-2025.xlsx
  └── Czerwiec 2025/
      ├── report-czerwiec-2025.pdf
      └── summary-czerwiec-2025.xlsx
```

Then run: `.\mail-sender.exe -email=1 -month=5`
This will attach only files from the "Maj 2025" subfolder.

## Security Notes

- Never commit your `config.json` file with real credentials to version control
- Use App Passwords instead of your regular Google password
- Consider using environment variables for sensitive data in production

## Troubleshooting

### Common Issues:

1. **Authentication Error (535 Username and Password not accepted)**
   - Make sure you're using an App Password, not your regular Google password
   - Verify 2-Factor Authentication is enabled on your Google account
   - Check that the app password is correctly copied (no extra spaces)

2. **Connection Error**
   - Check that your firewall allows outbound connections on port 587
   - Verify you're using the correct SMTP settings: `smtp.gmail.com:587`
   - Try testing with a different network if corporate firewall blocks SMTP

3. **File Not Found Errors**
   - Ensure attachment folders exist: `./attachments/Month YYYY/`
   - Check that the month/year subfolder name matches exactly (e.g., "Maj 2025")
   - Verify file permissions allow reading attachment files

4. **Template Errors**
   - Make sure month parameter is provided when emails contain `{{.Month}}` placeholders
   - Month must be a number between 1-12, not month name
   - Year must be configured in `config.json` file

5. **Empty Attachment Folder**
   - Use `-force` flag to send emails even when attachment folders are empty
   - Check that files exist in the correct month/year subfolder
   - Verify that subfolder contains files, not just other subfolders

6. **Invalid Recipients**
   - Verify all email addresses are valid and properly formatted
   - Check for typos in recipient email addresses
   - Ensure at least one recipient is specified in the `to` field

7. **Configuration Errors**
   - Validate JSON syntax in `config.json`
   - Ensure all required fields are present (SMTP settings, year, emails)
   - Check that file paths use correct separators for your OS

### Testing Configuration:

```bash
# Test configuration without sending emails
.\mail-sender.exe -list

# Test with verbose output
.\mail-sender.exe -help

# Test interactive confirmation (will stop before sending)
.\mail-sender.exe -email=1 -month=5
# Then answer 'n' to skip sending

# Run tests to verify application works (requires Go)
go test -v
```

## Dependencies

- `gopkg.in/gomail.v2`: For SMTP email sending
- Standard Go libraries for JSON parsing and file operations

## Testing

The application includes comprehensive test coverage:

```bash
# Run all tests
go test -v

# Run tests with coverage
go test -cover

# Run benchmark tests
go test -bench=.

# Run only short tests (excluding integration tests)
go test -v -short
```

**Test Files:**
- `main_test.go` - Core functionality tests
- `attachment_test.go` - Attachment handling tests  
- `integration_test.go` - End-to-end workflow tests
- `cli_test.go` - Command line argument tests
- `test_helpers.go` - Test utilities and helpers

## Project Structure

```
mail-sender/
├── main.go              # Main application code
├── config.json          # Configuration file (create from example)
├── go.mod               # Go module file
├── go.sum               # Go dependencies
├── README.md            # This documentation
├── main_test.go         # Core functionality tests
├── attachment_test.go   # Attachment handling tests
├── integration_test.go  # End-to-end tests
├── cli_test.go          # CLI argument tests
├── test_helpers.go      # Test utilities
├── attachments/         # Default attachment folder
│   ├── Maj 2025/        # Month/year subfolders
│   └── Czerwiec 2025/
└── mail-sender.exe      # Built executable (after go build)
```

## Building and Deployment

**For Daily Use (Recommended - Executable Already Built):**
```bash
# Interactive mode (shows preview and asks for confirmation)
.\mail-sender.exe -email=1 -month=5
```

**For Development/Testing:**
```bash
# Run directly with Go (for code changes)
go run main.go -email=1 -month=5
```

**For Production (If rebuilding needed):**
```bash
# Build optimized executable
go build -ldflags="-s -w" -o mail-sender.exe .

# Run the executable
.\mail-sender.exe -email=1 -month=5
```

**Cross-Platform Builds:**
```bash
# Build for different platforms
GOOS=windows GOARCH=amd64 go build -o mail-sender-windows.exe .
GOOS=linux GOARCH=amd64 go build -o mail-sender-linux .
GOOS=darwin GOARCH=amd64 go build -o mail-sender-macos .
```
