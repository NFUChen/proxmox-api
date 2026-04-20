package proxmox

import (
	"context"
	"fmt"
	"net/netip"

	pxapi "github.com/Telmate/proxmox-api-go/proxmox"
)

// CreateVMFromTemplate creates a new VM by cloning from a template
func (client *Client) CreateVMFromTemplate(ctx context.Context, options CreateVMOptions) (*VMContext, error) {
	// Validate required options
	if options.Name == "" {
		return nil, fmt.Errorf("VM name is required")
	}
	if options.TemplateID <= 0 {
		return nil, fmt.Errorf("valid template ID is required")
	}

	// Select target node if not specified
	targetNode := options.TargetNode
	if targetNode == "" {
		node, err := client.selectBestNode(ctx)
		if err != nil {
			return nil, NewAPIError("CreateVMFromTemplate", fmt.Errorf("failed to select node: %w", err))
		}
		targetNode = node
	}

	// Create VmRef for the source template
	sourceVMRef := pxapi.NewVmRef(pxapi.GuestID(options.TemplateID))
	sourceVMRef.SetNode(targetNode)
	sourceVMRef.SetVmType(pxapi.GuestQemu)

	// Prepare clone parameters
	var poolName *pxapi.PoolName
	if options.Pool != "" {
		pool := pxapi.PoolName(options.Pool)
		poolName = &pool
	}

	guestName := pxapi.GuestName(options.Name)

	// Prepare clone target
	var cloneTarget pxapi.CloneQemuTarget
	if options.FullClone {
		cloneTarget = pxapi.CloneQemuTarget{
			Full: &pxapi.CloneQemuFull{
				Node: pxapi.NodeName(targetNode),
				Name: &guestName,
				Pool: poolName,
			},
		}
	} else {
		cloneTarget = pxapi.CloneQemuTarget{
			Linked: &pxapi.CloneLinked{
				Node: pxapi.NodeName(targetNode),
				Name: &guestName,
				Pool: poolName,
			},
		}
	}

	// Execute the clone operation
	newVMRef, err := sourceVMRef.CloneQemu(ctx, cloneTarget, client.apiClient)
	if err != nil {
		return nil, NewAPIError("CreateVMFromTemplate", fmt.Errorf("failed to clone VM: %w", err))
	}

	// Now update the VM configuration with the requested settings
	config := pxapi.ConfigQemu{
		Description: &options.Description,
		Tags:        buildTags(options.Tags),
	}

	// Set CPU if specified
	if options.CPU > 0 {
		cores := pxapi.QemuCpuCores(options.CPU)
		config.CPU = &pxapi.QemuCPU{
			Cores: &cores,
		}
	}

	// Set Memory if specified
	if options.Memory > 0 {
		memory := pxapi.QemuMemoryCapacity(options.Memory)
		config.Memory = &pxapi.QemuMemory{
			CapacityMiB: &memory,
		}
	}

	// Set StartOnBoot
	if options.StartOnBoot {
		config.StartAtNodeBoot = &options.StartOnBoot
	}

	// Apply cloud-init configuration if provided
	if options.CloudInit != nil {
		config.CloudInit = buildCloudInitConfig(options.CloudInit)

		// Handle custom userdata if provided
		if options.CloudInit.UserData != "" {
			// Upload userdata to snippets storage
			snippetFilename := GenerateSnippetFilename(int(newVMRef.VmId()), "userdata")
			_, err := client.UploadSnippet(ctx, SnippetUploadOptions{
				Filename: snippetFilename,
				Content:  options.CloudInit.UserData,
				Storage:  "local",
			})
			if err != nil {
				return nil, NewAPIError("CreateVMFromTemplate", fmt.Errorf("failed to upload userdata: %w", err))
			}

			// Set cicustom to reference the uploaded userdata
			// Format: "snippets/<filename>"
			if config.CloudInit == nil {
				config.CloudInit = &pxapi.CloudInit{}
			}
			config.CloudInit.Custom = &pxapi.CloudInitCustom{
				User: &pxapi.CloudInitSnippet{
					Storage:  "local",
					FilePath: pxapi.CloudInitSnippetPath(fmt.Sprintf("snippets/%s", snippetFilename)),
				},
			}
		}
	}

	// Update the VM configuration
	_, err = config.Update(ctx, false, newVMRef, client.apiClient)
	if err != nil {
		// VM was created but configuration update failed
		// Log this but don't fail completely
		return nil, NewAPIError("CreateVMFromTemplate", fmt.Errorf("VM created but configuration update failed: %w", err))
	}

	// Get the created VM information
	return client.GetVM(ctx, int(newVMRef.VmId()))
}

