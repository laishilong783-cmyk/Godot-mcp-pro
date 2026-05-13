package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterTilemapTools registers TileMap/TileMapLayer tools.
func RegisterTilemapTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "tilemap_set_cell",
		"Set a single tile cell",
		map[string]any{
			"node_path":   strProp("Path to the TileMap or TileMapLayer node"),
			"coords":      strProp("Cell coordinates Vector2i"),
			"source_id":   intProp("Tile source ID"),
			"atlas_coords": optStrProp("Atlas coordinates Vector2i (optional)"),
			"alternative_tile": intProp("Alternative tile index (default: 0)"),
			"layer":       intProp("Layer index (default: 0)"),
		}, []string{"node_path", "coords", "source_id"})

	registerSimple(server, godotConn, "tilemap_fill_rect",
		"Fill a rectangular region with tiles",
		map[string]any{
			"node_path":   strProp("Path to the TileMap or TileMapLayer node"),
			"rect":        strProp("Rect2 region to fill"),
			"source_id":   intProp("Tile source ID"),
			"atlas_coords": optStrProp("Atlas coordinates Vector2i"),
			"layer":       intProp("Layer index (default: 0)"),
		}, []string{"node_path", "rect", "source_id"})

	registerSimple(server, godotConn, "tilemap_get_cell",
		"Get tile data at a cell",
		map[string]any{
			"node_path": strProp("Path to the TileMap or TileMapLayer node"),
			"coords":    strProp("Cell coordinates Vector2i"),
			"layer":     intProp("Layer index (default: 0)"),
		}, []string{"node_path", "coords"})

	registerSimple(server, godotConn, "tilemap_clear",
		"Clear all cells in a layer",
		map[string]any{
			"node_path": strProp("Path to the TileMap or TileMapLayer node"),
			"layer":     intProp("Layer index (default: -1 = all layers)"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "tilemap_get_info",
		"Get TileMapLayer info and tile set sources",
		map[string]any{
			"node_path": strProp("Path to the TileMap or TileMapLayer node"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "tilemap_get_used_cells",
		"List all used cells in a layer",
		map[string]any{
			"node_path": strProp("Path to the TileMap or TileMapLayer node"),
			"layer":     intProp("Layer index (default: 0)"),
		}, []string{"node_path"})
}
