package message

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/smtp"
	"regexp"
	"strings"
	"time"
)

// MessageResult represents the result of sending a message
type MessageResult struct {
	Success      bool
	ProviderUsed string
	Error        string
	Timestamp    time.Time
}

// MessageSender handles sending messages via multiple providers
type MessageSender struct {
	config *Config
	client *http.Client
}

// NewSender creates a new MessageSender with config loaded from environment
func NewSender() *MessageSender {
	return NewSenderWithConfig(LoadConfig())
}

// NewSenderWithConfig creates a MessageSender with a custom config
func NewSenderWithConfig(config *Config) *MessageSender {
	return &MessageSender{
		config: config,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// SendToPhone sends a message to a phone number (tries iMessage then SMS)
func (s *MessageSender) SendToPhone(phoneNumber, message string) error {
	// Try iMessage first
	if s.config.IsLoopMessageConfigured() {
		if err := s.sendIMessage(phoneNumber, message); err == nil {
			return nil
		}
	}

	// Fallback to SMS
	if s.config.IsTwilioConfigured() && !s.config.DisableSMS {
		return s.sendSMS(phoneNumber, message)
	}

	return fmt.Errorf("no phone messaging providers available")
}

// SendToEmail sends an email message
func (s *MessageSender) SendToEmail(email, message, subject string) error {
	if !s.config.IsSMTPConfigured() {
		return fmt.Errorf("SMTP not configured")
	}

	return s.sendEmail(email, message, subject)
}

// SendWithFallback tries phone (iMessage→SMS) first, then falls back to email
func (s *MessageSender) SendWithFallback(phoneNumber, email, message string) error {
	// Try phone first
	if phoneNumber != "" {
		if err := s.SendToPhone(phoneNumber, message); err == nil {
			return nil
		}
	}

	// Fallback to email
	if email != "" {
		return s.SendToEmail(email, message, "Message")
	}

	return fmt.Errorf("no valid recipients provided")
}

// GetAvailableProviders returns a list of configured provider names
func (s *MessageSender) GetAvailableProviders() []string {
	var providers []string

	if s.config.IsLoopMessageConfigured() {
		providers = append(providers, "imessage")
	}
	if s.config.IsTwilioConfigured() && !s.config.DisableSMS {
		providers = append(providers, "sms")
	}
	if s.config.IsSMTPConfigured() {
		providers = append(providers, "email")
	}

	return providers
}

// sendIMessage sends an iMessage via LoopMessage API
func (s *MessageSender) sendIMessage(phoneNumber, message string) error {
	normalized := normalizePhoneNumber(phoneNumber)
	if !isValidPhone(normalized) {
		return fmt.Errorf("invalid phone number: %s", phoneNumber)
	}

	payload := map[string]string{
		"recipient": normalized,
		"text":      message,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal iMessage payload: %w", err)
	}

	req, err := http.NewRequest("POST", s.config.LoopMessageAPIURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create iMessage request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+s.config.LoopMessageAPIKey)
	req.Header.Set("Loop-Secret-Key", s.config.LoopMessageSecretKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("iMessage request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("iMessage API error %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// sendSMS sends an SMS via Twilio API
func (s *MessageSender) sendSMS(phoneNumber, message string) error {
	normalized := normalizePhoneNumber(phoneNumber)
	if !isValidPhone(normalized) {
		return fmt.Errorf("invalid phone number: %s", phoneNumber)
	}

	// Twilio API endpoint
	url := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/Messages.json",
		s.config.TwilioAccountSID)

	// Prepare form data
	data := fmt.Sprintf("To=%s&From=%s&Body=%s",
		normalized,
		s.config.TwilioPhoneNumber,
		message)

	req, err := http.NewRequest("POST", url, strings.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to create SMS request: %w", err)
	}

	// Basic auth
	auth := base64.StdEncoding.EncodeToString(
		[]byte(s.config.TwilioAccountSID + ":" + s.config.TwilioAuthToken))
	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("SMS request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Twilio API error %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// sendEmail sends an email via SMTP
func (s *MessageSender) sendEmail(email, message, subject string) error {
	if !isValidEmail(email) {
		return fmt.Errorf("invalid email address: %s", email)
	}

	// Build email message
	msg := buildEmailMessage(s.config.SMTPFrom, email, subject, message)

	// SMTP auth
	auth := smtp.PlainAuth("", s.config.SMTPUser, s.config.SMTPPassword, s.config.SMTPHost)

	// Send email
	addr := fmt.Sprintf("%s:%d", s.config.SMTPHost, s.config.SMTPPort)
	err := smtp.SendMail(addr, auth, s.config.SMTPFrom, []string{email}, []byte(msg))
	if err != nil {
		return fmt.Errorf("SMTP send failed: %w", err)
	}

	return nil
}

// Helper functions

func normalizePhoneNumber(phone string) string {
	// Remove spaces, hyphens, parentheses
	phone = regexp.MustCompile(`[\s\-\(\)]`).ReplaceAllString(phone, "")

	// Add + if not present
	if !strings.HasPrefix(phone, "+") && !strings.HasPrefix(phone, "00") {
		phone = "+" + phone
	} else if strings.HasPrefix(phone, "00") {
		phone = "+" + phone[2:]
	}

	return phone
}

func isValidPhone(phone string) bool {
	// E.164 format: +[1-9][0-9]{1,14}
	matched, _ := regexp.MatchString(`^\+[1-9]\d{1,14}$`, phone)
	return matched
}

func isValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}

func buildEmailMessage(from, to, subject, body string) string {
	headers := make(map[string]string)
	headers["From"] = from
	headers["To"] = to
	headers["Subject"] = subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/plain; charset=\"utf-8\""

	var msg strings.Builder
	for k, v := range headers {
		msg.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}
	msg.WriteString("\r\n")
	msg.WriteString(body)

	return msg.String()
}