// DeleteVM deletes a VM
func (client *Client) DeleteVM(ctx context.Context, vmID int, options *DeleteVMOptions) error {
	if vmID <= 0 {
		return fmt.Errorf("invalid VM ID: %d", vmID)
	}

	// Get VM reference
	vmRef, err := client.apiClient.GetVmRefById(ctx, pxapi.GuestID(vmID))
	if err != nil {
		return NewAPIError("DeleteVM", fmt.Errorf("failed to find VM %d: %w", vmID, err))
	}

	// Prepare delete parameters
	params := make(map[string]interface{})
	if options != nil {
		if options.Purge {
			params["purge"] = 1
		}
		if options.DestroyUnreferencedDisks {
			params["destroy-unreferenced-disks"] = 1
		}
		if options.SkipLock {
			params["skiplock"] = 1
		}
	}

	// Delete the VM
	var exitStatus string
	if len(params) > 0 {
		exitStatus, err = client.apiClient.DeleteVmParams(ctx, vmRef, params)
	} else {
		exitStatus, err = client.apiClient.DeleteVm(ctx, vmRef)
	}

	if err != nil {
		return NewAPIError("DeleteVM", err)
	}

	if exitStatus != "OK" {
		return NewAPIError("DeleteVM", fmt.Errorf("delete failed with status: %s", exitStatus))
	}

	return nil
}

// StartVM starts a VM
func (client *Client) StartVM(ctx context.Context, vmID int) error {
	if vmID <= 0 {
		return fmt.Errorf("invalid VM ID: %d", vmID)
	}

	vmRef, err := client.apiClient.GetVmRefById(ctx, pxapi.GuestID(vmID))
	if err != nil {
		return NewAPIError("StartVM", fmt.Errorf("failed to find VM %d: %w", vmID, err))
	}

	exitStatus, err := client.apiClient.StartVm(ctx, vmRef)
	if err != nil {
		return NewAPIError("StartVM", err)
	}

	if exitStatus != "OK" {
		return NewAPIError("StartVM", fmt.Errorf("start failed with status: %s", exitStatus))
	}

	return nil
}

// StopVM stops a VM
func (client *Client) StopVM(ctx context.Context, vmID int, options *StopVMOptions) error {
	if vmID <= 0 {
		return fmt.Errorf("invalid VM ID: %d", vmID)
	}

	vmRef, err := client.apiClient.GetVmRefById(ctx, pxapi.GuestID(vmID))
	if err != nil {
		return NewAPIError("StopVM", fmt.Errorf("failed to find VM %d: %w", vmID, err))
	}

	var exitStatus string
	if options != nil && options.ForceStop {
		// Hard stop
		exitStatus, err = client.apiClient.StopVm(ctx, vmRef)
	} else {
		// Graceful shutdown
		exitStatus, err = client.apiClient.ShutdownVm(ctx, vmRef)
	}

	if err != nil {
		return NewAPIError("StopVM", err)
	}

	if exitStatus != "OK" {
		return NewAPIError("StopVM", fmt.Errorf("stop failed with status: %s", exitStatus))
	}

	return nil
}

// GetVM retrieves information about a specific VM
func (client *Client) GetVM(ctx context.Context, vmID int) (*VMContext, error) {
	if vmID <= 0 {
		return nil, fmt.Errorf("invalid VM ID: %d", vmID)
	}

	vmRef, err := client.apiClient.GetVmRefById(ctx, pxapi.GuestID(vmID))
	if err != nil {
		return nil, NewAPIError("GetVM", fmt.Errorf("failed to find VM %d: %w", vmID, err))
	}

	// Get VM state
	vmState, err := client.apiClient.GetVmState(ctx, vmRef)
	if err != nil {
		return nil, NewAPIError("GetVM", err)
	}

	// Get VM config
	vmConfig, err := client.apiClient.GetVmConfig(ctx, vmRef)
	if err != nil {
		return nil, NewAPIError("GetVM", err)
	}

	// Build VMContext from the response
	vm := &VMContext{
		ID:     GuestID(vmRef.VmId()),
		Node:   NodeName(vmRef.Node()),
		VMType: string(vmRef.GetVmType()),
	}

	// Extract name
	if name, ok := vmConfig["name"].(string); ok {
		vm.Name = name
	}

	// Extract status
	if status, ok := vmState["status"].(string); ok {
		vm.Status = status
	}

	// Extract CPU cores
	if cores, ok := vmConfig["cores"].(float64); ok {
		vm.CPU = int(cores)
	}

	// Extract memory
	if memory, ok := vmConfig["memory"].(float64); ok {
		vm.Memory = int(memory)
	}

	// Extract uptime if running
	if uptime, ok := vmState["uptime"].(float64); ok {
		vm.Uptime = int64(uptime)
	}

	// Try to get IP address from guest agent if available
	if vm.Status == "running" {
		interfaces, err := client.apiClient.GetVmAgentNetworkInterfaces(ctx, vmRef)
		if err == nil && len(interfaces) > 0 {
			// Find the first non-loopback interface with an IPv4 address
			for _, iface := range interfaces {
				if iface.Name != "lo" && len(iface.IpAddresses) > 0 {
					for _, ip := range iface.IpAddresses {
						// Check if it's an IPv4 address
						if ip.To4() != nil {
							vm.IPAddress = ip.String()
							break
						}
					}
					if vm.IPAddress != "" {
						break
					}
				}
			}
		}
	}

	return vm, nil
}

