package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Telmate/terraform-provider-proxmox/v2/pkg/proxmox"
)

func main() {
	// Read configuration from environment variables
	apiURL := os.Getenv("PROXMOX_API_URL")
	tokenID := os.Getenv("PROXMOX_TOKEN_ID")
	tokenSecret := os.Getenv("PROXMOX_TOKEN_SECRET")

	if apiURL == "" || tokenID == "" || tokenSecret == "" {
		log.Fatal("Please set PROXMOX_API_URL, PROXMOX_TOKEN_ID, and PROXMOX_TOKEN_SECRET environment variables")
	}

	// Create client configuration
	config := proxmox.ClientConfig{
		APIUrl:                apiURL,
		TokenID:               tokenID,
		TokenSecret:           tokenSecret,
		InsecureSkipTLSVerify: true, // Set to false in production with valid certificates
		Timeout:               30 * time.Second,
	}

	// Create new Proxmox client
	client, err := proxmox.NewClient(config)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()

	// Test connectivity
	fmt.Println("Testing connectivity to Proxmox API...")
	if err := client.Ping(ctx); err != nil {
		log.Fatalf("Failed to ping Proxmox API: %v", err)
	}
	fmt.Println("✓ Successfully connected to Proxmox API")

	// Get version information
	version, err := client.GetVersion(ctx)
	if err != nil {
		log.Fatalf("Failed to get version: %v", err)
	}
	fmt.Printf("✓ Proxmox VE version: %s\n", version)

	fmt.Println("\nClient initialization successful!")
}
