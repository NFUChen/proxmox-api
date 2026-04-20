# Proxmox Client Test Example

This example demonstrates basic client initialization and connectivity testing.

## Prerequisites

You need:
- A Proxmox VE server
- An API token with appropriate permissions

## Creating an API Token

1. Log in to Proxmox web interface
2. Go to Datacenter → Permissions → API Tokens
3. Click "Add" to create a new token
4. Note down the Token ID and Secret (you won't see the secret again!)

Example Token ID format: `user@pam!token-name`

## Running the Example

```bash
# Set environment variables
export PROXMOX_API_URL="https://your-proxmox-server:8006/api2/json"
export PROXMOX_TOKEN_ID="your-user@pam!your-token-name"
export PROXMOX_TOKEN_SECRET="your-secret-here"

# Run the example
cd examples/client_test
go run main.go
```

## Expected Output

```
Testing connectivity to Proxmox API...
✓ Successfully connected to Proxmox API
✓ Proxmox VE version: 8.2.2

Client initialization successful!
```

## Troubleshooting

### "connection refused" error
- Check that the Proxmox API URL is correct
- Verify the server is accessible from your network
- Check firewall settings (port 8006)

### "authentication failed" error
- Verify your Token ID and Secret are correct
- Check that the token hasn't been deleted or expired
- Ensure the token has appropriate permissions

### "x509: certificate signed by unknown authority" error
- The example uses `InsecureSkipTLSVerify: true` which should handle this
- For production, properly configure TLS certificates
