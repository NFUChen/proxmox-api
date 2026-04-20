# Proxmox API Client for Go

高階的 Proxmox VE API 客戶端，從 [terraform-provider-proxmox](https://github.com/Telmate/terraform-provider-proxmox) 萃取並重構。

## 專案目標

提供一個乾淨、型別安全、易於使用的 Go API client，專為 **Kubernetes operators** 和其他自動化工具設計。

## 特性

### ✅ 已完成功能

#### Stage 1: 基礎層
- ✅ API Token 認證
- ✅ 連線測試與版本查詢
- ✅ 完整的錯誤處理
- ✅ Context 支援

#### Stage 2: VM 生命週期管理
- ✅ 從 template 建立 VM (clone)
- ✅ 刪除 VM
- ✅ 啟動/停止 VM
- ✅ 查詢 VM（單一和列表）
- ✅ Cloud-init 基礎支援
- ✅ 自動處理非同步操作

#### Stage 3: 智慧調度與監控
- ✅ **智慧節點選擇** - 基於資源使用率自動選擇最佳節點
- ✅ 節點資源監控 (CPU, Memory, Disk)
- ✅ VM 資源監控 (CPU, Memory, Disk I/O, Network I/O)
- ✅ 儲存管理 (列出、檢查空間)
- ✅ Template 管理 (列出、驗證、轉換)

## 快速開始

### 安裝

```bash
go get github.com/Telmate/terraform-provider-proxmox/v2/pkg/proxmox
```

### 基本使用

```go
package main

import (
    "context"
    "fmt"
    "time"

    "github.com/Telmate/terraform-provider-proxmox/v2/pkg/proxmox"
)

func main() {
    // 建立客戶端
    client, _ := proxmox.NewClient(proxmox.ClientConfig{
        APIUrl:                "https://your-proxmox:8006/api2/json",
        TokenID:               "user@pam!token-name",
        TokenSecret:           "your-secret",
        InsecureSkipTLSVerify: true,
        Timeout:               30 * time.Second,
    })

    ctx := context.Background()

    // 智慧選擇最佳節點
    node, _ := client.SelectBestNode(ctx, proxmox.VMRequirements{
        CPU:    4,
        Memory: 4096,
        Disk:   100,
    })

    // 建立 VM
    vm, _ := client.CreateVMFromTemplate(ctx, proxmox.CreateVMOptions{
        Name:       "my-vm",
        TemplateID: 100,
        TargetNode: node,
        CPU:        4,
        Memory:     4096,
    })

    // 啟動 VM
    client.StartVM(ctx, int(vm.ID))

    fmt.Printf("Created and started VM: %s (ID: %d)\n", vm.Name, vm.ID)
}
```

## API 文件

### 認證與連線

```go
client, err := proxmox.NewClient(proxmox.ClientConfig{...})
err = client.Ping(ctx)
version, err := client.GetVersion(ctx)
```

### VM 操作

```go
// 建立 VM
vm, err := client.CreateVMFromTemplate(ctx, options)

// 控制 VM
client.StartVM(ctx, vmID)
client.StopVM(ctx, vmID, options)
client.DeleteVM(ctx, vmID, options)

// 查詢 VM
vm, err := client.GetVM(ctx, vmID)
vms, err := client.ListVMs(ctx, options)
metrics, err := client.GetVMMetrics(ctx, vmID)
```

### 節點管理

```go
// 智慧節點選擇
nodeName, err := client.SelectBestNode(ctx, requirements)

// 節點資源狀態
nodes, err := client.GetNodes(ctx)
nodeStatus, err := client.GetNodeStatus(ctx, nodeName)

// 容量檢查
hasCapacity, err := client.CheckNodeCapacity(ctx, nodeName, requirements)
```

### 儲存管理

```go
storages, err := client.GetStorages(ctx, nodeName)
status, err := client.GetStorageStatus(ctx, nodeName, storageName)
hasSpace, err := client.CheckStorageSpace(ctx, nodeName, storageName, requiredBytes)
```

### Template 管理

```go
templates, err := client.ListTemplates(ctx)
exists, err := client.TemplateExists(ctx, templateID)
err = client.ConvertToTemplate(ctx, vmID)
```

## 範例

查看 `examples/` 目錄中的完整範例：

- `examples/client_test/` - 基本連線測試
- `examples/vm_operations/` - VM 生命週期管理
- `examples/node_selection/` - 智慧節點選擇與監控

## 文件

- [PROXMOX_API_EXTRACTION_PLAN.md](PROXMOX_API_EXTRACTION_PLAN.md) - API 萃取計畫
- [STAGE_1_COMPLETE.md](STAGE_1_COMPLETE.md) - Stage 1 完成報告
- [STAGE_2_COMPLETE.md](STAGE_2_COMPLETE.md) - Stage 2 完成報告
- [STAGE_3_COMPLETE.md](STAGE_3_COMPLETE.md) - Stage 3 完成報告
- [pkg/proxmox/README.md](pkg/proxmox/README.md) - API 詳細文件

## 設計原則

1. **清晰的命名** - 不使用縮寫 (`client` 而非 `c`)
2. **型別安全** - 使用明確的型別而非 `map[string]interface{}`
3. **Context 優先** - 所有操作都支援 context
4. **錯誤透明** - 錯誤訊息清楚且可追蹤
5. **簡單優先** - 只封裝必要的功能

## K8s Operator 整合

這個 client 專為 Kubernetes operators 設計：

```go
func (r *NodeReconciler) Reconcile(ctx context.Context, req ctrl.Request) {
    // 智慧選擇節點
    node, _ := r.ProxmoxClient.SelectBestNode(ctx, proxmox.VMRequirements{
        CPU: 4, Memory: 8192, Disk: 100,
    })

    // 建立 VM
    vm, _ := r.ProxmoxClient.CreateVMFromTemplate(ctx, proxmox.CreateVMOptions{
        Name:       "k8s-node-" + uuid.New().String(),
        TargetNode: node,
        ...
    })

    // 監控 VM
    metrics, _ := r.ProxmoxClient.GetVMMetrics(ctx, int(vm.ID))
}
```

## 授權

與原專案相同的授權條款。詳見 [LICENSE](LICENSE)。

## 致謝

本專案基於 [Telmate/terraform-provider-proxmox](https://github.com/Telmate/terraform-provider-proxmox) 萃取和重構，感謝原作者的貢獻。
