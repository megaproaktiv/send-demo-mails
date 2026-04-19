package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
	gomail "gopkg.in/mail.v2"
)

func main() {
	// Load configuration
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		fmt.Printf("Error reading config file: %s\n", err)
		os.Exit(1)
	}

	// Get email configuration
	smtpEmail := viper.GetString("smtp.email")
	smtpPassword := viper.GetString("smtp.password")
	smtpHost := viper.GetString("smtp.host")
	smtpPort := viper.GetInt("smtp.port")

	if smtpEmail == "" || smtpPassword == "" {
		fmt.Println("Error: Missing required configuration (smtp.email or smtp.password)")
		os.Exit(1)
	}

	// Check command line arguments
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run main.go <1|2> <dev|stage|prod>")
		fmt.Println("  1 - Send Mail type 1")
		fmt.Println("  2 - Send Mail type 2")
		fmt.Println("  dev/stage/prod - Target environment")
		os.Exit(1)
	}

	// Validate and get stage parameter
	stage := os.Args[2]
	if stage != "dev" && stage != "stage" && stage != "prod" {
		fmt.Println("Invalid stage parameter. Use dev, stage, or prod")
		os.Exit(1)
	}

	// Get recipient email based on stage
	recipientEmail := viper.GetString(fmt.Sprintf("recipient.%s", stage))
	if recipientEmail == "" {
		fmt.Printf("Error: Missing recipient email for stage '%s' in configuration\n", stage)
		os.Exit(1)
	}

	// Determine template file based on first argument
	templateFile := ""
	switch os.Args[1] {
	case "1":
		templateFile = "email_data_01.txt"
	case "2":
		templateFile = "email_data_02.txt"
	default:
		fmt.Println("Invalid parameter. Use 1 or 2")
		os.Exit(1)
	}

	// Read email template from file
	file, err := os.Open(templateFile)
	if err != nil {
		fmt.Println("Error opening template file:", err)
		panic(err)
	}
	defer file.Close()

	// Generate unique ID with format YYYY-MM-DD-NNN
	currentDate := time.Now().Format("2006-01-02")
	counter := 1

	// Try to read existing counter from file
	counterFile := ".email_counter"
	if data, err := os.ReadFile(counterFile); err == nil {
		fmt.Sscanf(string(data), "%d", &counter)
		counter++
	}

	// Save updated counter
	os.WriteFile(counterFile, []byte(fmt.Sprintf("%d", counter)), 0644)

	scanner := bufio.NewScanner(file)
	var subject string
	var bodyLines []string
	readingBody := false

	for scanner.Scan() {
		line := scanner.Text()
		if after, ok := strings.CutPrefix(line, "Subject: "); ok {
			subject = after
		} else if subject != "" && line == "" && !readingBody {
			// Empty line after subject marks start of body
			readingBody = true
		} else if readingBody {
			bodyLines = append(bodyLines, line)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading template file:", err)
		panic(err)
	}

	body := strings.Join(bodyLines, "\n")

	// Generate unique ID and append to subject
	uniqueID := fmt.Sprintf("%s-%03d", currentDate, counter)
	subjectWithID := fmt.Sprintf("%s - %s", subject, uniqueID)

	// Create a new message
	message := gomail.NewMessage()

	// Set email headers
	message.SetHeader("From", smtpEmail)
	message.SetHeader("To", recipientEmail)
	message.SetHeader("Subject", subjectWithID)

	// Set email body
	message.SetBody("text/plain", body)

	// Set up the SMTP dialer
	dialer := gomail.NewDialer(smtpHost, smtpPort, smtpEmail, smtpPassword)

	// Send the email
	if err := dialer.DialAndSend(message); err != nil {
		fmt.Println("Error:", err)
		panic(err)
	} else {
		fmt.Printf("Email sent successfully to %s (stage: %s) with ID: %s\n", recipientEmail, stage, uniqueID)
	}
}
