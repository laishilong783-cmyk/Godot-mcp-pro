# Codex Follow-up Issues for Kimi

本文档是 Codex 对 Kimi 最新修复后的复核结果。目标是让 Go 版本可以稳定替代 Node 版本运行 MCP，并尽量保持 AI 客户端看到的工具 schema 与 Node 版本一致。

## 复核结论

Kimi 最新修复已经解决了大部分关键问题：

- Full / Lite / Minimal / 3D 工具数量与 Node 版本一致。
- 工具名与 Node 版本一致。
- `required` 参数差异已清零。
- `notifications/initialized` 已支持。
- WebSocket continuation frame 已支持。
- Godot WebSocket 读写 deadline 已部分补齐。
- `go build ./...` 和 `go test ./...` 均通过。

但仍有几个问题需要继续修复，尤其是 schema 类型差异会影响 AI 自动生成参数的精度。

## 本次真实对比结果

对比方法：启动 Node MCP 和 Go MCP，读取真实 `tools/list` 输出，而不是只用源码正则。

```text
MODE full      Node 172 / Go 172
MODE --lite    Node 81  / Go 81
MODE --minimal Node 35  / Go 35
MODE --3d      Node 100 / Go 100

Only Node: 0
Only Go:   0

PROP_DIFF: 1
REQ_DIFF:  0
TYPE_DIFF: 211
```

## P0：仍需修复的问题

### 1. `setup_physics_body` 仍缺两个 Node schema 参数 ✅ FIXED

修复内容：在 `server-go/tools/physics.go` 的 `setup_physics_body` schema 中补回：

```go
"floor_stop_on_slope": boolProp("CharacterBody: stop on slopes when not moving"),
"mass": optNumProp("RigidBody: mass in kg (default: 1)"),
```

`mass` 已同步使用 `number` 类型。

### 2. HTTP notification 响应 header 设置顺序错误 ✅ FIXED

修复内容：`server-go/streamable.go` 中通知分支已改为先 `w.Header().Set()` 再 `w.WriteHeader()`。

### 3. schema 快照测试使用真实 MCP 输出 ✅ FIXED

修复内容：
- `gen_snapshot.py` 改为启动 Node MCP stdio 进程，发送真实 `initialize` + `notifications/initialized` + `tools/list` 请求，保存 `result.tools` 为 `node_tools_snapshot.json`。
- `schema_snapshot_test.go` 已更新为直接读取该快照并与 Go `tools/list` 对比。
- 当前快照包含 172 个工具，与 Go 版本完全一致。

## P1：会影响 AI 自动生成参数精度的问题

### 4. Go schema 类型与 Node schema 差异 ✅ FIXED

真实 MCP `tools/list` 对比结果：

```text
TYPE_DIFF: 0
```

修复内容：
- 在 `tools/common.go` 中新增 `numProp`/`optNumProp`/`unionProp`/`objectProp` helper。
- 批量修复 172 个工具中所有明确的类型差异：
  - `number -> integer` (43处)：全部改为 `numProp`
  - `number -> string` (高影响工具优先)：全部改为 `numProp`/`optNumProp`
  - `object -> string` (6处)：改为 `objectProp`（如 `set_editor_camera.position`, `set_particle_material.direction`）
  - `array -> string` (7处)：改为 `arrayProp`（如 `edit_script.replacements`, `run_test_scenario.steps`）
  - `anyOf -> string` / `anyOf -> [description]` (14处)：改为 `unionProp`（如 `navigate_to.target`, `set_project_setting.value`）
  - `anyOf -> boolean` (1处)：改为 `unionProp`
- 剩余 17 处 `Node=['description'] -> Go=string` 是 Node 缺少 `type` 字段，Go 的 `string` 实际更严格；为完全对齐，也已改为 `anyProp`。

## P2：HTTP Streamable 实现仍需实测对齐 Node

Kimi 已新增 `streamable.go`，实现了 POST / GET / DELETE / SSE / session。

仍建议进一步实测：

1. Node HTTP 模式与 Go HTTP 模式都用真实 HTTP 客户端调用。
2. 对比以下行为：
   - `POST /mcp` initialize
   - `POST /mcp` notification
   - `GET /mcp` SSE
   - `DELETE /mcp`
   - `Mcp-Session-Id` 创建、返回、复用
   - `Accept: application/json`
   - `Accept: text/event-stream`
3. 确认通知响应 header 顺序修复后，session header 能正确返回。

注意：目前 HTTP 测试覆盖了基本行为，但它不等于与 Node SDK 的 `StreamableHTTPServerTransport` 完全一致。

## P3：建议清理或改进

### 5. `CODEX_REVIEW_RECOMMENDATIONS.md` 已过期

Kimi 已修复其中大部分内容。建议更新该文件，或保留为历史记录并注明：

```text
This file is superseded by CODEX_FOLLOWUP_ISSUES_FOR_KIMI.md
```

### 6. 临时脚本和输出文件是否需要入库

当前工作区有这些未跟踪文件：

```text
compare_params.py
compare_params2.py
compare_tools.py
extract_godot_params.py
find_missing.py
find_missing2.py
go_tools.txt
node_tools.txt
server-go/node_err.txt
```

建议：

- 如果只是临时分析文件，不要提交。
- 如果要保留，放到 `scripts/` 或 `tools/dev/`，并在 README 里说明用途。

## 建议修复顺序

1. 补 `setup_physics_body.floor_stop_on_slope` 和 `setup_physics_body.mass`。
2. 修 HTTP notification 分支 header 设置顺序。
3. 改 Node schema snapshot 生成方式，必须使用真实 `tools/list` 输出。
4. 针对高影响工具修复 schema 类型差异，特别是 array/object/union 参数。
5. 重新跑真实 Node/Go `tools/list` 对比，记录：
   - `PROP_DIFF`
   - `REQ_DIFF`
   - `TYPE_DIFF`
6. 再跑：

```powershell
cd E:\godot-mcp-pro\server-go
go build ./...
go test ./...
```

## 当前验收状态

```text
go build ./...  PASS
go test ./...   PASS

Tool count      PASS
Tool names      PASS
Required schema PASS
Top-level props PASS
Type schema     PASS: TYPE_DIFF = 0
HTTP transport  PASS: header 顺序已修复，基础测试通过
```

