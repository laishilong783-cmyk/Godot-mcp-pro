package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterPhysicsTools registers physics-related tools.
func RegisterPhysicsTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "setup_physics_body",
		"Configure physics body properties",
		map[string]any{
			"node_path":      strProp("Path to the physics body node"),
			"mass":           optStrProp("Mass value"),
			"gravity_scale":  optStrProp("Gravity scale"),
			"linear_damp":    optStrProp("Linear damping"),
			"angular_damp":   optStrProp("Angular damping"),
			"freeze":         boolProp("Freeze the body (default: false)"),
			"freeze_mode":    optStrProp("Freeze mode: static or kinematic"),
			"max_contacts":   intProp("Max reported contacts (default: 1)"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "setup_collision",
		"Add collision shapes to nodes",
		map[string]any{
			"node_path":    strProp("Path to the target node"),
			"shape_type":   strProp("Shape type: rectangle, circle, capsule, sphere, box, cylinder, convex_polygon, concave_polygon"),
			"size":         optStrProp("Shape size as Vector2 or Vector3"),
			"position":     optStrProp("Shape local position"),
			"rotation":     optStrProp("Shape local rotation"),
			"one_way":      boolProp("One-way collision (default: false)"),
			"margin":       optStrProp("Collision margin"),
		}, []string{"node_path", "shape_type"})

	registerSimple(server, godotConn, "set_physics_layers",
		"Set collision layer and mask",
		map[string]any{
			"node_path": strProp("Path to the node"),
			"layer":     optStrProp("Collision layer (1-32 or bitmask)"),
			"mask":      optStrProp("Collision mask (1-32 or bitmask)"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "get_physics_layers",
		"Get collision layer and mask info",
		map[string]any{
			"node_path": strProp("Path to the node"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "get_collision_info",
		"Get collision shape details",
		map[string]any{
			"node_path": strProp("Path to the collision shape or body node"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "add_raycast",
		"Add a RayCast2D or RayCast3D node",
		map[string]any{
			"parent_path": strProp("Parent node path"),
			"name":        optStrProp("Node name"),
			"target":      strProp("Target position Vector2 or Vector3"),
			"collision_mask": optStrProp("Collision mask"),
		}, []string{"parent_path", "target"})
}
