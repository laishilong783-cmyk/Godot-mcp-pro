package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterTilemapTools registers TileMap/TileMapLayer tools.
func RegisterTilemapTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "tilemap_set_cell",
		"Set a single cell in a TileMapLayer",
		map[string]any{
			"node_path":   strProp("Path to the TileMap or TileMapLayer node"),
			"x":           numProp("Cell X coordinate"),
			"y":           numProp("Cell Y coordinate"),
			"source_id":   numProp("Tile source ID"),
			"atlas_x":     optNumProp("Atlas X coordinate (optional)"),
			"atlas_y":     optNumProp("Atlas Y coordinate (optional)"),
			"alternative": optNumProp("Alternative tile index (default: 0)"),
		}, []string{"node_path", "x", "y"})

	registerSimple(server, godotConn, "tilemap_fill_rect",
		"Fill a rectangular region of a TileMapLayer with tiles",
		map[string]any{
			"node_path":   strProp("Path to the TileMap or TileMapLayer node"),
			"x1":          numProp("Start X coordinate"),
			"y1":          numProp("Start Y coordinate"),
			"x2":          numProp("End X coordinate"),
			"y2":          numProp("End Y coordinate"),
			"source_id":   numProp("Tile source ID"),
			"atlas_x":     optNumProp("Atlas X coordinate"),
			"atlas_y":     optNumProp("Atlas Y coordinate"),
			"alternative": optNumProp("Alternative tile index (default: 0)"),
		}, []string{"node_path", "x1", "y1", "x2", "y2"})

	registerSimple(server, godotConn, "tilemap_get_cell",
		"Get tile data at a specific cell in a TileMapLayer",
		map[string]any{
			"node_path": strProp("Path to the TileMap or TileMapLayer node"),
			"x":         numProp("Cell X coordinate"),
			"y":         numProp("Cell Y coordinate"),
		}, []string{"node_path", "x", "y"})

	registerSimple(server, godotConn, "tilemap_clear",
		"Clear all cells in a TileMapLayer",
		map[string]any{
			"node_path": strProp("Path to the TileMap or TileMapLayer node"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "tilemap_get_info",
		"Get TileMapLayer info and tile set sources",
		map[string]any{
			"node_path": strProp("Path to the TileMap or TileMapLayer node"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "tilemap_get_used_cells",
		"Get a list of used (non-empty) cells in a TileMapLayer",
		map[string]any{
			"node_path": strProp("Path to the TileMap or TileMapLayer node"),
			"max_count": optNumProp("Maximum number of cells to return (default: unlimited)"),
		}, []string{"node_path"})
}
