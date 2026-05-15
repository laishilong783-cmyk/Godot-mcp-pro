package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterShaderTools registers shader tools.
func RegisterShaderTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "create_shader",
		"Create a new shader file with a template or custom content",
		map[string]any{
			"path":        strProp("Shader file path (e.g. res://shaders/my_shader.gdshader)"),
			"shader_type": optStrProp("Shader type: spatial, canvas_item, particles, sky, fog"),
			"content":     optStrProp("Custom shader content (if not using template)"),
		}, []string{"path"})

	registerSimple(server, godotConn, "read_shader",
		"Read the content of a shader file",
		map[string]any{
			"path": strProp("Shader file path"),
		}, []string{"path"})

	registerSimple(server, godotConn, "edit_shader",
		"Edit a shader file using full replacement or search-and-replace",
		map[string]any{
			"path":         strProp("Shader file path"),
			"content":      optStrProp("New full content (if replacing)"),
			"replacements": arrayProp("Array of search-and-replace operations", map[string]any{"type": "object", "properties": map[string]any{"search": strProp("Text to find"), "replace": strProp("Text to replace with")}, "required": []string{"search", "replace"}}),
		}, []string{"path"})

	registerSimple(server, godotConn, "assign_shader_material",
		"Create a ShaderMaterial from a shader file and assign it to a node",
		map[string]any{
			"node_path":   strProp("Path to the target node"),
			"shader_path": strProp("Path to the .gdshader file"),
		}, []string{"node_path", "shader_path"})

	registerSimple(server, godotConn, "set_shader_param",
		"Set a shader parameter (uniform) on a node's ShaderMaterial",
		map[string]any{
			"node_path": strProp("Path to the node with ShaderMaterial"),
			"param":     strProp("Parameter name"),
			"value":     unionProp("Parameter value. Strings auto-parsed for Vector2, Color, etc.", strProp("String value"), numProp("Number value"), boolProp("Boolean value")),
		}, []string{"node_path", "param", "value"})

	registerSimple(server, godotConn, "get_shader_params",
		"Get all shader parameters and their current values from a node's ShaderMaterial",
		map[string]any{
			"node_path": strProp("Path to the node with ShaderMaterial"),
		}, []string{"node_path"})
}
