package message

import (
	"os"
	"strconv"
)

// Config holds configuration for all messaging providers
type Config struct {
	// Twilio SMS
	TwilioAccountSID string
	TwilioAuthToken  string
	TwilioPhoneNumber string

	// LoopMessage iMessage
	LoopMessageAPIKey    string
	LoopMessageSecretKey string
	LoopMessageAPIURL    string
	LoopMessageSandbox   bool

	// SMTP Email
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string

	// General settings
	DisableSMS bool
}

// LoadConfig creates a Config from environment variables
func LoadConfig() *Config {
	port := 587
	if portStr := os.Getenv("SMTP_PORT"); portStr != "" {
		if p, err := strconv.Atoi(portStr); err == nil {
			port = p
		}
	}

	loopURL := os.Getenv("LOOPMESSAGE_API_URL")
	if loopURL == "" {
		loopURL = "https://sandbox-api.loopmessage.com"
	}

	sandbox := true
	if sandboxStr := os.Getenv("LOOPMESSAGE_SANDBOX_MODE"); sandboxStr == "false" {
		sandbox = false
	}

	disableSMS := false
	if disableStr := os.Getenv("DISABLE_SMS"); disableStr == "true" {
		disableSMS = true
	}

	return &Config{
		// Twilio
		TwilioAccountSID:  os.Getenv("TWILIO_ACCOUNT_SID"),
		TwilioAuthToken:   os.Getenv("TWILIO_AUTH_TOKEN"),
		TwilioPhoneNumber: os.Getenv("TWILIO_PHONE_NUMBER"),

		// LoopMessage
		LoopMessageAPIKey:    os.Getenv("LOOPMESSAGE_API_KEY"),
		LoopMessageSecretKey: os.Getenv("LOOPMESSAGE_SECRET_KEY"),
		LoopMessageAPIURL:    loopURL,
		LoopMessageSandbox:   sandbox,

		// SMTP
		SMTPHost:     os.Getenv("SMTP_HOST"),
		SMTPPort:     port,
		SMTPUser:     os.Getenv("SMTP_USER"),
		SMTPPassword: os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:     os.Getenv("SMTP_FROM"),

		// General
		DisableSMS: disableSMS,
	}
}

// IsTwilioConfigured checks if Twilio credentials are set
func (c *Config) IsTwilioConfigured() bool {
	return c.TwilioAccountSID != "" &&
		c.TwilioAuthToken != "" &&
		c.TwilioPhoneNumber != ""
}

// IsLoopMessageConfigured checks if LoopMessage credentials are set
func (c *Config) IsLoopMessageConfigured() bool {
	return c.LoopMessageAPIKey != "" &&
		c.LoopMessageSecretKey != ""
}

// IsSMTPConfigured checks if SMTP credentials are set
func (c *Config) IsSMTPConfigured() bool {
	return c.SMTPHost != "" &&
		c.SMTPUser != "" &&
		c.SMTPPassword != "" &&
		c.SMTPFrom != ""
}
