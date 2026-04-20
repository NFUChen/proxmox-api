# Creating Proxmox VMs with Custom Userdata (AWS EC2-style)

This example demonstrates how to create Proxmox VMs by directly passing in userdata scripts, just like AWS EC2.

## 🎯 Features

- ✅ **Direct Pass-in Userdata** - Similar to AWS EC2, no manual file upload needed
- ✅ **Auto-upload to Snippets** - SDK handles file upload automatically
- ✅ **Base64 Safe Transfer** - Avoid special character issues
- ✅ **Auto Cleanup** - Optional cleanup of userdata files when deleting VMs

## 📋 Prerequisites

### 1. SSH Authentication Setup

The SDK uploads userdata to Proxmox via SSH, supporting multiple authentication methods:

#### Method A: Using SSH Agent (Recommended)
```bash
# Start SSH agent
eval $(ssh-agent)
ssh-add ~/.ssh/id_rsa

# Copy public key to Proxmox host
ssh-copy-id root@<proxmox-host>

# Test SSH connection
ssh root@<proxmox-host> "echo 'SSH works!'"
```

#### Method B: Specify SSH Private Key
```go
client, _ := proxmox.NewClient(proxmox.ClientConfig{
    ProxmoxHost:       "192.168.1.100",
    SSHPrivateKeyPath: "/home/user/.ssh/proxmox_key", // Specify key path
})
```

#### Method C: Use Default SSH Key
```go
// If SSHPrivateKeyPath is not specified, will automatically use:
// 1. SSH agent (if available)
// 2. ~/.ssh/id_rsa (default location)
client, _ := proxmox.NewClient(proxmox.ClientConfig{
    ProxmoxHost: "192.168.1.100",
})
```

### 2. Environment Variables

```bash
export PROXMOX_API_URL="https://your-proxmox:8006/api2/json"
export PROXMOX_TOKEN_ID="root@pam!your-token"
export PROXMOX_TOKEN_SECRET="your-secret"
export PROXMOX_HOST="your-proxmox-hostname-or-ip"  # For SSH connection

# Optional: Specify SSH private key path
export PROXMOX_SSH_KEY="/path/to/private/key"
```

### 3. Proxmox Template

You need a VM template with cloud-init configured:

```bash
# Create Ubuntu cloud-init template on Proxmox
# https://pve.proxmox.com/wiki/Cloud-Init_Support
```

## 🚀 Usage

### Basic Usage

```go
package main

import (
    "context"
    "github.com/Telmate/terraform-provider-proxmox/v2/pkg/proxmox"
)

func main() {
    client, _ := proxmox.NewClient(proxmox.ClientConfig{
        APIUrl:      "https://proxmox.example.com:8006/api2/json",
        TokenID:     "root@pam!token",
        TokenSecret: "secret",

        // SSH configuration (for userdata upload)
        ProxmoxHost:       "proxmox.example.com",  // 🔑 Must set!
        SSHUser:           "root",                 // Optional, default "root"
        SSHPort:           22,                     // Optional, default 22
        SSHPrivateKeyPath: "/path/to/key",         // Optional, if not set uses SSH agent or default key
    })

    // Define userdata (cloud-config YAML)
    userdata := `#cloud-config
package_update: true
packages:
  - nginx
runcmd:
  - systemctl start nginx
`

    // Create VM - directly pass in userdata!
    vm, _ := client.CreateVMFromTemplate(context.Background(), proxmox.CreateVMOptions{
        Name:       "web-server",
        TemplateID: 100,
        CloudInit: &proxmox.CloudInitConfig{
            User:     "ubuntu",
            UserData: userdata,  // 🎯 Just like AWS EC2!
        },
    })
}
```

## 📝 Userdata Examples

### Example 1: Install Web Server

```yaml
#cloud-config
hostname: web-server-01

package_update: true
packages:
  - nginx
  - curl

runcmd:
  - systemctl enable nginx
  - systemctl start nginx
  - echo "<h1>Hello from Proxmox!</h1>" > /var/www/html/index.html
```

