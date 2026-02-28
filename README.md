# reboot

一个轻量级的重启系统库.

## 特性

- 🎯 支持跨平台：适配 Linux/macOS/Windows 系统重启逻辑
- 📝 错误清晰：权限不足/不支持平台时返回清晰的提示信息
- ✅ 单元测试：覆盖核心逻辑,测试轻松结果可见
- 📦 开发者友好：使用简单,统一使用`Reboot()`函数,调用方无需关心底层系统差异

## 安装

```sh
go get github.com/taadis/reboot
```

### 版本要求

- Go 1.11+

## 快速使用

```go
package main

import (
	"log/slog"
	"os"

	"github.com/taadis/reboot"
)

func main() {
	// 执行重启
	err := reboot.Reboot()
    if err != nil {
		slog.Error("重启失败", "error", err)
		os.Exit(1)
	}
}
```

> ⚠️ 注意：普通用户执行重启会返回权限不足错误，库不会自动提升权限（需调用方处理或使用超管用户执行）。

## API 文档

### 1. `IsSupported() bool`
判断本库是否实现了当前操作系统的重启功能（平台本身可能支持重启，但库未实现）。
- 返回 `true`：库支持当前平台
- 返回 `false`：库未实现当前平台的重启逻辑

### 4. `Reboot() error`
执行系统重启操作（需权限）：
- 成功：返回 `nil`（系统会立即重启，代码不会执行到后续逻辑）
- 失败：返回清晰的错误信息（权限不足/命令执行失败/不支持平台）

## 单元测试

```sh
# 执行所有测试（真实重启,普通用户执行会因权限不足执行失败,超管用户执行会真实重启）
go test -v ./

# 仅测试指定平台（模拟）
GOOS=linux go test -v ./
GOOS=windows go test -v ./
GOOS=darwin go test -v ./
```

## 实现原理

| 系统       | 底层命令                | 核心逻辑                          |
|------------|-------------------------|----------------------------- --|
| macOS      | `shutdown -r now`       | 调用系统命令，需root权限          |
| Linux      | `shutdown -r now`       | 调用系统命令，需root权限          |
| Windows    | `shutdown /r /t 0`      | `/r`=重启，`/t 0`=立即执行       |

库通过 Go 构建约束（`//go:build`）自动加载对应操作系统的实现代码，编译后二进制仅包含当前操作系统代码逻辑,体积更小更快,Go项目使用更方便。
