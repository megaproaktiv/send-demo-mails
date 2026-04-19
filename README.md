# Demo Email Sender

A simple Go application to send demo emails using different templates.

## Features

- Send emails via SMTP (Gmail)
- Multiple email templates
- Configuration via YAML file
- Command-line interface
- choose mail template (parameter 1) from command line
- choose recipient (parameter2=[dev|test|prod])

## Prerequisites

- Go 1.25 or higher
- Gmail account with App Password enabled

### Setting up Gmail App Password

1. Go to your Google Account settings
2. Navigate to Security
3. Enable 2-Step Verification if not already enabled
4. Go to "App passwords" section
5. Generate a new app password for "Mail"
6. Copy the 16-character password (spaces will be removed)

## Installation

1. Clone the repository
2. Install dependencies:
```bash
go mod download
```

3. Create your configuration file:
```bash
cp config.example.yaml config.yaml
```

4. Edit `config.yaml` and add your credentials:
   - `smtp.email`: Your Gmail address
   - `smtp.password`: Your Gmail App Password
   - `recipient.email`: The recipient's email address

## Configuration

The `config.yaml` file contains:

```yaml
smtp:
  email: your-email@gmail.com
  password: your-app-password
  host: smtp.gmail.com
  port: 587

recipient:
  email: recipient@example.com
```

**Note:** The `config.yaml` file is excluded from git to protect your credentials.

## Email Templates

Email templates are stored in `email_data_nn.txt` files:

- `email_data_01.txt` - Insurance certificate request
- `email_data_02.txt` - Billing address change request

### Template Format

```
Subject: Your email subject

Email body goes here.
Multiple lines are supported.

Best regards,
Your Name
```

## Usage

Send an email using template 1:
```bash
go run main.go 1
```

Send an email using template 2:
```bash
go run main.go 2
```

## Building

To build the executable:
```bash
go build -o dmail
```

Then run:
```bash
./dmail 1
```

## Adding New Templates

1. Create a new file `email_data_03.txt` with your template
2. Update `main.go` to add a new case in the switch statement:
```go
case "3":
    templateFile = "email_data_03.txt"
```

## Security

- Never commit `config.yaml` to version control
- Use Gmail App Passwords instead of your actual password
- Keep your App Password secure and don't share it

## Troubleshooting

### Authentication Error
- Ensure 2-Step Verification is enabled in your Google Account
- Generate a new App Password
- Make sure you're using the App Password, not your regular password

### Connection Error
- Check your internet connection
- Verify SMTP host and port settings
- Ensure your firewall allows outbound connections on port 587

### Template Not Found
- Verify the email template file exists
- Check the file name matches the expected format
- Ensure you're running the command from the correct directory

## License

MIT
