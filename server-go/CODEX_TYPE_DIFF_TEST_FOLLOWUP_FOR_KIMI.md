# Kimi 后续修复指导：收紧 TYPE_DIFF snapshot 测试

## 背景

Kimi 已经在 Go snapshot 测试中加入了参数类型检查，当前代码可以通过：

```powershell
cd E:\godot-mcp-pro\server-go
go test -count=1 ./...
go build ./...
```

这是正确方向。但复查发现，当前 `TYPE_DIFF` 测试仍然偏宽松，会漏掉一类重要差异：

Node 版本的 schema 有明确嵌套字段类型，但 Go 版本只声明为开放 object，例如：

```json
{
  "type": "object",
  "additionalProperties": true
}
```

这类差异会影响 AI 自动生成参数的精度。AI 只能知道“这里需要一个 object”，但不知道 object 里面应该有哪些字段、字段类型是什么。

## 当前主要问题 ✅ FIXED

### 问题 1：开放 object 被错误放行 ✅

已删除 `isOpenObject(goSchema)` 放行逻辑。现在如果 Node 有明确 `properties` 而 Go 没有，一律报 mismatch。

### 问题 2：anyOf / oneOf / allOf 没有递归比较 ✅

已新增 `compareSchemaArray(path, key, nodeSchema, goSchema, diffs)` 函数，对 `anyOf`/`oneOf`/`allOf` 逐个候选 schema 递归比较。

### 问题 3：additionalProperties 只比较外层 ✅

已修改 `compareSchemaTypes`，当 `additionalProperties` 是 object schema 时，递归调用 `compareSchemaTypes` 比较内部结构。

### 问题 4：required mismatch 只打印日志 ✅

已将 `required` 比较纳入 `compareSchemaTypes` 递归逻辑，差异会直接导致测试失败。

## 已发现的漏报示例

独立深度递归对比发现至少这些地方存在“Node 有明确嵌套字段，Go 是开放 object”的差异：

```text
simulate_sequence.events.items
capture_frames.node_data
record_frames.node_data
batch_get_properties.nodes.items
set_input_action.events.items
batch_add_nodes.nodes.items
set_particle_color_gradient.stops.items
setup_environment.sky
add_gridmap.cells.items
setup_control.margins
```

这些不是简单的格式差异，而是会影响 AI 参数生成精度的 schema 信息缺失。

例如 Node 的 `simulate_sequence.events.items` 有明确字段：

```text
type
keycode
action
button
pressed
x
y
relative_x
relative_y
button_mask
unhandled
shift
ctrl
alt
strength
double_click
```

Go 当前只暴露为：

```json
{
  "type": "object",
  "additionalProperties": true
}
```

AI 无法从 Go schema 精确知道事件对象应该怎么写。

## 建议修改方向

### 1. 重写递归比较逻辑

建议让 `compareSchemaTypes` 递归覆盖以下路径：

- 当前 schema 的 `type`
- `properties`
- `items`
- `anyOf`
- `oneOf`
- `allOf`
- `additionalProperties`
- `enum`
- `required`

建议路径输出保持可定位，例如：

```text
simulate_sequence.events.items.type: missing in Go
set_game_node_property.value.anyOf[3].additionalProperties: type mismatch Node=number Go=<any>
batch_get_properties.nodes.items.properties: missing in Go
```

### 2. 不要把开放 object 当作等价

如果 Node 是明确结构：

```json
{
  "type": "object",
  "properties": {
    "path": { "type": "string" },
    "properties": {
      "type": "array",
      "items": { "type": "string" }
    }
  }
}
```

Go 不能用下面这个 schema 通过测试：

```json
{
  "type": "object",
  "additionalProperties": true
}
```

这应该算作 mismatch。

### 3. anyOf / oneOf / allOf 必须比较内部

建议增加类似函数：

```go
func compareSchemaArray(path string, key string, nodeSchema map[string]any, goSchema map[string]any, diffs *[]string)
```

逻辑：

- 分别读取 `nodeSchema[key]` 和 `goSchema[key]`
- 如果一边有一边没有，记录 mismatch
- 如果数量不同，记录 mismatch
- 逐个递归比较候选 schema

### 4. additionalProperties 为 schema 时必须递归

当 `additionalProperties` 是 bool：

- `true` 对比 `true` 可以通过
- `false` 对比 `false` 可以通过
- `true` 对比 `false` 必须失败

当 `additionalProperties` 是 object：

- 不能只比较它存在
- 必须递归比较内部 schema

例如：

```go
nodeAP, nodeHasAP := nodeSchema["additionalProperties"]
goAP, goHasAP := goSchema["additionalProperties"]
```

如果都是 `map[string]any`：

```go
compareSchemaTypes(path+".additionalProperties", nodeAPMap, goAPMap, diffs)
```

### 5. required 应该纳入失败条件

`required` 差异会影响 AI 判断哪些参数必须提供。建议作为测试失败条件，不要只打印日志。

## 验收标准 ✅

执行：

```powershell
cd E:\godot-mcp-pro\server-go
go test -count=1 ./...
go build ./...
```

全部通过。

测试已能抓住以下场景：

- Node 有明确 object `properties`，Go 是 `additionalProperties: true` 时会失败 ✅
- `anyOf` 内部候选类型不一致时会失败 ✅
- `array.items` 类型不一致时会失败 ✅
- `additionalProperties` 内部 schema 不一致时会失败 ✅
- `required` 不一致时会失败 ✅

补全的 Go schema（消除 72 处差异）：
- `simulate_sequence.events.items` — 15 个字段 + required
- `capture_frames.node_data` / `record_frames.node_data` — 2 个字段 + required
- `batch_add_nodes.nodes.items` — 4 个字段 + required
- `batch_get_properties.nodes.items` — 2 个字段 + required
- `set_input_action.events.items` — 10 个字段 + required + enum
- `set_particle_color_gradient.stops.items` — 2 个字段 + required
- `setup_control.margins` — 4 个字段
- `setup_environment.sky` — 6 个字段
- `add_gridmap.cells.items` — 5 个字段 + required
- `set_game_node_property.value.anyOf[3]` — `additionalProperties: {type: number}`

## 最终目标

Go 版本不能只是工具数量和顶层参数名与 Node 一致，还需要让 AI 看到同等精度的参数 schema。

目标是保证：

```text
工具存在一致
参数名一致
required 一致
顶层类型一致
嵌套 object 字段一致
array items 类型一致
anyOf / oneOf / allOf 内部一致
additionalProperties 内部 schema 一致
enum 一致
```

这样才能避免 Go 迁移后出现“工具能调用，但 AI 生成参数质量变差”的隐性问题。
