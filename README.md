# Proxmox API Client for Go

A high-level Proxmox VE API client extracted and refactored from [terraform-provider-proxmox](https://github.com/Telmate/terraform-provider-proxmox).

## Project Goals

Provide a clean, type-safe, easy-to-use Go API client designed specifically for **Kubernetes operators** and other automation tools.

## Features

### ✅ Completed Features
- ✅ API Token Authentication
- ✅ Connection Testing & Version Query
- ✅ Comprehensive Error Handling
- ✅ Context Support
- ✅ Create VM from template (clone)
- ✅ Delete VM
- ✅ Start/Stop VM
- ✅ Query VM (single and list)
- ✅ Basic Cloud-init Support
- ✅ **Custom Userdata Support** - Pass-in userdata like AWS EC2 (auto-upload to snippets)
- ✅ Automatic Async Operation Handling
- ✅ **Smart Node Selection** - Automatically select optimal node based on resource usage
- ✅ Node Resource Monitoring (CPU, Memory, Disk)
- ✅ VM Resource Monitoring (CPU, Memory, Disk I/O, Network I/O)
- ✅ Storage Management (List, Check Space)
- ✅ Template Management (List, Verify, Convert)

## Quick Start

### Installation

```bash
go get github.com/Telmate/terraform-provider-proxmox/v2/pkg/proxmox
```

### Basic Usage

```go
package main

import (
    "context"
    "fmt"
    "time"

    "github.com/Telmate/terraform-provider-proxmox/v2/pkg/proxmox"
)

func main() {
    // Create client
    client, _ := proxmox.NewClient(proxmox.ClientConfig{
        APIUrl:                "https://your-proxmox:8006/api2/json",
        TokenID:               "user@pam!token-name",
        TokenSecret:           "your-secret",
        InsecureSkipTLSVerify: true,
        Timeout:               30 * time.Second,
    })

    ctx := context.Background()

    // Smart select best node
    node, _ := client.SelectBestNode(ctx, proxmox.VMRequirements{
        CPU:    4,
        Memory: 4096,
        Disk:   100,
    })

    // Create VM
    vm, _ := client.CreateVMFromTemplate(ctx, proxmox.CreateVMOptions{
        Name:       "my-vm",
        TemplateID: 100,
        TargetNode: node,
        CPU:        4,
        Memory:     4096,
    })

    // Start VM
    client.StartVM(ctx, int(vm.ID))

    fmt.Printf("Created and started VM: %s (ID: %d)\n", vm.Name, vm.ID)
}
```

## API Documentation

### Authentication & Connection

```go
client, err := proxmox.NewClient(proxmox.ClientConfig{...})
err = client.Ping(ctx)
version, err := client.GetVersion(ctx)
```

### VM Operations

```go
// Create VM with custom userdata (AWS EC2-style)
vm, err := client.CreateVMFromTemplate(ctx, proxmox.CreateVMOptions{
    Name:       "web-server",
    TemplateID: 100,
    CloudInit: &proxmox.CloudInitConfig{
        User: "ubuntu",
        UserData: `#cloud-config
package_update: true
packages:
  - nginx
runcmd:
  - systemctl start nginx
`,
    },
})

// Control VM
client.StartVM(ctx, vmID)
client.StopVM(ctx, vmID, options)
client.DeleteVM(ctx, vmID, options)

// Query VM
vm, err := client.GetVM(ctx, vmID)
vms, err := client.ListVMs(ctx, options)
metrics, err := client.GetVMMetrics(ctx, vmID)
```

### Node Management

```go
// Smart node selection
nodeName, err := client.SelectBestNode(ctx, requirements)

// Node resource status
nodes, err := client.GetNodes(ctx)
nodeStatus, err := client.GetNodeStatus(ctx, nodeName)

// Capacity check
hasCapacity, err := client.CheckNodeCapacity(ctx, nodeName, requirements)
```

### Storage Management

```go
storages, err := client.GetStorages(ctx, nodeName)
status, err := client.GetStorageStatus(ctx, nodeName, storageName)
hasSpace, err := client.CheckStorageSpace(ctx, nodeName, storageName, requiredBytes)
```

### Template Management

```go
templates, err := client.ListTemplates(ctx)
exists, err := client.TemplateExists(ctx, templateID)
err = client.ConvertToTemplate(ctx, vmID)
```

## Examples

See complete examples in the `examples/` directory:

- `examples/client_test/` - Basic connection testing
- `examples/vm_operations/` - VM lifecycle management
- `examples/vm_with_userdata/` - **AWS EC2-style userdata** - Pass custom cloud-init scripts
- `examples/node_selection/` - Smart node selection and monitoring

## Documentation

- [PROXMOX_API_EXTRACTION_PLAN.md](PROXMOX_API_EXTRACTION_PLAN.md) - API extraction plan
- [STAGE_1_COMPLETE.md](STAGE_1_COMPLETE.md) - Stage 1 completion report
- [STAGE_2_COMPLETE.md](STAGE_2_COMPLETE.md) - Stage 2 completion report
- [STAGE_3_COMPLETE.md](STAGE_3_COMPLETE.md) - Stage 3 completion report
- [pkg/proxmox/README.md](pkg/proxmox/README.md) - Detailed API documentation

## Design Principles

1. **Clear Naming** - No abbreviations (use `client` not `c`)
2. **Type Safety** - Use explicit types instead of `map[string]interface{}`
3. **Context First** - All operations support context
4. **Transparent Errors** - Clear and traceable error messages
5. **Simplicity First** - Only encapsulate necessary functionality

## K8s Operator Integration

This client is designed specifically for Kubernetes operators:

```go
func (r *NodeReconciler) Reconcile(ctx context.Context, req ctrl.Request) {
    // Smart node selection
    node, _ := r.ProxmoxClient.SelectBestNode(ctx, proxmox.VMRequirements{
        CPU: 4, Memory: 8192, Disk: 100,
    })

    // Create VM
    vm, _ := r.ProxmoxClient.CreateVMFromTemplate(ctx, proxmox.CreateVMOptions{
        Name:       "k8s-node-" + uuid.New().String(),
        TargetNode: node,
        ...
    })

    // Monitor VM
    metrics, _ := r.ProxmoxClient.GetVMMetrics(ctx, int(vm.ID))
}
```

## License

Same license terms as the original project. See [LICENSE](LICENSE) for details.

## Acknowledgments

This project is extracted and refactored from [Telmate/terraform-provider-proxmox](https://github.com/Telmate/terraform-provider-proxmox). Thanks to the original authors for their contributions.
