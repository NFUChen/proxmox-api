# Proxmox VM Operations Example

This example demonstrates VM lifecycle management operations using the Proxmox API client.

## Features Demonstrated

1. **List VMs** - List all VMs across the cluster
2. **Get VM Details** - Retrieve detailed information about a specific VM
3. **Create VM** - Create a new VM by cloning from a template
4. **Start/Stop VM** - Control VM power state
5. **Delete VM** - Remove a VM

## Prerequisites

- A Proxmox VE server
- An API token with appropriate permissions:
  - `VM.Allocate` - Create VMs
  - `VM.Audit` - View VMs
  - `VM.Clone` - Clone templates
  - `VM.Config.*` - Configure VMs
  - `VM.PowerMgmt` - Start/stop VMs
  - `Datastore.AllocateSpace` - Allocate disk space
- A VM template for cloning (optional, for create operation)

## Running the Example

### Basic Usage (List VMs only)

```bash
export PROXMOX_API_URL="https://your-proxmox:8006/api2/json"
export PROXMOX_TOKEN_ID="user@pam!token-name"
export PROXMOX_TOKEN_SECRET="xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"

go run main.go
```

### Advanced Usage (Create/Delete VMs)

1. Create a VM template in Proxmox (or note an existing template ID)
2. Uncomment the VM creation code in `main.go`
3. Set the template ID:

```bash
export TEMPLATE_ID="100"  # Your template VM ID
go run main.go
```

**⚠️ Warning**: The example will create, start, stop, and delete a VM. Make sure you understand what it does before running!

## Expected Output

```
=== Listing all VMs ===
Found 3 VMs:
  ID: 100, Name: template-ubuntu-22.04, Status: stopped, Node: pve-node1
  ID: 101, Name: test-vm, Status: running, Node: pve-node1
  ID: 102, Name: prod-vm, Status: running, Node: pve-node2

=== Getting VM details ===
VM 100 (template-ubuntu-22.04):
  Status: stopped
  Node: pve-node1
  CPU: 2 cores
  Memory: 2048 MB

Done!
```

## Code Examples

### Create a VM from Template

```go
vm, err := client.CreateVMFromTemplate(ctx, proxmox.CreateVMOptions{
    Name:       "my-new-vm",
    TemplateID: 100,           // Template to clone from
    CPU:        4,             // Number of cores
    Memory:     4096,          // Memory in MB
    Pool:       "production",  // Resource pool (optional)
    CloudInit: &proxmox.CloudInitConfig{
        User:         "ubuntu",
        Nameserver:   "8.8.8.8",
        SearchDomain: "example.com",
    },
    FullClone:   true,  // true = full clone, false = linked clone
    StartOnBoot: true,  // Auto-start on node boot
    Tags:        []string{"production", "web"},
    Description: "Production web server",
})
```

### List VMs with Filters

```go
// List only running VMs on a specific node
vms, err := client.ListVMs(ctx, &proxmox.VMListOptions{
    Node:           "pve-node1",
    IncludeStopped: false,  // Only running VMs
})

// List all VMs in a resource pool
vms, err := client.ListVMs(ctx, &proxmox.VMListOptions{
    Pool:           "production",
    IncludeStopped: true,
})
```

### Control VM Power State

```go
// Start a VM
err := client.StartVM(ctx, vmID)

// Graceful shutdown
err := client.StopVM(ctx, vmID, nil)

// Force stop (equivalent to pulling the power plug)
err := client.StopVM(ctx, vmID, &proxmox.StopVMOptions{
    ForceStop: true,
})
```

### Delete a VM

```go
// Simple delete
err := client.DeleteVM(ctx, vmID, nil)

// Delete with options
err := client.DeleteVM(ctx, vmID, &proxmox.DeleteVMOptions{
    Purge:                    true,  // Remove from all pools/HA groups
    DestroyUnreferencedDisks: true,  // Delete orphaned disks
})
```

## Troubleshooting

### "Failed to create VM: VM created but configuration update failed"

This means the VM was cloned successfully, but updating its configuration (CPU, memory, cloud-init) failed. The VM still exists and can be configured manually.

### "Failed to get IP address"

IP address retrieval requires:
1. QEMU Guest Agent installed in the VM
2. The VM to be running
3. Network configuration to be complete

The example will not show an IP address for stopped VMs or VMs without guest agent.

### Permission Errors

Make sure your API token has all required permissions. You can check permissions in Proxmox UI:
Datacenter → Permissions → API Tokens → [Your Token]

## Notes

- **Linked vs Full Clone**: Linked clones are faster and use less space but depend on the template. Full clones are independent but take longer to create.
- **Cloud-init**: Only works if the template has cloud-init configured
- **Async Operations**: VM creation and deletion are async operations - the client automatically waits for them to complete
- **Error Handling**: All operations return detailed errors that can be unwrapped to get the underlying cause
