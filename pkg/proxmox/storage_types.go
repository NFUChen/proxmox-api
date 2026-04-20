package proxmox

// StorageContext contains information about a Proxmox storage
type StorageContext struct {
	Name    string
	Type    string // "dir", "lvm", "zfs", "nfs", etc.
	Node    NodeName
	Enabled bool
	Active  bool
	Shared  bool

	// Capacity information
	Total uint64  // Total storage space in bytes
	Used  uint64  // Used storage space in bytes
	Free  uint64  // Free storage space in bytes
	Usage float64 // Usage percentage (0.0 to 1.0)

	// Content types supported by this storage
	Content []string // e.g., ["images", "iso", "vztmpl", "backup"]
}

// StorageStatus contains detailed status of a storage
type StorageStatus struct {
	StorageContext

	// Additional status information
	Available bool
	Path      string // Mount path for directory-based storage
}
