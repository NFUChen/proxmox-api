package proxmox

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"time"

	pxapi "github.com/Telmate/proxmox-api-go/proxmox"
)

// Client is a high-level client for interacting with Proxmox VE API
type Client struct {
	apiClient *pxapi.Client
	apiURL    string
	timeout   time.Duration
}

// ClientConfig contains configuration for creating a new Proxmox client
type ClientConfig struct {
	// APIUrl is the Proxmox API endpoint (e.g., "https://proxmox.example.com:8006/api2/json")
	APIUrl string

	// TokenID is the API token ID (e.g., "user@pam!token-name")
	TokenID string

	// TokenSecret is the API token secret
	TokenSecret string

	// InsecureSkipTLSVerify skips TLS certificate verification (not recommended for production)
	InsecureSkipTLSVerify bool

	// Timeout is the default timeout for API operations
	// If not set, defaults to 300 seconds
	Timeout time.Duration
}

// NewClient creates a new Proxmox API client with the given configuration
func NewClient(config ClientConfig) (*Client, error) {
	if config.APIUrl == "" {
		return nil, fmt.Errorf("APIUrl is required")
	}
	if config.TokenID == "" {
		return nil, fmt.Errorf("TokenID is required")
	}
	if config.TokenSecret == "" {
		return nil, fmt.Errorf("TokenSecret is required")
	}

	// Set default timeout if not provided
	timeout := config.Timeout
	if timeout == 0 {
		timeout = 300 * time.Second
	}

	// Create HTTP client with TLS configuration
	httpClient := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: config.InsecureSkipTLSVerify,
			},
		},
		Timeout: timeout,
	}

	// Setup TLS configuration
	var tlsConfig *tls.Config
	if config.InsecureSkipTLSVerify {
		tlsConfig = &tls.Config{
			InsecureSkipVerify: true,
		}
	}

	// Create the underlying Proxmox API client
	// NewClient(apiUrl, hclient, http_headers, tls, proxyString, taskTimeout, debug)
	apiClient, err := pxapi.NewClient(
		config.APIUrl,
		httpClient,
		"",                     // http_headers - not used with API tokens
		tlsConfig,              // TLS config
		"",                     // proxy server - not using proxy for now
		int(timeout.Seconds()), // task timeout in seconds
		false,                  // debug mode
	)
	if err != nil {
		return nil, NewAPIError("NewClient", err)
	}

	// Parse and set API token authentication
	tokenID := &pxapi.ApiTokenID{}
	if err := tokenID.Parse(config.TokenID); err != nil {
		return nil, NewAPIError("ParseTokenID", fmt.Errorf("invalid token ID format: %w", err))
	}
	apiClient.SetAPIToken(*tokenID, pxapi.ApiTokenSecret(config.TokenSecret))

	client := &Client{
		apiClient: apiClient,
		apiURL:    config.APIUrl,
		timeout:   timeout,
	}

	return client, nil
}

// Ping verifies connectivity to the Proxmox API by fetching the version
func (client *Client) Ping(ctx context.Context) error {
	_, err := client.apiClient.GetVersion(ctx)
	if err != nil {
		return NewAPIError("Ping", err)
	}
	return nil
}

// GetVersion returns the Proxmox VE version information
func (client *Client) GetVersion(ctx context.Context) (string, error) {
	version, err := client.apiClient.GetVersion(ctx)
	if err != nil {
		return "", NewAPIError("GetVersion", err)
	}
	// Version is a struct with Major, Minor, Patch fields
	return fmt.Sprintf("%d.%d.%d", version.Major, version.Minor, version.Patch), nil
}

// GetAPIClient returns the underlying proxmox-api-go client
// This is provided for advanced use cases where direct API access is needed
func (client *Client) GetAPIClient() *pxapi.Client {
	return client.apiClient
}
