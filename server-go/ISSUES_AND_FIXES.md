# Godot MCP Pro Go 版本 — 问题清单与修复清单

本文档记录项目当前的所有已知问题、已完成的修复、以及待修复事项。

---

## 一、已完成修复 ✅

### 1. Node.js → Go 迁移修复

| 修复项 | 影响范围 | 状态 |
|--------|---------|------|
| 172 个工具与 Godot handler 名称对齐 | 全部 Go tools 文件 | ✅ 完成 |
| ~20 个严重参数不匹配 (P0) | scene3d, physics, animationtree, particle, inputmap 等 | ✅ 完成 |
| ~15 个参数重命名 (P1) | animation, tilemap, shader, audio, export, test 等 | ✅ 完成 |
| 新增 `record_frames` handler | `addons/godot_mcp/commands/runtime_commands.gd` | ✅ 完成 |
| Go handler 数量从 171 → 172 | 对齐 Node.js 版本 | ✅ 完成 |

#### 已修复的 18 个 Go 文件详情

| # | 文件 | 主要修复内容 |
|---|------|-------------|
| 1 | `tools/scene3d.go` | `add_mesh_instance` 参数重写，`setup_lighting/environment/camera_3d/gridmap/material_3d` 补全 |
| 2 | `tools/physics.go` | `setup_physics_body` 改为 CharacterBody 参数，`setup_collision` 展开具体尺寸，`set_physics_layers` 字段重命名 |
| 3 | `tools/animationtree.go` | `add_state_machine_state` 字段重命名，`add_state_machine_transition` 添加 advance_mode/xfade_time 等 |
| 4 | `tools/animation.go` | `anim_name`→`name/animation`，`track_idx`→`track_index`，`loop`→`loop_mode` |
| 5 | `tools/particle.go` | `set_particle_material` 从 properties 字典展开为 20+ 独立参数 |
| 6 | `tools/theme.go` | `set_theme_stylebox` 从 properties 字典展开，添加 default_font_size/theme_type |
| 7 | `tools/navigation.go` | `setup_navigation_region/agent` 改为完整参数，layer_bits→layers |
| 8 | `tools/script.go` | 添加 `search/replace/regex/insert_at_line` 参数 |
| 9 | `tools/shader.go` | `template`→`content`，`type`→`shader_type` |
| 10 | `tools/tilemap.go` | `coords`→`x/y`，`rect`→`x1/x2/y1/y2` |
| 11 | `tools/audio.go` | 添加 `type/stream/max_distance/attenuation` 等参数 |
| 12 | `tools/inputmap.go` | `set_input_action` 从具体参数改为 `events` 数组 + `deadzone` |
| 13 | `tools/export.go` | `preset`→`preset_name/preset_index`，添加 `debug` |
| 14 | `tools/test.go` | `scenario`→`scene_path`，添加 `steps/operator/clear` |
| 15 | `tools/editor.go` | `set_editor_camera` `x/y/z`→`position/rotation_degrees/look_at/fov` |
| 16 | `tools/resource.go` | 添加 `overwrite/properties/max_size` |
| 17 | `tools/batch.go` | `batch_get_properties` 修正参数结构 |
| 18 | `tools/project.go` | `list_scripts` 添加 `path/recursive` |

---

## 二、当前问题清单 🔧

### P0 — 功能缺失（影响使用）

