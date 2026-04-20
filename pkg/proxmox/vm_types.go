package proxmox

import "time"

// CreateVMOptions contains options for creating a new VM
type CreateVMOptions struct {
	// Name is the VM name
	Name string

	// TemplateID is the ID of the template VM to clone from
	TemplateID int

	// TargetNode is the node where the VM will be created
	// If empty, will automatically select a node with available resources
	TargetNode string

	// CPU configuration
	CPU int // Number of CPU cores

	// Memory in MB
	Memory int

	// DiskSize in GB (will resize the cloned disk)
	DiskSize int

	// Pool is the resource pool name (optional)
	Pool string

	// CloudInit configuration (optional)
	CloudInit *CloudInitConfig

	// FullClone creates a full clone instead of a linked clone
	// Full clone is slower but independent of the template
	FullClone bool

	// StartOnBoot enables automatic start when the node boots
	StartOnBoot bool

	// Tags for the VM (optional)
	Tags []string

	// Description of the VM (optional)
	Description string
}

// CloudInitConfig contains cloud-init configuration for a VM
type CloudInitConfig struct {
	// User is the default user account name
	User string

	// Password for the default user (optional, SSH keys are preferred)
	Password string

	// SSHKeys is a list of SSH public keys
	SSHKeys []string

	// IPConfig contains network configuration
	// Format: "ip=dhcp" or "ip=192.168.1.100/24,gw=192.168.1.1"
	IPConfig string

	// Nameserver for DNS
	Nameserver string

	// SearchDomain for DNS
	SearchDomain string

	// UpgradePackages runs package upgrades on first boot
	UpgradePackages bool

	// UserData is custom cloud-init userdata (YAML format)
	// This will be uploaded to Proxmox snippets storage and referenced via cicustom
	// Example: "#cloud-config\npackages:\n  - nginx\n"
	UserData string
}

// VMStatus represents the current status of a VM
type VMStatus string

const (
	VMStatusRunning VMStatus = "running"
	VMStatusStopped VMStatus = "stopped"
	VMStatusPaused  VMStatus = "paused"
	VMStatusUnknown VMStatus = "unknown"
)

// VMListOptions contains filtering options for listing VMs
type VMListOptions struct {
	// Node filters VMs by node name (optional)
	Node string

	// Pool filters VMs by resource pool (optional)
	Pool string

	// Type filters by guest type: "qemu" or "lxc" (optional)
	Type string

	// IncludeStopped includes stopped VMs in the list
	IncludeStopped bool
}

// StopVMOptions contains options for stopping a VM
type StopVMOptions struct {
	// ForceStop sends a stop signal instead of shutdown
	// This is equivalent to pulling the power plug
	ForceStop bool

	// Timeout for graceful shutdown before forcing (in seconds)
	// Only used when ForceStop is false
	// Default: 60 seconds
	Timeout time.Duration
}

// DeleteVMOptions contains options for deleting a VM
type DeleteVMOptions struct {
	// Purge removes the VM from all pools and HA groups
	Purge bool

	// DestroyUnreferencedDisks removes disks that are not referenced by other VMs
	DestroyUnreferencedDisks bool

	// SkipLock allows deletion even if the VM is locked
	SkipLock bool
}

// VMNetworkInterface represents a network interface of a VM
type VMNetworkInterface struct {
	Name        string
	MACAddress  string
	IPAddress   string
	IPV6Address string
}
