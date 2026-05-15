# Codex Review Recommendations

本文档记录 Codex 对 Go 版本与 Node 版本一致性的复核结论与修复建议。

## 对比范围

- Go 版本：`E:\godot-mcp-pro\server-go`
- Node 版本：`E:\godot-mcp-pro-go\server`
- Kimi 清单：`E:\godot-mcp-pro\server-go\ISSUES_AND_FIXES.md`

本次不是只看源码正则，而是启动 Node/Go MCP，读取真实 `tools/list` 输出后比对。

## 当前结论

Go 版本已经接近可用，但还不能说与 Node 版本 100% 等价。

已确认一致：

| 模式 | Node 工具数 | Go 工具数 |
|---|---:|---:|
| Full | 172 | 172 |
| Lite | 81 | 81 |
| Minimal | 35 | 35 |
| 3D | 100 | 100 |

工具名称差异：

```text
Only in Node: 0
Only in Go:   0
```

仍存在差异：

```text
顶层 inputSchema 参数差异: 19 个工具
required 参数差异:        11 个工具
类型 schema 差异:         203 处
```

其中类型差异大多是 Go 把 Node 的 `number` / `object` / `array` / `union` 简化成 `string` / `integer` / `any`。这通常不一定让 Godot 调用失败，但会影响 AI 客户端生成参数的质量。

## P0：建议优先修复

### 1. MCP 初始化通知方法不兼容

位置：`mcp/server.go`

Node MCP 客户端实际会发送：

```text
notifications/initialized
```

Go 版目前只识别：

```text
initialized
```

实测 Go 版会返回 `Method not found: notifications/initialized`。建议同时接受两个方法：

```go
case "initialized", "notifications/initialized":
    s.initialized = true
    return Response{}, false
```

影响：某些严格 MCP 客户端可能因为初始化通知报错而中断。

### 2. 对齐 required schema

这些差异会直接影响 AI 客户端怎么填参数，应优先修。

| 工具 | Node required | Go required | 建议 |
|---|---|---|---|
| `add_animation_track` | `animation,node_path,track_path` | `animation,node_path,track_path,track_type` | Go 不应强制 `track_type`，或确认 Godot 端确实必须 |
| `add_audio_player` | `name,node_path` | 无 | Go 应标记 `name,node_path` required |
| `create_animation_tree` | `node_path` | `anim_player` | Go required 应对齐 Node |
| `create_script` | `path` | `content,path` | Go 不应强制 `content` |
| `run_test_scenario` | `steps` | 无 | Go 应强制 `steps` |
| `set_auto_dismiss` | `enabled` | 无 | Go 应强制 `enabled` |
| `set_blend_tree_node` | `blend_tree_state,bt_node_name,bt_node_type,node_path` | `bt_node_name,node_path` | Go 应补 required |
| `simulate_mouse_click` | 无 | `x,y` | Go 不应强制 `x,y` |
| `simulate_mouse_move` | 无 | `x,y` | Go 不应强制 `x,y` |
| `tilemap_fill_rect` | `node_path,x1,x2,y1,y2` | `node_path,source_id,x1,x2,y1,y2` | Go 不应强制 `source_id` |
| `tilemap_set_cell` | `node_path,x,y` | `node_path,source_id,x,y` | Go 不应强制 `source_id` |

### 3. 补齐 Node 有、Go schema 没有的顶层可选参数

这些参数多数是可选项，不一定导致调用失败，但会让 AI 客户端少用功能或不知道该怎么传。

| 工具 | Node 有但 Go schema 缺失 |
|---|---|
| `add_audio_bus` | `mute`, `send`, `solo`, `volume_db` |
| `add_gridmap` | `cell_size` |
| `add_raycast` | `collision_mask`, `name` |
| `create_resource` | `properties` |
| `set_audio_bus` | `send` |
| `setup_collision` | `bx`, `by` |
| `setup_navigation_agent` | `avoidance_enabled`, `navigation_layers`, `path_desired_distance`, `target_desired_distance` |
| `setup_navigation_region` | `navigation_layers` |

