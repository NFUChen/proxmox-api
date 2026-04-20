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
	apiClient         *pxapi.Client
	apiURL            string
	proxmoxHost       string
	sshUser           string
	sshPort           int
	sshPrivateKeyPath string
	timeout           time.Duration
}

// ClientConfig contains configuration for creating a new Proxmox client
type ClientConfig struct {
	// APIUrl is the Proxmox API endpoint (e.g., "https://proxmox.example.com:8006/api2/json")
	APIUrl string

	// TokenID is the API token ID (e.g., "user@pam!token-name")
	TokenID string

	// TokenSecret is the API token secret
	TokenSecret string

	// ProxmoxHost is the Proxmox host for SSH operations (e.g., "192.168.1.100")
	// Required for userdata snippet uploads
	ProxmoxHost string

	// SSHUser is the SSH user for snippet uploads (default: "root")
	SSHUser string

	// SSHPort is the SSH port (default: 22)
	SSHPort int

	// SSHPrivateKeyPath is the path to SSH private key file (e.g., "/home/user/.ssh/id_rsa")
	// If not specified, will use SSH agent or default key
	SSHPrivateKeyPath string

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

	// Set SSH defaults
	sshUser := config.SSHUser
	if sshUser == "" {
		sshUser = "root"
	}

	sshPort := config.SSHPort
	if sshPort == 0 {
		sshPort = 22
	}

	client := &Client{
		apiClient:         apiClient,
		apiURL:            config.APIUrl,
		proxmoxHost:       config.ProxmoxHost,
		sshUser:           sshUser,
		sshPort:           sshPort,
		sshPrivateKeyPath: config.SSHPrivateKeyPath,
		timeout:           timeout,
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
