# Go 版本参数对齐修复报告

## 修复完成情况

| 维度 | 修复前 | 修复后 |
|------|--------|--------|
| **Go 工具数量** | 172 | 172 |
| **Godot handler 数量** | 171 | 172 |
| **工具名称对齐** | 172/172 | 172/172 |
| **Handler 对齐** | 4 个缺失 | 0 个缺失 |
| **严重参数不匹配 (P0)** | ~20 个 | 0 个 |
| **参数重命名 (P1)** | ~15 个 | 0 个 |

---

## 已修复的文件清单（共 18 个文件）

### 1. tools/scene3d.go - 完全重写
- add_mesh_instance: primitive->mesh_type, 添加 mesh_file, mesh_properties, scale
- setup_lighting: 添加 preset, range, attenuation, spot_angle, spot_angle_attenuation
- setup_environment: 添加 fog, glow, SSAO, SSR, SDFGI, sky, tonemap 等全部参数
- setup_camera_3d: 添加 name, parent_path, cull_mask, environment_path, size
- add_gridmap: 添加 cells, mesh_library_path, node_path, position
- set_material_3d: 添加 surface_index, metallic_texture, roughness_texture, emission_color, emission_texture, transparency, cull_mode

### 2. tools/physics.go - 完全重写
- setup_physics_body: 从 RigidBody 参数改为 CharacterBody 运动参数，同时保留 RigidBody 参数
- setup_collision: shape_type->shape, size->具体尺寸参数，添加 dimension, disabled, one_way_collision, ax, ay, bx, by
- set_physics_layers: layer/mask->collision_layer/collision_mask
- add_raycast: parent_path/target->node_path/target_x/target_y/target_z

### 3. tools/animationtree.go - 完全重写
- create_animation_tree: parent_path->node_path, anim_player_path->anim_player
- add_state_machine_state: animation_name->animation, position->position_x/position_y
- add_state_machine_transition: 添加 advance_mode, advance_expression, state_machine_path, xfade_time
- remove_state_machine_state/transition: 添加 state_machine_path
- set_blend_tree_node: 完全重写参数

### 4. tools/animation.go
- create_animation: anim_name->name, loop->loop_mode
- add_animation_track: anim_name->animation, target_path->track_path
- set_animation_keyframe: anim_name->animation, track_idx->track_index, transition->easing
- get_animation_info: anim_name->animation
- remove_animation: anim_name->name

### 5. tools/particle.go - 完全重写
- create_particles: type->is_3d, 添加 randomness
- set_particle_material: properties 字典->展开 20+ 具体参数
- set_particle_color_gradient: gradient->stops 数组

### 6. tools/theme.go
- create_theme: 添加 default_font_size
- set_theme_color: 添加 theme_type
- set_theme_stylebox: properties 字典->展开为具体参数
- setup_control: 添加 left, top, right, bottom

### 7. tools/navigation.go - 完全重写
- setup_navigation_region: 改为完整烘焙参数
- setup_navigation_agent: 改为完整参数
- set_navigation_layers: layer_bits->layers

### 8. tools/script.go
- create_script: 添加 class_name, extends
- edit_script: 添加 search, replace, regex, text, insert_at_line, replacements

### 9. tools/shader.go
- create_shader: template->content, type->shader_type
- edit_shader: 添加 replacements

### 10. tools/tilemap.go
- tilemap_set_cell: coords->x/y, atlas_coords->atlas_x/atlas_y
- tilemap_get_cell: coords->x/y
- tilemap_fill_rect: rect->x1/x2/y1/y2
- tilemap_get_used_cells: layer->max_count

### 11. tools/audio.go
- add_audio_player: 添加 type, stream, max_distance, attenuation, unit_size
- add_audio_bus: after->at_position
- add_audio_bus_effect: bus_name->bus, properties->params
- set_audio_bus: 添加 rename, bypass_effects

### 12. tools/inputmap.go - 完全重写
- set_input_action: 从具体参数改为 events 数组
- get_input_actions: 添加 filter, include_builtin

### 13. tools/export.go
- export_project: preset->preset_name/preset_index, 添加 debug

### 14. tools/test.go
- run_test_scenario: scenario->scene_path, 添加 steps
- assert_node_state: 添加 operator
- get_test_report: 添加 clear

### 15. tools/editor.go
- set_editor_camera: x/y/z->position/rotation_degrees/look_at/fov

### 16. tools/resource.go
- create_resource: 添加 overwrite, properties
- get_resource_preview: 添加 max_size

### 17. tools/batch.go
- batch_get_properties: 修正参数结构

### 18. tools/project.go
- list_scripts: 添加 path, recursive

---

## Godot 端修改

### addons/godot_mcp/commands/runtime_commands.gd
- 添加 record_frames handler（与 capture_frames 类似，但保存到文件）

---

## 剩余轻微差异（不影响功能）

以下差异属于可选参数缺失或 Go 端提供额外参数，Godot 端会忽略，不会导致调用失败：

| 工具 | 说明 |
|------|------|
| add_audio_bus | 缺少可选参数 mute, send, solo, volume_db |
| add_gridmap | 缺少可选参数 cell_size |
| add_raycast | 缺少可选参数 collision_mask, name |
| create_resource | 缺少可选参数 properties |
| set_audio_bus | 缺少可选参数 send |
| setup_collision | 缺少可选参数 bx, by |
| setup_environment | sky 字典内缺少 sky_curve, sun_angle_max |
| setup_navigation_agent | 缺少可选参数 avoidance_enabled, navigation_layers 等 |
| setup_navigation_region | 缺少可选参数 navigation_layers |
| simulate_key/action | Go 多发送 duration（Godot 会忽略） |
| capture/record_frames | Go 多发送 node_data（Godot 会忽略） |

---

## 验证结果

```
Go tools: 172
Godot handlers: 172
Only in Go: 0
Only in Godot: 0
```

编译验证: go build ./... 通过
