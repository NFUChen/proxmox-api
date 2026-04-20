package proxmox

// NodeName represents a Proxmox node name
type NodeName string

// GuestID represents a VM or container ID
type GuestID int

// NodeContext contains information about a Proxmox node
type NodeContext struct {
	Name   NodeName
	Status string
	Online bool
	CPU    float64 // CPU usage percentage
	Memory struct {
		Used  uint64
		Total uint64
	}
	Uptime int64
}

// VMRef is a reference to a VM or container
type VMRef struct {
	ID     GuestID
	Node   NodeName
	VMType string // "qemu" or "lxc"
}

// VMContext contains detailed information about a VM
type VMContext struct {
	ID     GuestID
	Name   string
	Node   NodeName
	Status string // "running", "stopped", etc.
	VMType string // "qemu" or "lxc"

	// Resource allocation
	CPU    int // Number of cores
	Memory int // Memory in MB

	// Runtime information (only available when running with guest agent)
	IPAddress string
	Uptime    int64
}
