package main

import (
	"fmt"
	"log"

	message "github.com/SurrealityAI/message-go"
)

func main() {
	fmt.Println("=== Message-Go Library Demo ===\n")

	// Initialize message sender (auto-loads config from environment)
	sender := message.NewSender()

	// Check which providers are available
	available := sender.GetAvailableProviders()
	fmt.Printf("Available providers: %v\n\n", available)

	if len(available) == 0 {
		log.Fatal("No messaging providers configured. Please set environment variables.")
	}

	// Example 1: Send to phone (tries iMessage first, then SMS)
	fmt.Println("1. Sending to phone with automatic fallback (iMessage → SMS)...")
	err := sender.SendToPhone("+1234567890", "Hello! This is a test message from message-go.")
	if err != nil {
		fmt.Printf("   Error: %v\n", err)
	} else {
		fmt.Println("   ✓ Message sent successfully")
	}

	// Example 2: Send to email
	fmt.Println("\n2. Sending to email...")
	err = sender.SendToEmail(
		"test@example.com",
		"This is a test email from the message-go library.",
		"Test Message",
	)
	if err != nil {
		fmt.Printf("   Error: %v\n", err)
	} else {
		fmt.Println("   ✓ Email sent successfully")
	}

	// Example 3: Send with complete fallback (phone → email)
	fmt.Println("\n3. Sending with complete fallback (phone → email)...")
	err = sender.SendWithFallback(
		"+1234567890",
		"test@example.com",
		"This message will try phone first, then email as fallback.",
	)
	if err != nil {
		fmt.Printf("   Error: %v\n", err)
	} else {
		fmt.Println("   ✓ Message delivered successfully")
	}

	fmt.Println("\n=== Demo completed! ===")
}
