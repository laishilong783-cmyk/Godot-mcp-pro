# Godot MCP Pro

用于 AI 驱动 Godot 游戏开发的高级 MCP（Model Context Protocol）服务器。将 Claude 等 AI 助手直接连接到您的 Godot 编辑器，提供 **172 个强大工具**。

> **Go 语言构建** — 单文件二进制，零依赖，内存占用仅为 Node.js 替代方案的约 1/10。

[English](README.md) | 中文

## 为什么选择 Go？

| 指标 | Node.js 服务器 | Go 服务器 |
|------|---------------|-----------|
| **内存占用** | ~50–120 MB | ~8–18 MB |
| **二进制体积** | Node + 50+ npm 包 | 单个 ~15 MB 可执行文件 |
| **依赖数量** | 50+ npm 包 | 零外部依赖 |
| **启动时间** | ~1–2 秒 | ~50 毫秒 |
| **分发方式** | 需要安装 Node.js | 可交叉编译到任意平台 |

整个服务器是一个单 Go 模块，包含自定义 WebSocket 实现。无需 `npm install`，无需 `node_modules`，没有版本冲突。

## 架构

```
AI 助手 ←—stdio 或 HTTP MCP—→ Go 服务器 ←—WebSocket:6505-6509—→ Godot 编辑器插件
```

- **实时通信**：WebSocket 连接，即时反馈，无需文件轮询
- **编辑器集成**：完全访问 Godot 编辑器 API、UndoRedo 系统和场景树
- **JSON-RPC 2.0**：标准协议，包含错误码和建议
- **自动重连**：指数退避重连（1秒 → 2秒 → 4秒 ... → 60秒上限）
- **心跳保活**：10秒 ping/pong 维持连接

## 快速开始

### 1. 安装 Godot 插件

将 `addons/godot_mcp/` 文件夹复制到 Godot 项目的 `addons/` 目录下。

启用插件：**项目 → 项目设置 → 插件 → Godot MCP Pro → 启用**

### 2. 构建 MCP 服务器

#### 前置要求

