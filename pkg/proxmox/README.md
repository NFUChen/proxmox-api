# Proxmox API Client Package

高階的 Proxmox VE API 客戶端封裝，基於 `github.com/Telmate/proxmox-api-go`。

## 目標

提供一個乾淨、型別安全的 API 介面，用於與 Proxmox VE 進行互動，適合用於 Kubernetes operators 或其他 Go 應用程式。

## 當前狀態：Stage 2 Complete ✓

### ✅ 已完成

**Stage 1: 基礎層**
1. ✓ Client 初始化與認證
2. ✓ 基礎型別定義
3. ✓ 錯誤處理機制

**Stage 2: VM 操作**
1. ✓ VM 建立（從 template clone）
2. ✓ VM 刪除
3. ✓ VM 啟動/停止
4. ✓ VM 查詢（單一和列表）
5. ✓ Cloud-init 基礎支援
6. ✓ 非同步任務等待

### 📋 可選的後續功能

- Stage 3: 節點管理與進階功能
  - 智慧節點選擇
  - VM 遷移
  - Snapshot 管理
  - 完整的 Cloud-init（SSH keys, 網路配置）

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
    "log"
    "time"

    "github.com/Telmate/terraform-provider-proxmox/v2/pkg/proxmox"
)

func main() {
    // 建立客戶端配置
    config := proxmox.ClientConfig{
        APIUrl:                "https://your-proxmox:8006/api2/json",
        TokenID:               "user@pam!token-name",
        TokenSecret:           "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
        InsecureSkipTLSVerify: true, // 生產環境建議使用有效憑證
        Timeout:               30 * time.Second,
    }

    // 建立客戶端
    client, err := proxmox.NewClient(config)
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()

    // 測試連線
    if err := client.Ping(ctx); err != nil {
        log.Fatal(err)
    }

    // 取得版本
    version, err := client.GetVersion(ctx)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Proxmox VE version: %s\n", version)
}
```

## API 文件

### VM 操作

#### `CreateVMFromTemplate(ctx, options) (*VmContext, error)`

從模板建立新的 VM。

```go
vm, err := client.CreateVMFromTemplate(ctx, proxmox.CreateVMOptions{
    Name:       "my-vm",
    TemplateID: 100,
    CPU:        4,
    Memory:     4096,
    CloudInit: &proxmox.CloudInitConfig{
        User:       "ubuntu",
        Nameserver: "8.8.8.8",
    },
    FullClone:  true,
    Tags:       []string{"production", "web"},
})
```

#### `DeleteVM(ctx, vmID, options) error`

刪除 VM。

```go
err := client.DeleteVM(ctx, vmID, &proxmox.DeleteVMOptions{
    Purge: true,
    DestroyUnreferencedDisks: true,
})
```

#### `StartVM(ctx, vmID) error`

啟動 VM。

#### `StopVM(ctx, vmID, options) error`

停止 VM。

```go
// 優雅關機
err := client.StopVM(ctx, vmID, nil)

// 強制停止
err := client.StopVM(ctx, vmID, &proxmox.StopVMOptions{
    ForceStop: true,
})
```

#### `GetVM(ctx, vmID) (*VmContext, error)`

取得 VM 詳細資訊。

#### `ListVMs(ctx, options) ([]*VmContext, error)`

列出所有 VM。

```go
vms, err := client.ListVMs(ctx, &proxmox.VMListOptions{
    Node:           "pve-node1",
    IncludeStopped: true,
})
```

### 型別

#### `ClientConfig`

客戶端配置結構。

```go
type ClientConfig struct {
    APIUrl                string        // Proxmox API endpoint
    TokenID               string        // API token ID (e.g., "user@pam!token-name")
    TokenSecret           string        // API token secret
    InsecureSkipTLSVerify bool          // 跳過 TLS 憑證驗證
    Timeout               time.Duration // 預設 timeout（預設 300 秒）
}
```

#### `Client`

主要的 API 客戶端。

**方法**:
- `Ping(ctx) error` - 測試連線
- `GetVersion(ctx) (string, error)` - 取得 Proxmox 版本
- `GetAPIClient() *pxapi.Client` - 取得底層 API 客戶端（進階使用）

#### `NodeContext`

節點資訊結構。

```go
type NodeContext struct {
    Name   NodeName
    Status string
    Online bool
    CPU    float64 // CPU 使用率
    Memory struct {
        Used  uint64
        Total uint64
    }
    Uptime int64
}
```

#### `VmContext`

VM 詳細資訊結構。

```go
type VmContext struct {
    ID        GuestID
    Name      string
    Node      NodeName
    Status    string // "running", "stopped", etc.
    VMType    string // "qemu" or "lxc"
    CPU       int    // 核心數
    Memory    int    // 記憶體 (MB)
    IPAddress string // 需要 guest agent
    Uptime    int64
}
```

### 錯誤處理

Package 定義了以下標準錯誤：

```go
var (
    ErrNotFound     error // 資源未找到
    ErrUnauthorized error // 認證失敗
    ErrTimeout      error // 操作逾時
    ErrTaskFailed   error // Proxmox 任務失敗
)
```

所有 API 錯誤會被包裝在 `APIError` 中，包含操作名稱和底層錯誤：

```go
type APIError struct {
    Operation string // 失敗的操作名稱
    Err       error  // 底層錯誤
}
```

可以使用 `errors.Unwrap()` 或 `errors.Is()` 來檢查底層錯誤。

## 設計原則

1. **清晰的命名**: 不使用縮寫（`client` 而非 `c`）
2. **型別安全**: 使用明確的型別而非 `map[string]interface{}`
3. **Context 優先**: 所有操作都支援 context
4. **錯誤透明**: 錯誤訊息清楚且可追蹤
5. **簡單優先**: 只封裝必要的功能

## 範例

完整的範例程式請參考 `examples/client_test/`。

## License

與主專案相同的授權。
