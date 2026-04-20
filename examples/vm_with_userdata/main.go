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
	proxmoxHost := os.Getenv("PROXMOX_HOST") // e.g., "192.168.1.100"

	if apiURL == "" || tokenID == "" || tokenSecret == "" || proxmoxHost == "" {
		log.Fatal("Please set PROXMOX_API_URL, PROXMOX_TOKEN_ID, PROXMOX_TOKEN_SECRET, and PROXMOX_HOST environment variables")
	}

	// Create client configuration
	config := proxmox.ClientConfig{
		APIUrl:      apiURL,
		TokenID:     tokenID,
		TokenSecret: tokenSecret,

		// SSH configuration for userdata upload
		ProxmoxHost:       proxmoxHost, // Required for userdata upload
		SSHUser:           "root",      // Default: "root"
		SSHPort:           22,          // Default: 22
		SSHPrivateKeyPath: "",          // Optional: path to SSH private key
		// If not set, will use SSH agent or default key (~/.ssh/id_rsa)

		InsecureSkipTLSVerify: true,
		Timeout:               60 * time.Second,
	}

	// Create new Proxmox client
	client, err := proxmox.NewClient(config)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()

	// Define custom userdata (cloud-config YAML)
	// This is similar to AWS EC2 UserData!
	userdata := `#cloud-config
# This userdata will be uploaded to Proxmox snippets storage automatically

# Set hostname
hostname: web-server-01

# Update packages on first boot
package_update: true
package_upgrade: true

# Install packages
packages:
  - nginx
  - docker.io
  - git
  - curl
  - vim

# Configure firewall
runcmd:
  - ufw allow 22/tcp    # SSH
  - ufw allow 80/tcp    # HTTP
  - ufw allow 443/tcp   # HTTPS
  - ufw --force enable
  - systemctl enable nginx
  - systemctl start nginx
  - echo "<h1>Hello from Proxmox VM with Custom Userdata!</h1>" > /var/www/html/index.html
  - docker run -d --name myapp -p 8080:80 nginx:alpine

# Create users
users:
  - name: ubuntu
    sudo: ALL=(ALL) NOPASSWD:ALL
    shell: /bin/bash
    ssh_authorized_keys:
      - ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABAQ... # Your SSH public key here

# Final message
final_message: "System setup complete! Uptime: $UPTIME seconds"
`

	// Example: Create a VM with custom userdata (like AWS EC2!)
	fmt.Println("=== Creating VM with Custom Userdata ===")
	templateID := 100 // Your template VM ID

	newVM, err := client.CreateVMFromTemplate(ctx, proxmox.CreateVMOptions{
		Name:       "web-server-" + time.Now().Format("20060102-150405"),
		TemplateID: templateID,
		CPU:        2,
		Memory:     4096,
		CloudInit: &proxmox.CloudInitConfig{
			User:            "ubuntu",
			Nameserver:      "8.8.8.8",
			UpgradePackages: true,
			// 🎯 The key feature: Pass in userdata directly!
			// No need to manually upload to snippets - SDK handles it!
			UserData: userdata,
		},
		FullClone:   true,
		StartOnBoot: false,
		Tags:        []string{"web", "production", "automated"},
		Description: "Web server with custom userdata - similar to AWS EC2",
	})
	if err != nil {
		log.Fatalf("Failed to create VM: %v", err)
	}

	fmt.Printf("✅ Created VM: %d (%s)\n", newVM.ID, newVM.Name)
	fmt.Printf("   Userdata uploaded to: local:snippets/vm-%d-userdata.yml\n", newVM.ID)

	// Start the VM
	fmt.Println("\n=== Starting VM ===")
	if err := client.StartVM(ctx, int(newVM.ID)); err != nil {
		log.Fatalf("Failed to start VM: %v", err)
	}
	fmt.Printf("✅ VM %d started\n", newVM.ID)

	// Wait for VM to get IP address
	fmt.Println("\n=== Waiting for VM to get IP address ===")
	for i := 0; i < 30; i++ {
		time.Sleep(5 * time.Second)
		vm, err := client.GetVM(ctx, int(newVM.ID))
		if err != nil {
			log.Printf("Failed to get VM info: %v", err)
			continue
		}

		if vm.IPAddress != "" {
			fmt.Printf("✅ VM IP Address: %s\n", vm.IPAddress)
			fmt.Printf("\n🌐 You can access the web server at: http://%s\n", vm.IPAddress)
			fmt.Printf("   SSH: ssh ubuntu@%s\n", vm.IPAddress)
			break
		}

		fmt.Printf("   Waiting for IP... (attempt %d/30)\n", i+1)
	}

	fmt.Println("\n=== VM Information ===")
	fmt.Printf("VM ID: %d\n", newVM.ID)
	fmt.Printf("Name: %s\n", newVM.Name)
	fmt.Printf("Status: %s\n", newVM.Status)
	fmt.Printf("Node: %s\n", newVM.Node)
	fmt.Printf("CPU: %d cores\n", newVM.CPU)
	fmt.Printf("Memory: %d MB\n", newVM.Memory)

	fmt.Println("\n✨ Done! Your VM is running with custom userdata, just like AWS EC2!")
}
