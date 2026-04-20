package proxmox

import (
	"context"
	"fmt"
	"sort"

	pxapi "github.com/Telmate/proxmox-api-go/proxmox"
)

// GetNodes retrieves a list of all Proxmox nodes with their status
func (client *Client) GetNodes(ctx context.Context) ([]*NodeStatus, error) {
	nodeList, err := client.apiClient.GetNodeList(ctx)
	if err != nil {
		return nil, NewAPIError("GetNodes", err)
	}

	var nodes []*NodeStatus
	for nodeName, nodeDataRaw := range nodeList {
		nodeData, ok := nodeDataRaw.(map[string]interface{})
		if !ok {
			continue
		}

		node := &NodeStatus{
			Name:   NodeName(nodeName),
			Online: extractString(nodeData, "status") == "online",
			Status: extractString(nodeData, "status"),
		}

		// Extract CPU information
		if cpuUsage, ok := nodeData["cpu"].(float64); ok {
			node.CPU.Used = cpuUsage
		}
		if maxCPU, ok := nodeData["maxcpu"].(float64); ok {
			node.CPU.Cores = int(maxCPU)
		}

		// Extract memory information
		if mem, ok := nodeData["mem"].(float64); ok {
			node.Memory.Used = uint64(mem)
		}
		if maxMem, ok := nodeData["maxmem"].(float64); ok {
			node.Memory.Total = uint64(maxMem)
			node.Memory.Free = node.Memory.Total - node.Memory.Used
			if node.Memory.Total > 0 {
				node.Memory.Usage = float64(node.Memory.Used) / float64(node.Memory.Total)
			}
		}

		// Extract disk information
		if disk, ok := nodeData["disk"].(float64); ok {
			node.Disk.Used = uint64(disk)
		}
		if maxDisk, ok := nodeData["maxdisk"].(float64); ok {
			node.Disk.Total = uint64(maxDisk)
			node.Disk.Free = node.Disk.Total - node.Disk.Used
			if node.Disk.Total > 0 {
				node.Disk.Usage = float64(node.Disk.Used) / float64(node.Disk.Total)
			}
		}

		// Extract uptime
		if uptime, ok := nodeData["uptime"].(float64); ok {
			node.Uptime = int64(uptime)
		}

		nodes = append(nodes, node)
	}

	return nodes, nil
}

// GetNodeStatus retrieves detailed status for a specific node
func (client *Client) GetNodeStatus(ctx context.Context, nodeName string) (*NodeStatus, error) {
	if nodeName == "" {
		return nil, fmt.Errorf("node name is required")
	}

	// Get basic node list first
	nodes, err := client.GetNodes(ctx)
	if err != nil {
		return nil, err
	}

	// Find the requested node
	for _, node := range nodes {
		if string(node.Name) == nodeName {
			return node, nil
		}
	}

	return nil, NewAPIError("GetNodeStatus", fmt.Errorf("node %s not found", nodeName))
}

// CheckNodeCapacity checks if a node has sufficient resources for the given requirements
func (client *Client) CheckNodeCapacity(ctx context.Context, nodeName string, requirements VMRequirements) (bool, error) {
	node, err := client.GetNodeStatus(ctx, nodeName)
	if err != nil {
		return false, err
	}

	if !node.Online {
		return false, nil
	}

	// Check CPU capacity
	// Calculate available CPU (assuming some overhead)
	usedCPU := int(float64(node.CPU.Cores) * node.CPU.Used)
	availableCPU := node.CPU.Cores - usedCPU
	if availableCPU < requirements.CPU {
		return false, nil
	}

	// Check memory capacity (convert MB to bytes)
	requiredMemoryBytes := requirements.Memory * 1024 * 1024
	if node.Memory.Free < requiredMemoryBytes {
		return false, nil
	}

	// Check disk capacity (convert GB to bytes)
	requiredDiskBytes := requirements.Disk * 1024 * 1024 * 1024
	if node.Disk.Free < requiredDiskBytes {
		return false, nil
	}

	return true, nil
}

