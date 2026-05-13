package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterThemeTools registers theme and UI tools.
func RegisterThemeTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "create_theme",
		"Create a Theme resource file",
		map[string]any{
			"path": strProp("Theme resource path (e.g. res://ui/my_theme.tres)"),
		}, []string{"path"})

	registerSimple(server, godotConn, "set_theme_color",
		"Set a theme color override",
		map[string]any{
			"node_path": strProp("Path to the Control node"),
			"name":      strProp("Color name (e.g. font_color, font_hover_color)"),
			"color":     strProp("Color value"),
		}, []string{"node_path", "name", "color"})

	registerSimple(server, godotConn, "set_theme_constant",
		"Set a theme constant override",
		map[string]any{
			"node_path": strProp("Path to the Control node"),
			"name":      strProp("Constant name (e.g. margin, separation)"),
			"value":     intProp("Constant value"),
		}, []string{"node_path", "name", "value"})

	registerSimple(server, godotConn, "set_theme_font_size",
		"Set a theme font size override",
		map[string]any{
			"node_path": strProp("Path to the Control node"),
			"name":      strProp("Font size name (e.g. font_size)"),
			"size":      intProp("Font size value"),
		}, []string{"node_path", "name", "size"})

	registerSimple(server, godotConn, "set_theme_stylebox",
		"Set a StyleBoxFlat override",
		map[string]any{
			"node_path":  strProp("Path to the Control node"),
			"name":       strProp("StyleBox name (e.g. normal, hover, pressed)"),
			"properties": recordProp("StyleBox properties {bg_color, border_color, border_width, corner_radius, etc.}"),
		}, []string{"node_path", "name", "properties"})

	registerSimple(server, godotConn, "setup_control",
		"Configure a Control or Container node layout in one call",
		map[string]any{
			"node_path":     strProp("Path to the Control node"),
			"anchor_preset": optStrProp("Anchor preset name"),
			"min_size":      optStrProp("Minimum size as Vector2(w, h)"),
			"size_flags_h":  optStrProp("Horizontal size flags"),
			"size_flags_v":  optStrProp("Vertical size flags"),
			"margins":       recordProp("Margin overrides"),
			"separation":    intProp("Container separation"),
			"grow_h":        optStrProp("Horizontal grow direction"),
			"grow_v":        optStrProp("Vertical grow direction"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "get_theme_info",
		"Get theme overrides info for a node",
		map[string]any{
			"node_path": strProp("Path to the Control node"),
		}, []string{"node_path"})
}