### 4. 处理 Go schema 中多出的顶层参数

Go 多出的参数不一定有害，Godot 端通常会忽略未知参数。但如果想与 Node 版本完全一致，应确认是否保留。

典型例子：

| 工具 | Go 多出 |
|---|---|
| `add_audio_player` | `loop`, `pitch_scale` |
| `assert_node_state` | `tolerance` |
| `create_script` | `base_type` |
| `edit_script` | `regex`, `replace`, `search` |
| `execute_game_script` | `node_path` |
| `find_node_references` | `file_type`, `max_results`, `path` |
| `setup_control` | `left`, `right`, `top`, `bottom` |
| `simulate_action` | `duration` |

建议策略：

- 如果 Godot 端确实支持，保留也可以，但文档要说明这是 Go 增强项。
- 如果目标是 100% Node 等价，先移除或隐藏这些 schema 字段。

## P1：稳定性建议

### 5. 替换自写 WebSocket

位置：`godot/websocket.go`

当前实现注释写明：

```go
// ignore pong (0xA) and continuation frames for simplicity
```

风险：

- 大型 scene tree
- 大型 output log
- 截图/录帧数据
- 大 JSON 响应

如果消息被 WebSocket 分帧，Go 版可能无法正确组装。

建议：

1. 首选迁移到 `gorilla/websocket`。
2. 如果不想引入依赖，则至少实现 continuation frame 拼接，直到 FIN=1。

### 6. 为 Godot WebSocket 读写设置 deadline

位置：`godot/connection.go`, `godot/websocket.go`

`SendCommand` 有 30 秒超时，但底层读写没有明确 deadline。建议在读写 frame 前设置合理的 `SetReadDeadline` / `SetWriteDeadline`，避免半开连接长期卡住。

## P2：HTTP MCP 兼容性

### 7. 当前 HTTP 模式不是完整 Streamable HTTP

位置：`main.go`

Go 版目前只实现了：

```text
POST /mcp
```

Node 版使用 `StreamableHTTPServerTransport`，支持 session 和 streamable 行为。

如果只用 Claude Code stdio，可以后置。

如果要支持 HTTP MCP 客户端，应补齐：

- `Mcp-Session-Id`
- `GET /mcp` SSE
- `DELETE /mcp` session 终止
- POST 返回 JSON 或 SSE
- session 生命周期管理

## P3：测试建议

目前 `go test ./...` 通过，但没有任何 `*_test.go` 文件，所以只说明能编译。

建议至少添加：

1. `mcp/server.go`
   - `initialize`
   - `notifications/initialized`
   - `tools/list`
   - `tools/call`

2. 工具数量测试
   - Full = 172
   - Lite = 81
   - Minimal = 35
   - 3D = 100

3. schema 对照测试
   - 将 Node `tools/list` 的 schema 快照保存成 JSON
   - Go 测试读取快照并比较工具名、required、顶层参数

4. WebSocket 测试
   - 小消息
   - 大消息
   - 分帧消息
   - close/ping/pong

## 本次验证命令

```powershell
cd E:\godot-mcp-pro\server-go
go build ./...
go test ./...
```

真实 MCP 工具数量验证：

```text
Full:    Node 172 / Go 172
Lite:    Node 81  / Go 81
Minimal: Node 35  / Go 35
3D:      Node 100 / Go 100
```

## 推荐修复顺序

1. 修 `notifications/initialized`。
2. 对齐 11 个 required schema 差异。
3. 补齐 Node 有、Go 缺失的顶层可选参数。
4. 加工具数量和 schema 快照测试。
5. 替换或修复 WebSocket 分帧。
6. 如需 HTTP 客户端，再补完整 Streamable HTTP。

