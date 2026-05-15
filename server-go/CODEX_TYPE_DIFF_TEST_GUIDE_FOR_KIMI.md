# Kimi 修复指导：把 TYPE_DIFF 参数类型检查写进 Go snapshot 测试

## 背景

当前 Go 版本已经通过真实 MCP `tools/list` 对比：

```text
PROP_DIFF = 0
REQ_DIFF = 0
TYPE_DIFF = 0
```

这说明当前运行时的 Go 工具 schema 已经和 Node 版本一致。

**更新**：`schema_snapshot_test.go` 已增加 `TYPE_DIFF` 检查，现在测试会验证：

- 工具数量是否一致
- 参数属性名是否一致
- `required` 列表是否一致
- **每个参数的 JSON Schema 类型是否一致**（包括 `type`、`enum`、`additionalProperties`、嵌套 `properties` 和 `array.items`）因此以后如果有人把 `number` 改成 `integer`、把 `array` 改成 `string`、或者漏掉 `object` 的内部字段类型，`go test ./...` 仍然可能通过。

这个问题会直接影响 AI 自动生成工具调用参数的精度。MCP 客户端会根据 `inputSchema` 判断参数类型，schema 类型错误会导致 AI 生成错误参数，进而导致 Godot 工具调用失败或行为不准确。

## 修改目标

在 Go 的 snapshot 测试中增加 `TYPE_DIFF` 类检查，让测试能够比较 Node snapshot 和 Go 当前工具 schema 的参数类型差异。

目标文件：

```text
E:\godot-mcp-pro\server-go\tools\schema_snapshot_test.go
```

参考 snapshot：

```text
E:\godot-mcp-pro\server-go\node_tools_snapshot.json
```

## 必须检查的内容

### 1. 顶层参数类型

对每个工具的 `inputSchema.properties` 逐项比较：

```json
{
  "properties": {
    "position": { "type": "array" },
    "scale": { "type": "number" },
    "visible": { "type": "boolean" }
  }
}
```

需要保证 Node 和 Go 的同名参数 `type` 一致。

### 2. 联合类型

JSON Schema 的 `type` 可能是字符串，也可能是数组：

```json
{ "type": "string" }
```

```json
{ "type": ["string", "null"] }
```

测试里不要假设 `type` 一定是 string。建议统一标准化成稳定字符串，例如：

```text
string
number
array
object
boolean
integer
null|string
```

如果是数组类型，需要排序后再比较，避免顺序导致误报。

### 3. 嵌套对象和数组

如果参数是 `object`，需要继续比较它的子字段：

```json
{
  "type": "object",
  "properties": {
    "x": { "type": "number" },
    "y": { "type": "number" }
  }
}
```

如果参数是 `array`，需要比较 `items.type`：

```json
{
  "type": "array",
  "items": { "type": "string" }
}
```

建议输出路径形式，方便定位问题：

```text
create_node.position.items: type mismatch Node=number Go=integer
create_scene.options.visible: type mismatch Node=boolean Go=string
```

### 4. enum 和 additionalProperties

建议同步比较：

- `enum`
- `additionalProperties`

原因是它们也会影响 AI 参数生成边界。例如 `enum` 不一致会导致 AI 选错候选值，`additionalProperties` 不一致会影响 object 参数是否允许扩展字段。

## 建议实现方式

在 `schema_snapshot_test.go` 中增加辅助函数：

```go
func normalizedType(schema map[string]any) string
```

职责：

- 读取 `schema["type"]`
- 支持 string 类型
- 支持 `[]any` 类型
- 对联合类型排序
- 返回稳定字符串

再增加递归比较函数：

```go
func compareSchemaTypes(path string, nodeSchema map[string]any, goSchema map[string]any, diffs *[]string)
```

职责：

- 比较当前 schema 的 `type`
- 如果存在 `properties`，递归比较每个同名 property
- 如果存在 `items`，递归比较 array item schema
- 比较 `enum`
- 比较 `additionalProperties`
- 只记录差异，不直接 `t.Fatal`

主测试中增加：

```go
var typeMismatches []string
compareSchemaTypes(name, nodeSchema, goTool.InputSchema, &typeMismatches)
```

最后如果 `typeMismatches` 非空，应直接失败：

```go
if len(typeMismatches) > 0 {
    t.Fatalf("Type mismatches (%d):\n%s", len(typeMismatches), strings.Join(typeMismatches, "\n"))
}
```

## 注意事项

1. 不要只比较顶层 `inputSchema.type`，重点是 `properties` 下面每个参数的类型。
2. 不要只比较参数名，必须比较参数 schema 的类型契约。
3. 不要把 `number` 和 `integer` 当成一样，它们对 AI 生成参数有不同含义。
4. 不要忽略 `array.items`，数组元素类型错误同样会导致 AI 生成参数失败。
5. 不要忽略嵌套 object，复杂参数结构如果类型错误，会比顶层参数更隐蔽。

## 验收标准 ✅

执行：

```powershell
cd E:\godot-mcp-pro\server-go
go test ./...
go build ./...
```

全部通过。

真实 Node/Go MCP 对比结果：

```text
Only Node 0
Only Go 0
PROP_DIFF 0
REQ_DIFF 0
TYPE_DIFF 0
```

## 完成后的预期效果

完成后，Go snapshot 测试不仅能证明“工具数量和参数名一致”，还能证明“参数类型契约一致”。

这可以防止以后再次出现以下隐性问题：

- AI 把小数参数当整数生成
- AI 把数组参数当字符串生成
- AI 把对象参数结构生成错
- AI 选了 Node 版本没有的 enum 值
- Go 迁移后工具看起来存在，但实际调用参数不兼容 Node 版本

最终目标是保证 Go 版本 MCP 对 AI 来说和原 Node 版本具有一致的工具调用体验。