### Example 2: Configure Firewall

```yaml
#cloud-config
runcmd:
  - ufw allow 22/tcp
  - ufw allow 80/tcp
  - ufw allow 443/tcp
  - ufw --force enable
```

### Example 3: Create User

```yaml
#cloud-config
users:
  - name: deploy
    sudo: ALL=(ALL) NOPASSWD:ALL
    shell: /bin/bash
    ssh_authorized_keys:
      - ssh-rsa AAAAB3NzaC1yc2E...
```

### Example 4: Run Custom Script

```yaml
#cloud-config
write_files:
  - path: /root/setup.sh
    permissions: '0755'
    content: |
      #!/bin/bash
      echo "Setting up application..."
      apt-get update
      apt-get install -y docker.io
      docker run -d -p 80:80 nginx

runcmd:
  - /root/setup.sh
```

## 🔄 Comparison with Terraform

### Terraform Way (Old)

```hcl
# Two steps required:
# 1. Manually upload userdata
resource "null_resource" "upload_userdata" {
  provisioner "local-exec" {
    command = "ssh root@proxmox ..."
  }
}

# 2. Create VM
resource "proxmox_vm_qemu" "vm" {
  cicustom = "user=local:snippets/userdata.yml"
  depends_on = [null_resource.upload_userdata]
}
```

### Go SDK Way (New) ✨

```go
// Done in one step!
vm, _ := client.CreateVMFromTemplate(ctx, proxmox.CreateVMOptions{
    CloudInit: &proxmox.CloudInitConfig{
        UserData: userDataContent,  // Direct pass-in!
    },
})
```

## 🔍 How It Works

1. **Upload Userdata** - SDK uploads file to `/var/lib/vz/snippets/` via SSH
2. **Base64 Encoding** - Safe transfer, avoiding special character issues
3. **Set cicustom** - Automatically sets `cicustom="user=local:snippets/vm-XXX-userdata.yml"`
4. **VM Creation** - Proxmox executes userdata on first VM boot

## 📁 File Location

Userdata files are uploaded to:

```
Proxmox host: /var/lib/vz/snippets/vm-<vmid>-userdata.yml
Proxmox path: local:snippets/vm-<vmid>-userdata.yml
```

## 🧹 Cleanup

The SDK currently doesn't automatically delete userdata files. To clean up:

```go
// Manually delete snippet
err := client.DeleteSnippet(ctx, "pve", "vm-100-userdata.yml")
```

Or directly on Proxmox host:

```bash
ssh root@proxmox "rm /var/lib/vz/snippets/vm-100-userdata.yml"
```

## 🐛 Common Issues

### 1. SSH Connection Failed

```
Error: SSH command failed: Host key verification failed
```

**Solution:**
```bash
# Solution A: Use SSH agent
ssh-add ~/.ssh/id_rsa

# Solution B: Specify private key
client, _ := proxmox.NewClient(proxmox.ClientConfig{
    SSHPrivateKeyPath: "/path/to/your/key",
})

# Solution C: Ensure public key is copied to Proxmox
ssh-copy-id root@<proxmox-host>
```

### 2. Userdata Not Executing

**Possible Causes:**
- Template doesn't have cloud-init installed
- Userdata format error (must start with `#cloud-config`)

**Check:**
```bash
# SSH to VM and check cloud-init logs
ssh ubuntu@<vm-ip> "sudo cat /var/log/cloud-init.log"
```

### 3. Permission Issues

```
Error: failed to upload snippet: Permission denied
```

**Solution:**
```bash
# Ensure snippets directory exists with correct permissions
ssh root@proxmox "mkdir -p /var/lib/vz/snippets && chmod 755 /var/lib/vz/snippets"
```

## 📚 References

- [Proxmox Cloud-Init Documentation](https://pve.proxmox.com/wiki/Cloud-Init_Support)
- [Cloud-Config Examples](https://cloudinit.readthedocs.io/en/latest/topics/examples.html)
- [AWS EC2 UserData Comparison](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/user-data.html)
