package proxmox

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"os/exec"
	"strings"
)

// SnippetUploadOptions contains options for uploading snippets
type SnippetUploadOptions struct {
	// Filename for the snippet (e.g., "vm-100-userdata.yml")
	Filename string

	// Content is the actual content to upload
	Content string

	// Storage is the storage name (default: "local")
	Storage string
}

// UploadSnippet uploads content to Proxmox snippets storage via SSH
// This mimics the Terraform approach of using SSH to upload files
// Note: Uploads to the host specified in ClientConfig.ProxmoxHost
func (client *Client) UploadSnippet(ctx context.Context, options SnippetUploadOptions) (string, error) {
	if client.proxmoxHost == "" {
		return "", fmt.Errorf("ProxmoxHost must be configured in ClientConfig for snippet uploads")
	}
	if options.Filename == "" {
		return "", fmt.Errorf("filename is required")
	}
	if options.Content == "" {
		return "", fmt.Errorf("content is required")
	}

	// Default storage
	storage := options.Storage
	if storage == "" {
		storage = "local"
	}

	// Ensure snippets directory exists
	snippetsDir := "/var/lib/vz/snippets"
	mkdirCmd := fmt.Sprintf("mkdir -p %s", snippetsDir)
	if err := client.executeSSHCommand(ctx, mkdirCmd); err != nil {
		return "", fmt.Errorf("failed to create snippets directory: %w", err)
	}

	// Base64 encode content for safe transfer (same as Terraform approach)
	encoded := base64.StdEncoding.EncodeToString([]byte(options.Content))

	// Upload via SSH using base64 decoding (mimics Terraform's approach)
	uploadCmd := fmt.Sprintf(
		"echo '%s' | base64 -d > %s/%s",
		encoded,
		snippetsDir,
		options.Filename,
	)

	if err := client.executeSSHCommand(ctx, uploadCmd); err != nil {
		return "", fmt.Errorf("failed to upload snippet: %w", err)
	}

	// Return the storage path in Proxmox format
	snippetPath := fmt.Sprintf("%s:snippets/%s", storage, options.Filename)
	return snippetPath, nil
}

// DeleteSnippet removes a snippet file from Proxmox storage
// Note: Deletes from the host specified in ClientConfig.ProxmoxHost
func (client *Client) DeleteSnippet(ctx context.Context, filename string) error {
	if client.proxmoxHost == "" {
		return fmt.Errorf("ProxmoxHost must be configured in ClientConfig for snippet operations")
	}
	if filename == "" {
		return fmt.Errorf("filename is required")
	}

	snippetsDir := "/var/lib/vz/snippets"
	deleteCmd := fmt.Sprintf("rm -f %s/%s", snippetsDir, filename)

	if err := client.executeSSHCommand(ctx, deleteCmd); err != nil {
		return fmt.Errorf("failed to delete snippet: %w", err)
	}

	return nil
}

// GenerateSnippetFilename creates a unique filename for a VM's userdata
func GenerateSnippetFilename(vmID int, suffix string) string {
	if suffix == "" {
		suffix = "userdata"
	}
	return fmt.Sprintf("vm-%d-%s.yml", vmID, suffix)
}

// HashContent generates MD5 hash of content (useful for change detection)
func HashContent(content string) string {
	hash := md5.Sum([]byte(content))
	return fmt.Sprintf("%x", hash)
}

// executeSSHCommand executes a command on remote Proxmox host via SSH
// This mimics the Terraform null_resource + local-exec approach
func (client *Client) executeSSHCommand(ctx context.Context, command string) error {
	if client.proxmoxHost == "" {
		return fmt.Errorf("proxmox host is required")
	}

	// Build SSH command arguments
	args := []string{
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
	}

	// Add private key if specified
	if client.sshPrivateKeyPath != "" {
		args = append(args, "-i", client.sshPrivateKeyPath)
	}

	// Add port if not default
	if client.sshPort != 22 {
		args = append(args, "-p", fmt.Sprintf("%d", client.sshPort))
	}

	// Add user@host
	args = append(args, fmt.Sprintf("%s@%s", client.sshUser, client.proxmoxHost))

	// Add command
	args = append(args, command)

	// Create SSH command
	sshCmd := exec.CommandContext(ctx, "ssh", args...)

	// Execute command
	output, err := sshCmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("SSH command failed: %w, output: %s", err, string(output))
	}

	return nil
}

// ValidateSnippetExists checks if a snippet file exists on the Proxmox host
// Note: Checks on the host specified in ClientConfig.ProxmoxHost
func (client *Client) ValidateSnippetExists(ctx context.Context, filename string) (bool, error) {
	if client.proxmoxHost == "" {
		return false, fmt.Errorf("ProxmoxHost must be configured in ClientConfig for snippet operations")
	}
	if filename == "" {
		return false, fmt.Errorf("filename is required")
	}

	snippetsDir := "/var/lib/vz/snippets"
	checkCmd := fmt.Sprintf("test -f %s/%s && echo 'exists' || echo 'not_found'", snippetsDir, filename)

	// Build SSH command arguments
	args := []string{
		"-o", "StrictHostKeyChecking=no",
		"-o", "UserKnownHostsFile=/dev/null",
	}

	if client.sshPrivateKeyPath != "" {
		args = append(args, "-i", client.sshPrivateKeyPath)
	}

	if client.sshPort != 22 {
		args = append(args, "-p", fmt.Sprintf("%d", client.sshPort))
	}

	args = append(args, fmt.Sprintf("%s@%s", client.sshUser, client.proxmoxHost))
	args = append(args, checkCmd)

	cmd := exec.CommandContext(ctx, "ssh", args...)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return false, fmt.Errorf("failed to check snippet existence: %w", err)
	}

	result := strings.TrimSpace(string(output))
	return result == "exists", nil
}