- **Go 1.22+** — [在此下载](https://go.dev/dl/)

#### Windows

```powershell
cd server-go
go build -o godot-mcp-pro.exe .
# 可选：复制到固定位置
copy godot-mcp-pro.exe C:\Tools\
```

#### macOS

```bash
cd server-go
go build -o godot-mcp-pro .
# 可选：添加到系统路径
sudo cp godot-mcp-pro /usr/local/bin/
sudo chmod +x /usr/local/bin/godot-mcp-pro
```

#### Linux

```bash
cd server-go
go build -o godot-mcp-pro .
# 可选：添加到系统路径
sudo cp godot-mcp-pro /usr/local/bin/
sudo chmod +x /usr/local/bin/godot-mcp-pro
```

> **提示：** Go 编译器支持交叉编译。可以在任意操作系统上为其他平台构建：
> ```bash
> # 在 macOS/Linux 上构建 Windows 二进制文件
> GOOS=windows GOARCH=amd64 go build -o godot-mcp-pro.exe .
>
> # 在 Windows/macOS 上构建 Linux 二进制文件
> GOOS=linux GOARCH=amd64 go build -o godot-mcp-pro .
>
> # 构建 macOS 二进制文件（Intel）
> GOOS=darwin GOARCH=amd64 go build -o godot-mcp-pro .
>
> # 构建 macOS 二进制文件（Apple Silicon）
> GOOS=darwin GOARCH=arm64 go build -o godot-mcp-pro .
> ```

### 3. 配置 AI 客户端

#### Claude Code

添加到全局 `.mcp.json`（Windows: `%APPDATA%\claude\settings.json`，macOS/Linux: `~/.claude/settings.json`）：

```json
{
  "mcpServers": {
    "godot-mcp-pro": {
      "command": "/path/to/server-go/godot-mcp-pro",
      "args": [],
      "env": {
        "GODOT_MCP_PORT": "6505"
      }
    }
  }
}
```

在 Windows 上，使用 `godot-mcp-pro.exe` 的完整路径：
```json
"command": "C:\\Tools\\godot-mcp-pro.exe"
```

#### VS Code / Cursor（MCP 配置）

添加到 `.vscode/mcp.json` 或 Cursor MCP 设置：

```json
{
  "mcpServers": {
    "godot-mcp-pro": {
      "command": "/path/to/server-go/godot-mcp-pro",
      "args": []
    }
  }
}
```

#### Cline / Roo Code

添加到 IDE 设置的 MCP 服务器列表：

```json
{
  "mcpServers": {
    "godot-mcp-pro": {
      "command": "/path/to/server-go/godot-mcp-pro",
      "args": ["--full"],
      "env": {}
    }
  }
}
```

#### Windsurf / JetBrains Junie（精简模式 — 100 个工具）

```json
{
  "mcpServers": {
    "godot-mcp-pro": {
      "command": "/path/to/server-go/godot-mcp-pro",
      "args": ["--lite"]
    }
  }
}
```

### 4. 选择运行模式

Godot MCP Pro 提供四种模式以适应不同客户端的工具数量限制：

| 模式 | 工具数量 | 适用客户端 |
|------|---------|-----------|
| **完整**（默认） | 172 | Claude Code, Cline, VS Code Copilot, Cursor |
| **3D** (`--3d`) | 100 | 需要 3D 支持且有 100 工具限制的客户端 |
| **精简** (`--lite`) | 81 | Windsurf, JetBrains Junie, Gemini CLI |
| **最小** (`--minimal`) | 35 | OpenCode, 小上下文窗口的本地 LLM |

```json
{
  "mcpServers": {
    "godot-mcp-pro": {
      "command": "/path/to/server-go/godot-mcp-pro",
      "args": ["--lite"]
    }
  }
}
```

将 `--lite` 替换为 `--minimal` 以获得最小内存占用。

- **精简模式**包含：项目、场景、节点、脚本、编辑器、输入、运行时和输入映射工具。
- **最小模式**包含：35 个核心工具 — 项目信息、场景管理、节点增删改查、脚本编辑、编辑器错误、输入模拟和运行时检查。

### 5. CLI 模式（MCP 的替代方案）

对于不支持 MCP 的客户端，或者当您希望零上下文开销时，可以直接从终端/bash 工具使用 CLI。CLI 需要先构建服务器（第 2 步）。

```bash
# 顶层帮助 — 显示所有命令组
/path/to/server-go/godot-mcp-pro --help

# 组帮助 — 显示组内命令
/path/to/server-go/godot-mcp-pro node --help

# 命令帮助 — 显示命令选项
/path/to/server-go/godot-mcp-pro node add --help

# 执行命令
/path/to/server-go/godot-mcp-pro project info
/path/to/server-go/godot-mcp-pro scene play
/path/to/server-go/godot-mcp-pro node add --type CharacterBody3D --name Player
```

在 Windows 上，将 `/path/to/` 替换为实际路径，例如 `C:\Tools\godot-mcp-pro.exe`。

CLI 直接通过 WebSocket 连接到 Godot 编辑器插件。需要：
- Godot 编辑器正在运行且 MCP 插件已启用
- 服务器已构建（`go build -o godot-mcp-pro .`）
- 6510–6514 范围内有可用的端口

**优势**：LLM 通过 `--help` 渐进式发现功能，无需预先加载所有工具定义。这适用于任何具有终端访问权限的 LLM 客户端，不受工具数量限制。

### 6. 客户端兼容性

| 客户端 | 推荐模式 | 说明 |
|--------|---------|------|
| Claude Code | 完整（默认） | 延迟工具加载 — 最小上下文开销 |
| VS Code Copilot | 完整 | Virtual Tools 自动分组工具 |
| OpenAI Codex CLI | 完整 | MCPSearch 延迟溢出 |
| Cline | 完整 | 无硬性限制；可使用 `enabledTools` 白名单 |
| Roo Code | 完整 | 无硬性限制 |
| Windsurf | 精简 | 100 工具限制 |
| JetBrains Junie | 精简 | 100 工具限制 |
| Gemini CLI | 精简 | ~100 客户端限制；可使用 `excludeTools` 精细控制 |
| Cursor | 完整 | 已移除工具限制（动态上下文发现） |
| OpenCode | 最小或 CLI | 超过 ~40 个工具后模型性能下降 |
| 本地 LLM (LM Studio 等) | 最小或 CLI | 上下文窗口是瓶颈 |

### 7. 开始使用

打开启用了插件的 Godot 项目，然后使用 AI 客户端与编辑器交互。

## 全部 172 个工具

### 项目工具（7 个）
| 工具 | 描述 |
|------|------|
| `get_project_info` | 项目元数据、版本、视口、自动加载 |
| `get_filesystem_tree` | 递归文件树（支持过滤） |
| `search_files` | 模糊/通配符文件搜索 |
| `get_project_settings` | 读取 project.godot 设置 |
| `set_project_setting` | 通过编辑器 API 设置项目设置 |
| `uid_to_project_path` | UID → res:// 转换 |
| `project_path_to_uid` | res:// → UID 转换 |

### 场景工具（9 个）
| 工具 | 描述 |
|------|------|
| `get_scene_tree` | 实时场景树及层级结构 |
| `get_scene_file_content` | 原始 .tscn 文件内容 |
| `create_scene` | 创建新场景文件 |
| `open_scene` | 在编辑器中打开场景 |
| `delete_scene` | 删除场景文件 |
| `add_scene_instance` | 将场景实例化为子节点 |
| `play_scene` | 运行场景（主场景/当前场景/自定义） |
| `stop_scene` | 停止运行中的场景 |
| `save_scene` | 将当前场景保存到磁盘 |

### 节点工具（14 个）
| 工具 | 描述 |
|------|------|
| `add_node` | 添加指定类型的节点和属性 |
| `delete_node` | 删除节点（支持撤销） |
| `duplicate_node` | 复制节点及其子节点 |
| `move_node` | 移动/重新父级化节点 |
| `update_property` | 设置任意属性（自动类型解析） |
| `get_node_properties` | 获取所有节点属性 |
| `add_resource` | 为节点添加形状/材质等 |
| `set_anchor_preset` | 设置 Control 节点的锚点预设 |
| `rename_node` | 重命名场景中的节点 |
| `connect_signal` | 连接节点之间的信号 |
| `disconnect_signal` | 断开信号连接 |
| `get_node_groups` | 获取节点所属的分组 |
| `set_node_groups` | 设置节点分组成员 |
| `find_nodes_in_group` | 查找分组中的所有节点 |

### 脚本工具（8 个）
| 工具 | 描述 |
|------|------|
| `list_scripts` | 列出所有脚本及类信息 |
| `read_script` | 读取脚本内容 |
| `create_script` | 使用模板创建新脚本 |
| `edit_script` | 搜索/替换或全量编辑 |
| `attach_script` | 将脚本附加到节点 |
| `get_open_scripts` | 列出编辑器中打开的脚本 |
| `validate_script` | 验证 GDScript 语法 |
| `search_in_files` | 在项目文件中搜索内容 |

### 编辑器工具（9 个）
| 工具 | 描述 |
|------|------|
| `get_editor_errors` | 获取错误和堆栈跟踪 |
| `get_editor_screenshot` | 截取编辑器视口 |
| `get_game_screenshot` | 截取运行中的游戏 |
| `execute_editor_script` | 在编辑器中运行任意 GDScript |
| `clear_output` | 清空输出面板 |
| `get_signals` | 获取节点的所有信号及连接 |
| `reload_plugin` | 重新加载 MCP 插件（自动重连） |
| `reload_project` | 重新扫描文件系统并重载脚本 |
| `get_output_log` | 获取输出面板内容 |

### 输入工具（7 个）
| 工具 | 描述 |
|------|------|
| `simulate_key` | 模拟键盘按键按下/释放 |
| `simulate_mouse_click` | 在指定位置模拟鼠标点击 |
| `simulate_mouse_move` | 模拟鼠标移动 |
| `simulate_action` | 模拟 Godot 输入动作 |
| `simulate_sequence` | 带帧延迟的输入事件序列 |
| `get_input_actions` | 列出所有输入动作 |
| `set_input_action` | 创建/修改输入动作 |

### 运行时工具（19 个）
| 工具 | 描述 |
|------|------|
| `get_game_scene_tree` | 运行中游戏的场景树 |
| `get_game_node_properties` | 运行中游戏的节点属性 |
| `set_game_node_property` | 在运行中游戏中设置节点属性 |
| `execute_game_script` | 在游戏上下文中运行 GDScript |
| `capture_frames` | 多帧截图捕获 |
| `monitor_properties` | 随时间记录属性值 |
| `start_recording` | 开始输入录制 |
| `stop_recording` | 停止输入录制 |
| `replay_recording` | 回放录制的输入 |
| `find_nodes_by_script` | 按脚本查找游戏节点 |
| `get_autoload` | 获取自动加载节点属性 |
| `batch_get_properties` | 批量获取多个节点属性 |
| `find_ui_elements` | 在游戏中查找 UI 元素 |
| `click_button_by_text` | 通过文本内容点击按钮 |
| `wait_for_node` | 等待节点出现 |
| `find_nearby_nodes` | 查找位置附近的节点 |
| `navigate_to` | 导航到目标位置 |
| `move_to` | 控制角色走到目标位置 |
| `record_frames` | 将游戏帧录制为 PNG 文件 |

### 动画工具（6 个）
| 工具 | 描述 |
|------|------|
| `list_animations` | 列出 AnimationPlayer 中的所有动画 |
| `create_animation` | 创建新动画 |
| `add_animation_track` | 添加轨道（值/位置/旋转/方法/贝塞尔） |
| `set_animation_keyframe` | 在轨道中插入关键帧 |
| `get_animation_info` | 包含所有轨道/关键帧的详细动画信息 |
| `remove_animation` | 删除动画 |

### 瓦片地图工具（6 个）
| 工具 | 描述 |
|------|------|
| `tilemap_set_cell` | 设置单个瓦片单元格 |
| `tilemap_fill_rect` | 用瓦片填充矩形区域 |
| `tilemap_get_cell` | 获取单元格的瓦片数据 |
| `tilemap_clear` | 清除所有单元格 |
| `tilemap_get_info` | TileMapLayer 信息和瓦片集源 |
| `tilemap_get_used_cells` | 已使用单元格列表 |

### 主题与 UI 工具（6 个）
| 工具 | 描述 |
|------|------|
| `create_theme` | 创建主题资源文件 |
| `set_theme_color` | 设置主题颜色覆盖 |
| `set_theme_constant` | 设置主题常量覆盖 |
| `set_theme_font_size` | 设置主题字体大小覆盖 |
| `set_theme_stylebox` | 设置 StyleBoxFlat 覆盖 |
| `get_theme_info` | 获取主题覆盖信息 |

### 性能分析工具（2 个）
| 工具 | 描述 |
|------|------|
| `get_performance_monitors` | 所有性能监视器（FPS、内存、物理等） |
| `get_editor_performance` | 快速性能摘要 |

### 批量与重构工具（8 个）
| 工具 | 描述 |
|------|------|
| `find_nodes_by_type` | 按类型查找所有节点 |
| `find_signal_connections` | 查找场景中的所有信号连接 |
| `batch_set_property` | 对某类型的所有节点设置属性 |
| `find_node_references` | 在项目文件中搜索模式 |
| `get_scene_dependencies` | 获取资源依赖关系 |
| `cross_scene_set_property` | 跨所有场景设置属性 |
| `find_script_references` | 查找脚本/资源的使用位置 |
| `detect_circular_dependencies` | 查找循环场景依赖 |

### 着色器工具（6 个）
| 工具 | 描述 |
|------|------|
| `create_shader` | 使用模板创建着色器 |
| `read_shader` | 读取着色器文件 |
| `edit_shader` | 编辑着色器（替换/搜索替换） |
| `assign_shader_material` | 将 ShaderMaterial 分配给节点 |
| `set_shader_param` | 设置着色器参数 |
| `get_shader_params` | 获取所有着色器参数 |

### 导出工具（3 个）
| 工具 | 描述 |
|------|------|
| `list_export_presets` | 列出导出预设 |
| `export_project` | 获取预设的导出命令 |
| `get_export_info` | 导出相关的项目信息 |

### 资源工具（6 个）
| 工具 | 描述 |
|------|------|
| `read_resource` | 读取 .tres 资源属性 |
| `edit_resource` | 编辑资源属性 |
| `create_resource` | 创建新的 .tres 资源 |
| `get_resource_preview` | 获取资源缩略图 |
| `add_autoload` | 注册自动加载单例 |
| `remove_autoload` | 移除自动加载单例 |

### 物理工具（6 个）
| 工具 | 描述 |
|------|------|
| `setup_physics_body` | 配置物理体属性 |
| `setup_collision` | 为节点添加碰撞形状 |
| `set_physics_layers` | 设置碰撞层/掩码 |
| `get_physics_layers` | 获取碰撞层/掩码信息 |
| `get_collision_info` | 获取碰撞形状详情 |
| `add_raycast` | 添加 RayCast2D/3D 节点 |

### 3D 场景工具（6 个）
| 工具 | 描述 |
|------|------|
| `add_mesh_instance` | 添加带基本几何体的 MeshInstance3D |
| `setup_camera_3d` | 配置 Camera3D 属性 |
| `setup_lighting` | 添加/配置灯光节点 |
| `setup_environment` | 配置 WorldEnvironment |
| `add_gridmap` | 设置 GridMap 节点 |
| `set_material_3d` | 设置 StandardMaterial3D 属性 |

### 粒子工具（5 个）
| 工具 | 描述 |
|------|------|
| `create_particles` | 创建 GPUParticles2D/3D |
| `set_particle_material` | 配置 ParticleProcessMaterial |
| `set_particle_color_gradient` | 设置粒子颜色渐变 |
| `apply_particle_preset` | 应用预设（火焰、烟雾、火花等） |
| `get_particle_info` | 获取粒子系统详情 |

### 导航工具（6 个）
| 工具 | 描述 |
|------|------|
| `setup_navigation_region` | 配置导航区域 |
| `setup_navigation_agent` | 配置导航代理 |
| `bake_navigation_mesh` | 烘焙导航网格 |
| `set_navigation_layers` | 设置导航层 |
| `get_navigation_info` | 获取导航设置信息 |

### 音频工具（6 个）
| 工具 | 描述 |
|------|------|
| `add_audio_player` | 添加音频播放器节点 |
| `add_audio_bus` | 添加音频总线 |
| `add_audio_bus_effect` | 为音频总线添加效果 |
| `set_audio_bus` | 配置音频总线属性 |
| `get_audio_bus_layout` | 获取音频总线布局信息 |
| `get_audio_info` | 获取音频相关节点信息 |

### 动画树工具（4 个）
| 工具 | 描述 |
|------|------|
| `create_animation_tree` | 创建 AnimationTree |
| `get_animation_tree_structure` | 获取树结构 |
| `set_tree_parameter` | 设置 AnimationTree 参数 |
| `add_state_machine_state` | 向状态机添加状态 |

### 状态机工具（3 个）
| 工具 | 描述 |
|------|------|
| `remove_state_machine_state` | 从状态机移除状态 |
| `add_state_machine_transition` | 添加状态间转换 |
| `remove_state_machine_transition` | 移除状态转换 |

### 混合树工具（1 个）
| 工具 | 描述 |
|------|------|
| `set_blend_tree_node` | 配置混合树节点 |

### 分析与搜索工具（4 个）
| 工具 | 描述 |
|------|------|
| `analyze_scene_complexity` | 分析场景性能 |
| `analyze_signal_flow` | 映射信号连接 |
| `find_unused_resources` | 查找未引用资源 |
| `get_project_statistics` | 获取项目级统计信息 |

### 测试与 QA 工具（6 个）
| 工具 | 描述 |
|------|------|
| `run_test_scenario` | 运行自动化测试场景 |
| `assert_node_state` | 断言节点属性值 |
| `assert_screen_text` | 检查屏幕上的文本 |
| `compare_screenshots` | 比较两张截图 |
| `run_stress_test` | 运行性能压力测试 |
| `get_test_report` | 获取测试结果报告 |

## 核心特性

- **UndoRedo 集成**：所有节点/属性操作支持 Ctrl+Z 撤销
- **智能类型解析**：`"Vector2(100, 200)"`、`"#ff0000"`、`"Color(1,0,0)"` 自动转换
- **自动重连**：指数退避重连（1秒 → 2秒 → 4秒 ... → 60秒上限）
- **心跳保活**：10秒 ping/pong 维持连接
- **友好的错误提示**：错误响应包含下一步操作建议

## 竞品对比

### 工具数量

| 类别 | Godot MCP Pro | GDAI MCP ($19) | tomyud1 (免费) | Dokujaa (免费) | Coding-Solo (免费) | ee0pdt (免费) | bradypp (免费) |
|------|:---:|:---:|:---:|:---:|:---:|:---:|:---:|
| 项目 | 7 | 5 | 4 | 0 | 2 | 2 | 2 |
| 场景 | 9 | 8 | 11 | 9 | 3 | 4 | 5 |
| 节点 | **14** | 8 | 0 | 8 | 2 | 3 | 0 |
| 脚本 | **8** | 5 | 6 | 4 | 0 | 5 | 0 |
| 编辑器 | **9** | 5 | 1 | 5 | 1 | 3 | 2 |
| 输入 | **7** | 2 | 0 | 0 | 0 | 0 | 0 |
| 运行时 | **19** | 0 | 0 | 0 | 0 | 0 | 0 |
| 动画 | **6** | 0 | 0 | 0 | 0 | 0 | 0 |
| 瓦片地图 | **6** | 0 | 0 | 0 | 0 | 0 | 0 |
| 主题/UI | **6** | 0 | 0 | 0 | 0 | 0 | 0 |
| 性能分析 | **2** | 0 | 0 | 0 | 0 | 0 | 0 |
| 批量/重构 | **8** | 0 | 0 | 0 | 0 | 0 | 0 |
| 着色器 | **6** | 0 | 0 | 0 | 0 | 0 | 0 |
| 导出 | **3** | 0 | 0 | 0 | 0 | 0 | 0 |
| 资源 | **6** | 0 | 0 | 0 | 0 | 0 | 0 |
| 物理 | **6** | 0 | 0 | 0 | 0 | 0 | 0 |
| 3D 场景 | **6** | 0 | 0 | 0 | 0 | 0 | 0 |
| 粒子 | **5** | 0 | 0 | 0 | 0 | 0 | 0 |
| 导航 | **6** | 0 | 0 | 0 | 0 | 0 | 0 |
| 音频 | **6** | 0 | 0 | 0 | 0 | 0 | 0 |
| 动画树 | **4** | 0 | 0 | 0 | 0 | 0 | 0 |
| 状态机 | **3** | 0 | 0 | 0 | 0 | 0 | 0 |
| 混合树 | **1** | 0 | 0 | 0 | 0 | 0 | 0 |
| 分析 | **4** | 0 | 0 | 0 | 0 | 0 | 0 |
| 测试/QA | **6** | 0 | 0 | 0 | 0 | 0 | 0 |
| 资源/AI | 0 | 0 | 1 | 6 | 0 | 0 | 0 |
| 材质 | 0 | 0 | 0 | 2 | 0 | 0 | 0 |
| 其他 | 0 | 0 | 9 | 5 | 5 | 2 | 1 |
| Android 部署 | **3** | 0 | 0 | 0 | 0 | 0 | 0 |
| **总计** | **172** | ~30 | **32** | **39** | **13** | **19** | **10** |

### 功能矩阵

| 功能 | Godot MCP Pro | GDAI MCP ($19) | tomyud1 (免费) | Dokujaa (免费) | Coding-Solo (免费) |
|------|:---:|:---:|:---:|:---:|:---:|
| **连接方式** | WebSocket（实时） | stdio（Python） | WebSocket | TCP Socket | Headless CLI |
| **撤销/重做** | 支持 | 支持 | 不支持 | 不支持 | 不支持 |
| **JSON-RPC 2.0** | 支持 | 自定义 | 自定义 | 自定义 | 不适用 |
| **自动重连** | 支持（指数退避） | 不适用 | 不支持 | 不支持 | 不适用 |
| **心跳保活** | 支持（10秒 ping/pong） | 不支持 | 不支持 | 不支持 | 不支持 |
| **错误建议** | 支持（上下文提示） | 不支持 | 不支持 | 不支持 | 不支持 |
| **截图捕获** | 支持（编辑器+游戏） | 支持 | 不支持 | 不支持 | 不支持 |
| **游戏输入模拟** | 支持（按键/鼠标/动作/序列） | 支持（基础） | 不支持 | 不支持 | 不支持 |
| **运行时检查** | 支持（场景树+属性+监视） | 不支持 | 不支持 | 不支持 | 不支持 |
| **信号管理** | 支持（连接/断开/检查） | 不支持 | 不支持 | 不支持 | 不支持 |
| **浏览器可视化** | 不支持 | 不支持 | 支持 | 不支持 | 不支持 |
| **AI 3D 网格生成** | 不支持 | 不支持 | 不支持 | 支持（Meshy API） | 不支持 |

### 独家类别（竞争对手均不具备）

| 类别 | 工具数量 | 重要性 |
|------|---------|--------|
| **动画** | 6 个 | 程序化创建动画、添加轨道、设置关键帧 |
| **瓦片地图** | 6 个 | 设置单元格、填充矩形、查询瓦片数据 — 2D 关卡设计必备 |
| **主题/UI** | 6 个 | StyleBox、颜色、字体 — 无需手动编辑即可构建 UI 主题 |
| **性能分析** | 2 个 | FPS、内存、绘制调用、物理 — 性能监控 |
| **批量/重构** | 8 个 | 按类型查找、批量属性更改、跨场景更新、依赖分析 |
| **着色器** | 6 个 | 创建/编辑着色器、分配材质、设置参数 |
| **导出** | 3 个 | 列出预设、获取导出命令、检查模板 |
| **物理** | 6 个 | 设置碰撞形状、物理体、射线检测和层管理 |
| **3D 场景** | 6 个 | 添加网格、相机、灯光、环境、GridMap 支持 |
| **粒子** | 5 个 | 使用自定义材质、预设和渐变创建粒子 |
| **导航** | 6 个 | 配置导航区域、代理、寻路、烘焙 |
| **音频** | 6 个 | 完整的音频总线系统、效果、播放器、实时管理 |
| **动画树** | 4 个 | 使用转换和混合树构建状态机 |
| **状态机** | 3 个 | 复杂动画的高级状态机管理 |
| **测试/QA** | 6 个 | 自动化测试、断言、压力测试、截图比较 |
| **运行时** | 19 个 | 运行时检查和控制游戏：检查、录制、回放、导航 |

### 架构优势

| 方面 | Godot MCP Pro | 典型竞争对手 |
|------|--------------|------------|
| **协议** | JSON-RPC 2.0（标准、可扩展） | 自定义 JSON 或基于 CLI |
| **连接** | 带心跳的持久 WebSocket | 每命令子进程或原始 TCP |
| **可靠性** | 指数退避自动重连（1秒→60秒） | 需要手动重连 |
| **类型安全** | 智能类型解析（Vector2、Color、Rect2、十六进制颜色） | 仅限字符串或有限类型 |
| **错误处理** | 结构化错误，含代码 + 建议 | 通用错误消息 |
| **撤销支持** | 所有变更通过 UndoRedo 系统 | 直接修改（无撤销） |
| **端口管理** | 自动扫描 6505-6509 端口 | 固定端口，可能冲突 |
| **内存占用** | ~8–18 MB（Go 二进制） | ~50–120 MB（Node.js） |
| **依赖** | 零外部依赖 | 50+ npm 包或 Python 库 |

## 许可证

专有软件 — 详见 [LICENSE](LICENSE)。购买包含终身更新。
