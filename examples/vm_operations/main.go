package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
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
		InsecureSkipTLSVerify: true,
		Timeout:               60 * time.Second,
	}

	// Create new Proxmox client
	client, err := proxmox.NewClient(config)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()

	// Example 1: List all VMs
	fmt.Println("=== Listing all VMs ===")
	vms, err := client.ListVMs(ctx, &proxmox.VMListOptions{
		IncludeStopped: true,
	})
	if err != nil {
		log.Fatalf("Failed to list VMs: %v", err)
	}

	fmt.Printf("Found %d VMs:\n", len(vms))
	for _, vm := range vms {
		fmt.Printf("  ID: %d, Name: %s, Status: %s, Node: %s\n",
			vm.ID, vm.Name, vm.Status, vm.Node)
	}

	// Example 2: Get details of a specific VM (if available)
	if len(vms) > 0 {
		fmt.Println("\n=== Getting VM details ===")
		vmID := int(vms[0].ID)
		vm, err := client.GetVM(ctx, vmID)
		if err != nil {
			log.Printf("Failed to get VM %d: %v", vmID, err)
		} else {
			fmt.Printf("VM %d (%s):\n", vm.ID, vm.Name)
			fmt.Printf("  Status: %s\n", vm.Status)
			fmt.Printf("  Node: %s\n", vm.Node)
			fmt.Printf("  CPU: %d cores\n", vm.CPU)
			fmt.Printf("  Memory: %d MB\n", vm.Memory)
			if vm.IPAddress != "" {
				fmt.Printf("  IP Address: %s\n", vm.IPAddress)
			}
		}
	}

	// Example 3: Create a VM from template (commented out to avoid accidents)
	// Uncomment and modify these values to test VM creation
	/*
		templateID, _ := strconv.Atoi(os.Getenv("TEMPLATE_ID")) // e.g., 100
		if templateID > 0 {
			fmt.Println("\n=== Creating VM from template ===")
			newVM, err := client.CreateVMFromTemplate(ctx, proxmox.CreateVMOptions{
				Name:       "test-vm-" + time.Now().Format("20060102-150405"),
				TemplateID: templateID,
				CPU:        2,
				Memory:     2048,
				Pool:       "",
				CloudInit: &proxmox.CloudInitConfig{
					User:       "ubuntu",
					Nameserver: "8.8.8.8",
				},
				FullClone:    true,
				StartOnBoot:  false,
				Tags:         []string{"test", "automated"},
				Description:  "Test VM created by example",
			})
			if err != nil {
				log.Fatalf("Failed to create VM: %v", err)
			}

			fmt.Printf("Created VM: %d (%s)\n", newVM.ID, newVM.Name)

			// Start the newly created VM
			fmt.Println("\n=== Starting VM ===")
			if err := client.StartVM(ctx, int(newVM.ID)); err != nil {
				log.Printf("Failed to start VM: %v", err)
			} else {
				fmt.Printf("VM %d started successfully\n", newVM.ID)
			}

			// Wait a bit for the VM to boot
			time.Sleep(5 * time.Second)

			// Get updated VM info
			updatedVM, err := client.GetVM(ctx, int(newVM.ID))
			if err != nil {
				log.Printf("Failed to get updated VM info: %v", err)
			} else {
				fmt.Printf("VM Status: %s\n", updatedVM.Status)
				if updatedVM.IPAddress != "" {
					fmt.Printf("VM IP: %s\n", updatedVM.IPAddress)
				}
			}

			// Stop the VM
			fmt.Println("\n=== Stopping VM ===")
			if err := client.StopVM(ctx, int(newVM.ID), nil); err != nil {
				log.Printf("Failed to stop VM: %v", err)
			} else {
				fmt.Printf("VM %d stopped successfully\n", newVM.ID)
			}

			// Delete the VM (cleanup)
			fmt.Println("\n=== Deleting VM ===")
			if err := client.DeleteVM(ctx, int(newVM.ID), nil); err != nil {
				log.Printf("Failed to delete VM: %v", err)
			} else {
				fmt.Printf("VM %d deleted successfully\n", newVM.ID)
			}
		}
	*/

	_ = strconv.Atoi // Suppress unused import warning

	fmt.Println("\nDone!")
}
