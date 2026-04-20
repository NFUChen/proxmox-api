package proxmox

import (
	"context"
	"fmt"

	pxapi "github.com/Telmate/proxmox-api-go/proxmox"
)

// GetStorages retrieves a list of all storages on a specific node
func (client *Client) GetStorages(ctx context.Context, nodeName string) ([]*StorageContext, error) {
	if nodeName == "" {
		return nil, fmt.Errorf("node name is required")
	}

	// Get storage list from the API
	// The API endpoint is /nodes/{node}/storage
	storageList, err := client.apiClient.GetResourceList(ctx, "storage")
	if err != nil {
		return nil, NewAPIError("GetStorages", err)
	}

	var storages []*StorageContext

	for _, storageRaw := range storageList {
		storageData, ok := storageRaw.(map[string]interface{})
		if !ok {
			continue
		}

		// Filter by node if the storage has node information
		if nodeStr, ok := storageData["node"].(string); ok {
			if nodeStr != nodeName {
				continue
			}
		}

		storage := &StorageContext{}

		// Extract basic information
		if id, ok := storageData["storage"].(string); ok {
			storage.Name = id
		}
		if storageType, ok := storageData["type"].(string); ok {
			storage.Type = storageType
		}
		if node, ok := storageData["node"].(string); ok {
			storage.Node = NodeName(node)
		}

		// Extract status
		if status, ok := storageData["status"].(string); ok {
			storage.Active = status == "available"
		}
		if enabled, ok := storageData["enabled"].(float64); ok {
			storage.Enabled = enabled == 1
		}
		if shared, ok := storageData["shared"].(float64); ok {
			storage.Shared = shared == 1
		}

		// Extract capacity information
		if total, ok := storageData["total"].(float64); ok {
			storage.Total = uint64(total)
		}
		if used, ok := storageData["used"].(float64); ok {
			storage.Used = uint64(used)
		}
		if avail, ok := storageData["avail"].(float64); ok {
			storage.Free = uint64(avail)
		}

		// Calculate usage percentage
		if storage.Total > 0 {
			storage.Usage = float64(storage.Used) / float64(storage.Total)
		}

		// Extract content types
		if content, ok := storageData["content"].(string); ok {
			// Content is comma-separated string like "images,iso,vztmpl"
			storage.Content = parseContentTypes(content)
		}

		storages = append(storages, storage)
	}

	return storages, nil
}

// GetStorageStatus retrieves detailed status for a specific storage on a node
func (client *Client) GetStorageStatus(ctx context.Context, nodeName, storageName string) (*StorageStatus, error) {
	if nodeName == "" {
		return nil, fmt.Errorf("node name is required")
	}
	if storageName == "" {
		return nil, fmt.Errorf("storage name is required")
	}

	// Get the storage status from the API
	statusData, err := client.apiClient.GetStorageStatus(ctx, &pxapi.VmRef{}, storageName)
	if err != nil {
		return nil, NewAPIError("GetStorageStatus", err)
	}

	status := &StorageStatus{
		StorageContext: StorageContext{
			Name: storageName,
			Node: NodeName(nodeName),
		},
	}

	// Extract information from status data
	if storageType, ok := statusData["type"].(string); ok {
		status.Type = storageType
	}
	if active, ok := statusData["active"].(float64); ok {
		status.Active = active == 1
		status.Available = active == 1
	}
	if enabled, ok := statusData["enabled"].(float64); ok {
		status.Enabled = enabled == 1
	}
	if shared, ok := statusData["shared"].(float64); ok {
		status.Shared = shared == 1
	}

	// Extract capacity
	if total, ok := statusData["total"].(float64); ok {
		status.Total = uint64(total)
	}
	if used, ok := statusData["used"].(float64); ok {
		status.Used = uint64(used)
	}
	if avail, ok := statusData["avail"].(float64); ok {
		status.Free = uint64(avail)
	}

	if status.Total > 0 {
		status.Usage = float64(status.Used) / float64(status.Total)
	}

	// Extract path for directory-based storage
	if path, ok := statusData["path"].(string); ok {
		status.Path = path
	}

	// Extract content types
	if content, ok := statusData["content"].(string); ok {
		status.Content = parseContentTypes(content)
	}

	return status, nil
}

// CheckStorageSpace checks if a storage has sufficient free space
// requiredBytes is the amount of space required in bytes
func (client *Client) CheckStorageSpace(ctx context.Context, nodeName, storageName string, requiredBytes uint64) (bool, error) {
	status, err := client.GetStorageStatus(ctx, nodeName, storageName)
	if err != nil {
		return false, err
	}

	if !status.Available {
		return false, nil
	}

	return status.Free >= requiredBytes, nil
}

// Helper function to parse content types from comma-separated string
func parseContentTypes(content string) []string {
	if content == "" {
		return nil
	}

	var types []string
	for _, t := range split(content, ",") {
		trimmed := trim(t)
		if trimmed != "" {
			types = append(types, trimmed)
		}
	}
	return types
}

// Helper function to split string (avoiding strings import)
func split(s, sep string) []string {
	if s == "" {
		return nil
	}
	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if i+len(sep) <= len(s) && s[i:i+len(sep)] == sep {
			result = append(result, s[start:i])
			start = i + len(sep)
			i += len(sep) - 1
		}
	}
	result = append(result, s[start:])
	return result
}

// Helper function to trim whitespace
func trim(s string) string {
	start := 0
	end := len(s)

	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n') {
		end--
	}

	return s[start:end]
}