// SelectBestNode selects the most suitable node for creating a VM based on requirements
// Returns the node name and an error if no suitable node is found
func (client *Client) SelectBestNode(ctx context.Context, requirements VMRequirements) (string, error) {
	nodes, err := client.GetNodes(ctx)
	if err != nil {
		return "", err
	}

	var scores []NodeScore

	for _, node := range nodes {
		score := NodeScore{
			NodeName:  node.Name,
			Available: false,
		}

		// Skip offline nodes
		if !node.Online {
			score.Reason = "node is offline"
			scores = append(scores, score)
			continue
		}

		// Check if node has sufficient resources
		hasCapacity, err := client.CheckNodeCapacity(ctx, string(node.Name), requirements)
		if err != nil {
			score.Reason = fmt.Sprintf("failed to check capacity: %v", err)
			scores = append(scores, score)
			continue
		}

		if !hasCapacity {
			score.Reason = "insufficient resources"
			scores = append(scores, score)
			continue
		}

		score.Available = true

		// Calculate score based on available resources
		// Higher score = more available resources
		cpuScore := 1.0 - node.CPU.Used
		memScore := float64(node.Memory.Free) / float64(node.Memory.Total)
		diskScore := float64(node.Disk.Free) / float64(node.Disk.Total)

		// Weighted average: CPU 40%, Memory 40%, Disk 20%
		score.Score = (cpuScore * 0.4) + (memScore * 0.4) + (diskScore * 0.2)

		scores = append(scores, score)
	}

	// Sort by score (highest first)
	sort.Slice(scores, func(i, j int) bool {
		return scores[i].Score > scores[j].Score
	})

	// Return the best available node
	for _, score := range scores {
		if score.Available {
			return string(score.NodeName), nil
		}
	}

	// No suitable node found
	return "", NewAPIError("SelectBestNode", fmt.Errorf("no node has sufficient resources for the requirements (CPU: %d, Memory: %d MB, Disk: %d GB)",
		requirements.CPU, requirements.Memory, requirements.Disk))
}

// GetVMMetrics retrieves resource usage metrics for a specific VM
func (client *Client) GetVMMetrics(ctx context.Context, vmID int) (*VMMetrics, error) {
	if vmID <= 0 {
		return nil, fmt.Errorf("invalid VM ID: %d", vmID)
	}

	vmRef, err := client.apiClient.GetVmRefById(ctx, pxapi.GuestID(vmID))
	if err != nil {
		return nil, NewAPIError("GetVMMetrics", fmt.Errorf("failed to find VM %d: %w", vmID, err))
	}

	// Get VM state which includes resource usage
	vmState, err := client.apiClient.GetVmState(ctx, vmRef)
	if err != nil {
		return nil, NewAPIError("GetVMMetrics", err)
	}

	// Get VM config for allocated resources
	vmConfig, err := client.apiClient.GetVmConfig(ctx, vmRef)
	if err != nil {
		return nil, NewAPIError("GetVMMetrics", err)
	}

	metrics := &VMMetrics{
		VMID: GuestID(vmID),
	}

	// Extract CPU metrics
	if cpuUsage, ok := vmState["cpu"].(float64); ok {
		metrics.CPU.Usage = cpuUsage
	}
	if cores, ok := vmConfig["cores"].(float64); ok {
		metrics.CPU.Cores = int(cores)
	}

	// Extract memory metrics
	if mem, ok := vmState["mem"].(float64); ok {
		metrics.Memory.Used = uint64(mem)
	}
	if maxMem, ok := vmState["maxmem"].(float64); ok {
		metrics.Memory.Total = uint64(maxMem)
		metrics.Memory.Free = metrics.Memory.Total - metrics.Memory.Used
		if metrics.Memory.Total > 0 {
			metrics.Memory.Usage = float64(metrics.Memory.Used) / float64(metrics.Memory.Total)
		}
	}

	// Extract disk I/O metrics
	if diskRead, ok := vmState["diskread"].(float64); ok {
		metrics.Disk.Read = uint64(diskRead)
	}
	if diskWrite, ok := vmState["diskwrite"].(float64); ok {
		metrics.Disk.Write = uint64(diskWrite)
	}

	// Extract network metrics
	if netIn, ok := vmState["netin"].(float64); ok {
		metrics.Network.In = uint64(netIn)
	}
	if netOut, ok := vmState["netout"].(float64); ok {
		metrics.Network.Out = uint64(netOut)
	}

	return metrics, nil
}

// GetNodeMetrics retrieves resource usage metrics for a specific node
// This is essentially an alias for GetNodeStatus for semantic clarity
func (client *Client) GetNodeMetrics(ctx context.Context, nodeName string) (*NodeStatus, error) {
	return client.GetNodeStatus(ctx, nodeName)
}

// Helper function to safely extract string from map
func extractString(m map[string]interface{}, key string) string {
	if val, ok := m[key].(string); ok {
		return val
	}
	return ""
}