// ListVMs lists all VMs, optionally filtered by the provided options
func (client *Client) ListVMs(ctx context.Context, options *VMListOptions) ([]*VMContext, error) {
	// Get all guests
	guests, err := pxapi.ListGuests(ctx, client.apiClient)
	if err != nil {
		return nil, NewAPIError("ListVMs", err)
	}

	var vms []*VMContext

	// Iterate through all guests
	for guestID, rawGuest := range guests {
		// Apply filters
		if options != nil {
			// Filter by node
			if options.Node != "" && string(rawGuest.GetNode()) != options.Node {
				continue
			}

			// Filter by pool
			if options.Pool != "" && string(rawGuest.GetPool()) != options.Pool {
				continue
			}

			// Filter by type
			if options.Type != "" && string(rawGuest.GetType()) != options.Type {
				continue
			}

			// Filter by running status (check if status is "running")
			if !options.IncludeStopped && rawGuest.GetStatus().String() != "running" {
				continue
			}
		}

		// Create basic VM info
		vm := &VMContext{
			ID:     GuestID(guestID),
			Node:   NodeName(rawGuest.GetNode()),
			VMType: string(rawGuest.GetType()),
			Name:   string(rawGuest.GetName()),
			Status: rawGuest.GetStatus().String(),
		}

		vms = append(vms, vm)
	}

	return vms, nil
}

// Helper: selectBestNode selects a node with available resources
func (client *Client) selectBestNode(ctx context.Context) (string, error) {
	nodeList, err := client.apiClient.GetNodeList(ctx)
	if err != nil {
		return "", err
	}

	// Simple selection: return the first online node
	// TODO: implement more sophisticated selection based on resources
	for nodeName, nodeData := range nodeList {
		if nodeMap, ok := nodeData.(map[string]interface{}); ok {
			if status, ok := nodeMap["status"].(string); ok && status == "online" {
				return nodeName, nil
			}
		}
	}

	return "", fmt.Errorf("no online nodes available")
}

// Helper: buildTags converts a string slice to Tags
func buildTags(tags []string) *pxapi.Tags {
	if len(tags) == 0 {
		return nil
	}
	var result pxapi.Tags
	for _, tag := range tags {
		result = append(result, pxapi.Tag(tag))
	}
	return &result
}

// Helper: buildCloudInitConfig converts CloudInitConfig to pxapi.CloudInit
func buildCloudInitConfig(config *CloudInitConfig) *pxapi.CloudInit {
	if config == nil {
		return nil
	}

	cloudInit := &pxapi.CloudInit{}

	if config.User != "" {
		cloudInit.Username = &config.User
	}

	if config.Password != "" {
		cloudInit.UserPassword = &config.Password
	}

	// SSH keys: for now, we skip this as AuthorizedKey is a complex struct
	// that requires parsing SSH public keys. This can be added later.
	// if len(config.SSHKeys) > 0 { ... }

	if config.Nameserver != "" || config.SearchDomain != "" {
		dns := &pxapi.GuestDNS{}
		if config.Nameserver != "" {
			// Parse nameserver as IP address
			if addr, err := netip.ParseAddr(config.Nameserver); err == nil {
				dns.NameServers = &[]netip.Addr{addr}
			}
		}
		if config.SearchDomain != "" {
			dns.SearchDomain = &config.SearchDomain
		}
		cloudInit.DNS = dns
	}

	if config.UpgradePackages {
		cloudInit.UpgradePackages = &config.UpgradePackages
	}

	// Note: IPConfig (NetworkInterfaces) parsing would need more sophisticated handling
	// For now, we skip it as it requires parsing the string format

	return cloudInit
}
