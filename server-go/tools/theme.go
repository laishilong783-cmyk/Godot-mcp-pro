package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterThemeTools registers theme and UI tools.
func RegisterThemeTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "create_theme",
		"Create a new Theme resource file",
		map[string]any{
			"path":              strProp("Theme resource path (e.g. res://ui/my_theme.tres)"),
			"default_font_size": optNumProp("Default font size"),
		}, []string{"path"})

	registerSimple(server, godotConn, "set_theme_color",
		"Set a theme color override on a Control node",
		map[string]any{
			"node_path":  strProp("Path to the Control node"),
			"theme_type": optStrProp("Theme type name (default: empty for all types)"),
			"name":       strProp("Color name (e.g. font_color, font_hover_color)"),
			"color":      strProp("Color value"),
		}, []string{"node_path", "name", "color"})

	registerSimple(server, godotConn, "set_theme_constant",
		"Set a theme constant override on a Control node",
		map[string]any{
			"node_path": strProp("Path to the Control node"),
			"name":      strProp("Constant name (e.g. margin, separation)"),
			"value":     numProp("Constant value"),
		}, []string{"node_path", "name", "value"})

	registerSimple(server, godotConn, "set_theme_font_size",
		"Set a theme font size override on a Control node",
		map[string]any{
			"node_path": strProp("Path to the Control node"),
			"name":      strProp("Font size name (e.g. font_size)"),
			"size":      numProp("Font size value"),
		}, []string{"node_path", "name", "size"})

	registerSimple(server, godotConn, "set_theme_stylebox",
		"Set a StyleBoxFlat override on a Control node",
		map[string]any{
			"node_path":     strProp("Path to the Control node"),
			"name":          strProp("StyleBox name (e.g. normal, hover, pressed)"),
			"bg_color":      optStrProp("Background color"),
			"border_color":  optStrProp("Border color"),
			"border_width":  optNumProp("Border width (default: 0)"),
			"corner_radius": optNumProp("Corner radius (default: 0)"),
			"padding":       optNumProp("Content padding (default: 0)"),
		}, []string{"node_path", "name"})

	registerSimple(server, godotConn, "setup_control",
		"Configure a Control/Container node's layout properties in one call",
		map[string]any{
			"node_path":     strProp("Path to the Control node"),
			"anchor_preset": optStrProp("Anchor preset name"),
			"min_size":      optStrProp("Minimum size as Vector2(w, h)"),
			"size_flags_h":  optStrProp("Horizontal size flags"),
			"size_flags_v":  optStrProp("Vertical size flags"),
			"margins":       objectProp("Margin overrides for MarginContainer (sets theme constants margin_left/right/top/bottom)", map[string]any{"left": numProp(""), "top": numProp(""), "right": numProp(""), "bottom": numProp("")}, nil),
			"separation":    numProp("Container separation"),
			"grow_h":        optStrProp("Horizontal grow direction"),
			"grow_v":        optStrProp("Vertical grow direction"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "get_theme_info",
		"Get theme information and overrides for a Control node",
		map[string]any{
			"node_path": strProp("Path to the Control node"),
		}, []string{"node_path"})
}
