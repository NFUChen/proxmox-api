package proxmox

// NodeStatus contains detailed status information about a Proxmox node
type NodeStatus struct {
	Name   NodeName
	Online bool
	Status string

	// Resource information
	CPU    NodeCPUContext
	Memory NodeMemoryContext
	Swap   NodeMemoryContext
	Disk   NodeDiskInfo

	// System information
	Uptime         int64
	LoadAverage    []float64 // 1min, 5min, 15min
	KernelVersion  string
	ProxmoxVersion string
}

// NodeCPUContext contains CPU information for a node
type NodeCPUContext struct {
	Cores   int     // Total CPU cores
	Sockets int     // CPU sockets
	Used    float64 // CPU usage (0.0 to 1.0)
	Model   string  // CPU model name
}

// NodeMemoryContext contains memory information
type NodeMemoryContext struct {
	Total uint64  // Total memory in bytes
	Used  uint64  // Used memory in bytes
	Free  uint64  // Free memory in bytes
	Usage float64 // Usage percentage (0.0 to 1.0)
}

// NodeDiskInfo contains disk information for a node
type NodeDiskInfo struct {
	Total uint64  // Total disk space in bytes
	Used  uint64  // Used disk space in bytes
	Free  uint64  // Free disk space in bytes
	Usage float64 // Usage percentage (0.0 to 1.0)
}

// VMRequirements specifies resource requirements for a VM
type VMRequirements struct {
	CPU    int    // Number of CPU cores required
	Memory uint64 // Memory required in MB
	Disk   uint64 // Disk space required in GB
}

// NodeScore represents a node's suitability score for VM placement
type NodeScore struct {
	NodeName  NodeName
	Score     float64 // Higher is better (0.0 to 1.0)
	Available bool    // Whether node has enough resources
	Reason    string  // Reason if not available
}

// VMMetrics contains resource usage metrics for a VM
type VMMetrics struct {
	VMID    GuestID
	CPU     VMCPUMetrics
	Memory  VMMemoryMetrics
	Disk    VMDiskMetrics
	Network VMNetworkMetrics
}

// VMCPUMetrics contains CPU metrics for a VM
type VMCPUMetrics struct {
	Usage float64 // CPU usage (0.0 to 1.0)
	Cores int     // Allocated cores
}

// VMMemoryMetrics contains memory metrics for a VM
type VMMemoryMetrics struct {
	Total uint64  // Allocated memory in bytes
	Used  uint64  // Used memory in bytes
	Free  uint64  // Free memory in bytes
	Usage float64 // Usage percentage (0.0 to 1.0)
}

// VMDiskMetrics contains disk metrics for a VM
type VMDiskMetrics struct {
	Read  uint64 // Bytes read
	Write uint64 // Bytes written
}

// VMNetworkMetrics contains network metrics for a VM
type VMNetworkMetrics struct {
	In  uint64 // Bytes received
	Out uint64 // Bytes sent
}
