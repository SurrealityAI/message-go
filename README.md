# message-go

A simple, maintainable Go library for sending messages via SMS (Twilio), iMessage (LoopMessage), and Email (SMTP) with automatic fallback support.

## Features

- **SMS**: Send SMS via Twilio API
- **iMessage**: Send iMessage via LoopMessage API
- **Email**: Send email via SMTP
- **Automatic Fallback**: Try iMessage first, then SMS, then email
- **Zero Dependencies**: Uses only Go standard library (no external SDKs)
- **Simple API**: Just 3 main methods to use

## Installation

```bash
go get github.com/SurrealityAI/message-go
```

## Configuration

Set environment variables for the providers you want to use:

```bash
# Twilio SMS (optional)
export TWILIO_ACCOUNT_SID="your_account_sid"
export TWILIO_AUTH_TOKEN="your_auth_token"
export TWILIO_PHONE_NUMBER="+1234567890"

# LoopMessage iMessage (optional)
export LOOPMESSAGE_API_KEY="your_api_key"
export LOOPMESSAGE_SECRET_KEY="your_secret_key"
export LOOPMESSAGE_API_URL="https://sandbox-api.loopmessage.com"

# SMTP Email (optional)
export SMTP_HOST="smtp.gmail.com"
export SMTP_PORT="587"
export SMTP_USER="your_email@gmail.com"
export SMTP_PASSWORD="your_app_password"
export SMTP_FROM="your_email@gmail.com"

# Optional settings
export DISABLE_SMS="false"
export LOOPMESSAGE_SANDBOX_MODE="true"
```

You only need to configure the providers you plan to use. The library will automatically detect which providers are available.

## Usage

### Basic Example

```go
package main

import (
    "log"
    message "github.com/SurrealityAI/message-go"
)

func main() {
    // Create sender (auto-loads config from environment)
    sender := message.NewSender()

    // Send to phone (tries iMessage first, then SMS)
    err := sender.SendToPhone("+1234567890", "Your verification code is 123456")
    if err != nil {
        log.Fatal(err)
    }
}
```

### Send Email

```go
sender := message.NewSender()

err := sender.SendToEmail(
    "user@example.com",
    "Click here to verify your account: https://...",
    "Account Verification",
)
if err != nil {
    log.Printf("Email failed: %v", err)
}
```

### Complete Fallback

Try phone first (iMessage → SMS), then fallback to email if phone fails:

```go
sender := message.NewSender()

err := sender.SendWithFallback(
    "+1234567890",           // phone number
    "user@example.com",      // email (fallback)
    "Your authentication code is 123456",
)
if err != nil {
    log.Printf("All delivery methods failed: %v", err)
}
```

### Check Available Providers

```go
sender := message.NewSender()

providers := sender.GetAvailableProviders()
fmt.Printf("Available: %v\n", providers)
// Output: Available: [imessage sms email]
```

### Custom Configuration

```go
config := &message.Config{
    TwilioAccountSID:  "...",
    TwilioAuthToken:   "...",
    TwilioPhoneNumber: "+1234567890",
    // ... other fields
}

sender := message.NewSenderWithConfig(config)
```

## API Reference

### MessageSender

```go
// Create new sender with config from environment
func NewSender() *MessageSender

// Create sender with custom config
func NewSenderWithConfig(config *Config) *MessageSender

// Send to phone (tries iMessage first, then SMS)
func (s *MessageSender) SendToPhone(phoneNumber, message string) error

// Send email
func (s *MessageSender) SendToEmail(email, message, subject string) error

// Send with complete fallback (phone → email)
func (s *MessageSender) SendWithFallback(phoneNumber, email, message string) error

// Get list of configured provider names
func (s *MessageSender) GetAvailableProviders() []string
```

### Config

```go
type Config struct {
    // Twilio SMS
    TwilioAccountSID  string
    TwilioAuthToken   string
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

    // General
    DisableSMS bool
}

// Load config from environment variables
func LoadConfig() *Config

// Check if provider is configured
func (c *Config) IsTwilioConfigured() bool
func (c *Config) IsLoopMessageConfigured() bool
func (c *Config) IsSMTPConfigured() bool
```

## Phone Number Format

Phone numbers should be in international format with country code:

- ✅ `+1234567890`
- ✅ `+49301234567`
- ✅ `1234567890` (will be normalized to `+1234567890`)
- ❌ `(123) 456-7890` (will be normalized)

The library automatically normalizes phone numbers to E.164 format (`+[country][number]`).

## Email Format

Email addresses are validated with basic regex:

- ✅ `user@example.com`
- ✅ `first.last+tag@example.co.uk`
- ❌ `invalid@email` (no TLD)
- ❌ `@example.com` (no local part)

## Example

See [example/main.go](example/main.go) for a complete working example.

Run it with:

```bash
cd example
go run main.go
```

## Design Philosophy

This library follows the KISS principle:

- **Simple**: Only 3 files (~500 lines total)
- **Stupid**: No complex abstractions or interfaces
- **Maintainable**: Easy to understand and modify
- **No Dependencies**: Uses only Go standard library

All provider logic is in a single file ([sender.go](sender.go)) for easy maintenance.

## License

MIT License

## Contributing

This is part of the [SurrealityAI](https://github.com/SurrealityAI) organization. Contributions are welcome!
