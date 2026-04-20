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

	// Create client
	config := proxmox.ClientConfig{
		APIUrl:                apiURL,
		TokenID:               tokenID,
		TokenSecret:           tokenSecret,
		InsecureSkipTLSVerify: true,
		Timeout:               30 * time.Second,
	}

	client, err := proxmox.NewClient(config)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()

	// Example 1: Get all nodes and their status
	fmt.Println("=== Proxmox Cluster Nodes ===")
	nodes, err := client.GetNodes(ctx)
	if err != nil {
		log.Fatalf("Failed to get nodes: %v", err)
	}

	fmt.Printf("Found %d nodes:\n\n", len(nodes))
	for _, node := range nodes {
		fmt.Printf("Node: %s\n", node.Name)
		fmt.Printf("  Status: %s (Online: %v)\n", node.Status, node.Online)
		fmt.Printf("  CPU: %d cores (%.1f%% used)\n", node.CPU.Cores, node.CPU.Used*100)
		fmt.Printf("  Memory: %d GB total, %d GB free (%.1f%% used)\n",
			node.Memory.Total/(1024*1024*1024),
			node.Memory.Free/(1024*1024*1024),
			node.Memory.Usage*100)
		fmt.Printf("  Disk: %d GB total, %d GB free (%.1f%% used)\n",
			node.Disk.Total/(1024*1024*1024),
			node.Disk.Free/(1024*1024*1024),
			node.Disk.Usage*100)
		fmt.Printf("  Uptime: %d seconds\n\n", node.Uptime)
	}

	// Example 2: Get detailed status for a specific node
	if len(nodes) > 0 {
		nodeName := string(nodes[0].Name)
		fmt.Printf("=== Detailed Node Status: %s ===\n", nodeName)

		nodeStatus, err := client.GetNodeStatus(ctx, nodeName)
		if err != nil {
			log.Printf("Failed to get node status: %v", err)
		} else {
			fmt.Printf("CPU Cores: %d\n", nodeStatus.CPU.Cores)
			fmt.Printf("Memory: %d MB used / %d MB total\n",
				nodeStatus.Memory.Used/(1024*1024),
				nodeStatus.Memory.Total/(1024*1024))
		}
		fmt.Println()
	}

	// Example 3: Smart node selection
	fmt.Println("=== Smart Node Selection ===")
	requirements := proxmox.VMRequirements{
		CPU:    4,    // 4 cores
		Memory: 4096, // 4 GB
		Disk:   100,  // 100 GB
	}

	fmt.Printf("Finding best node for: %d cores, %d MB RAM, %d GB disk\n",
		requirements.CPU, requirements.Memory, requirements.Disk)

	bestNode, err := client.SelectBestNode(ctx, requirements)
	if err != nil {
		log.Printf("Failed to select best node: %v", err)
	} else {
		fmt.Printf("✓ Selected node: %s\n", bestNode)

		// Verify node capacity
		hasCapacity, err := client.CheckNodeCapacity(ctx, bestNode, requirements)
		if err != nil {
			log.Printf("Failed to check capacity: %v", err)
		} else {
			fmt.Printf("✓ Node has capacity: %v\n", hasCapacity)
		}
	}
	fmt.Println()

	// Example 4: List templates
	fmt.Println("=== Available Templates ===")
	templates, err := client.ListTemplates(ctx)
	if err != nil {
		log.Printf("Failed to list templates: %v", err)
	} else {
		fmt.Printf("Found %d templates:\n", len(templates))
		for _, tmpl := range templates {
			fmt.Printf("  ID: %d, Name: %s, Node: %s\n", tmpl.ID, tmpl.Name, tmpl.Node)
		}
	}
	fmt.Println()

	// Example 5: Check if a specific template exists
	templateID := 100 // Change this to your template ID
	exists, err := client.TemplateExists(ctx, templateID)
	if err != nil {
		log.Printf("Failed to check template: %v", err)
	} else {
		fmt.Printf("Template %d exists: %v\n", templateID, exists)
	}
	fmt.Println()

	// Example 6: Get VM metrics (if VMs exist)
	vms, err := client.ListVMs(ctx, &proxmox.VMListOptions{
		IncludeStopped: false, // Only running VMs
	})
	if err != nil {
		log.Printf("Failed to list VMs: %v", err)
	} else if len(vms) > 0 {
		fmt.Println("=== VM Metrics ===")
		vmID := int(vms[0].ID)
		metrics, err := client.GetVMMetrics(ctx, vmID)
		if err != nil {
			log.Printf("Failed to get VM metrics: %v", err)
		} else {
			fmt.Printf("VM %d Metrics:\n", vmID)
			fmt.Printf("  CPU: %.1f%% (%d cores)\n", metrics.CPU.Usage*100, metrics.CPU.Cores)
			fmt.Printf("  Memory: %d MB used / %d MB total (%.1f%%)\n",
				metrics.Memory.Used/(1024*1024),
				metrics.Memory.Total/(1024*1024),
				metrics.Memory.Usage*100)
			fmt.Printf("  Disk I/O: %d MB read, %d MB written\n",
				metrics.Disk.Read/(1024*1024),
				metrics.Disk.Write/(1024*1024))
			fmt.Printf("  Network: %d MB in, %d MB out\n",
				metrics.Network.In/(1024*1024),
				metrics.Network.Out/(1024*1024))
		}
		fmt.Println()
	}

	// Example 7: List storage on a node
	if len(nodes) > 0 {
		nodeName := string(nodes[0].Name)
		fmt.Printf("=== Storage on %s ===\n", nodeName)

		storages, err := client.GetStorages(ctx, nodeName)
		if err != nil {
			log.Printf("Failed to get storages: %v", err)
		} else {
			fmt.Printf("Found %d storages:\n", len(storages))
			for _, storage := range storages {
				fmt.Printf("  %s (%s):\n", storage.Name, storage.Type)
				fmt.Printf("    Total: %d GB, Free: %d GB (%.1f%% used)\n",
					storage.Total/(1024*1024*1024),
					storage.Free/(1024*1024*1024),
					storage.Usage*100)
				fmt.Printf("    Shared: %v, Active: %v\n", storage.Shared, storage.Active)
				fmt.Printf("    Content types: %v\n", storage.Content)
			}
		}
	}

	fmt.Println("\nDone!")
}