| # | 问题 | 位置 | 描述 | 建议修复方案 |
|---|------|------|------|-------------|
| 1 | **HTTP Streamable 传输不完整** | `main.go:155-176` | 当前仅实现基础 POST `/mcp`，缺少 SSE 流式响应、session ID 管理、MCP Streamable HTTP 规范要求的完整特性 | 参考 [MCP Streamable HTTP 规范](https://spec.modelcontextprotocol.io/specification/2025-03-26/basic/transports/#streamable-http)，实现：① POST 请求返回 JSON 或 SSE 流 ② GET 建立 SSE 连接 ③ DELETE 终止 session ④ Mcp-Session-Id 头管理 |
| 2 | **check-update 是占位符** | `tools/setup.go:28-29` | 仅打印 `Current version: 1.13.1`，无实际版本检查逻辑 | 调用 GitHub Releases API (`https://api.github.com/repos/laishilong783-cmyk/Godot-mcp-pro/releases/latest`)，比较 tag_name 与当前版本，提示用户更新 |
| 3 | **setup install 路径问题** | `tools/setup.go:46-58` | `cmdInstall()` 在 exe 所在目录执行 `go build`，但如果 exe 被移动到其他目录，会找不到 `go.mod` | ① 检测 `go.mod` 是否存在，不存在时提示用户先 `cd` 到 server-go 目录 ② 或记录源码路径到配置文件 |

### P1 — 稳定性/健壮性（可能导致故障）

| # | 问题 | 位置 | 描述 | 建议修复方案 |
|---|------|------|------|-------------|
| 4 | **自定义 WebSocket 缺少分帧处理** | `godot/websocket.go:79` | 注释明确写了 `"ignore continuation frames for simplicity"`，意味着 >125KB 的 JSON 消息（如大型场景树）可能被截断或丢失 | 方案 A：实现 continuation frame 组装逻辑（累加 payload 直到 FIN=1）<br>方案 B：迁移到 `gorilla/websocket`（推荐，当网络可用时） |
| 5 | **自定义 WebSocket 缺少 mask 处理** | `godot/websocket.go:172-196` | 服务器发送的帧没有 masking（RFC 6455 要求客户端→服务器 mask，服务器→客户端不 mask，所以当前对 Godot→Server 是正确的，但如果将来有浏览器客户端连接则会出问题） | 当前对 Godot 场景无影响，标记为低优先级 |
| 6 | **HTTP transport 无连接状态检查** | `main.go:155-176` | HTTP 模式下没有检查 Godot WebSocket 是否已连接，可能导致 500 错误 | 在 `/mcp` handler 中增加 Godot 连接状态检查，未连接时返回友好错误 |
| 7 | **缺少请求超时控制** | `godot/connection.go` | `SendCommand` 有 30s 超时，但 WebSocket 读写没有设置超时 | 在 `WsConn` 的 `readFrame` 和 `writeFrame` 中增加 `SetReadDeadline`/`SetWriteDeadline` |

### P2 — 功能改进（不影响现有功能）

| # | 问题 | 位置 | 描述 | 建议修复方案 |
|---|------|------|------|-------------|
| 8 | **缺少单元测试** | 整个项目 | 无任何 `*_test.go` 文件，无法 CI 验证 | 至少为以下模块添加测试：<br>① `mcp/server.go` — initialize/tools/list/tools/call 流程<br>② `godot/websocket.go` — frame 编解码<br>③ `tools/common.go` — MinimalToolSet 过滤<br>④ 各工具的参数 schema 验证 |
| 9 | **CLI 仅支持 7 个命令组** | `main.go:183-191` | `isCliGroup` hardcode 了 project/scene/node/script/editor/input/runtime，缺少 animation/particle/shader 等组 | 扩展 `isCliGroup` 列表，或从 `cli/cli.go` 动态读取 |
| 10 | **setup configure 硬编码候选列表** | `tools/setup.go:84-95` | 仅检测 Claude Code、Cursor、Windsurf、Claude Desktop 的配置文件 | 增加 Cline、Roo Code、VS Code、GitHub Copilot CLI 的配置路径 |
| 11 | **WebSocket 端口扫描缺少重试** | `godot/connection.go` | 如果 6505-6509 全被占用，直接报错 | 增加更多端口范围或让用户通过环境变量指定端口 |
| 12 | **可选参数缺失** | 多个工具 | MIGRATION_FIXES.md 中记录的 11 个轻微差异 | 逐步在 Go 端补全可选参数，确保与 Node.js 版本 100% 一致 |

---

## 三、修复优先级与建议顺序

```
Phase 1 (立即修复，影响核心功能)
├── P0-1: HTTP Streamable 传输 — 如果有使用 HTTP 模式的客户端
├── P0-2: check-update — 添加 GitHub API 调用，约 20 行代码
└── P0-3: setup install 路径检测 — 增加 go.mod 存在性检查

Phase 2 (近期修复，影响稳定性)
├── P1-4: WebSocket 分帧处理 或 迁移 gorilla/websocket
├── P1-6: HTTP 模式连接状态检查
└── P1-7: WebSocket 读写超时控制

Phase 3 (中期改进)
├── P2-8: 添加核心模块单元测试
├── P2-9: CLI 命令组扩展
├── P2-10: setup configure 增加更多客户端
└── P2-12: 补全可选参数差异
```

---

## 四、快速修复指南

### 修复 P0-2: check-update（约 20 行代码）

在 `tools/setup.go` 的 `check-update` case 中替换为：

```go
case "check-update":
    current := "1.13.1"
    resp, err := http.Get("https://api.github.com/repos/laishilong783-cmyk/Godot-mcp-pro/releases/latest")
    if err != nil {
        fmt.Fprintf(os.Stderr, "Failed to check: %v\n", err)
        os.Exit(1)
    }
    defer resp.Body.Close()
    var release struct { TagName string `json:"tag_name"` }
    if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
        fmt.Fprintf(os.Stderr, "Failed to parse: %v\n", err)
        os.Exit(1)
    }
    fmt.Printf("Current: %s\nLatest: %s\n", current, release.TagName)
    if release.TagName != "" && release.TagName != "v"+current {
        fmt.Println("Update available!")
    } else {
        fmt.Println("Up to date.")
    }
```

### 修复 P0-3: setup install 路径检测（约 5 行代码）

在 `cmdInstall()` 开头添加：

```go
func cmdInstall() {
    dir := getExeDir()
    if _, err := os.Stat(filepath.Join(dir, "go.mod")); os.IsNotExist(err) {
        fmt.Fprintln(os.Stderr, "go.mod not found. Please run from the server-go directory.")
        os.Exit(1)
    }
    // ... existing code
}
```

---

## 五、验证状态

| 检查项 | 状态 |
|--------|------|
| `go build ./...` 编译通过 | ✅ |
| `initialize` 响应格式正确 | ✅ |
| `tools/list` 返回 172 个工具 | ✅ |
| Godot handler 名称与 Go 工具对齐 | ✅ 172/172 |
| 严重参数不匹配 | ✅ 0 个 |
| 运行时截图功能 | ✅ `capture_frames` + `record_frames` |
