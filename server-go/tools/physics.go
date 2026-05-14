package tools

import (
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
)

// RegisterPhysicsTools registers physics-related tools.
func RegisterPhysicsTools(server *mcp.Server, godotConn *godot.GodotConnection) {
	registerSimple(server, godotConn, "setup_physics_body",
		"Configure physics body properties (CharacterBody2D/3D, RigidBody2D/3D, StaticBody2D/3D)",
		map[string]any{
			"node_path":                strProp("Path to the physics body node"),
			"motion_mode":              optStrProp("Motion mode: grounded, floating (CharacterBody only)"),
			"floor_stop_on_slope":      boolProp("Stop on slope (CharacterBody, default: true)"),
			"floor_max_angle":          optStrProp("Floor max angle in degrees (CharacterBody, default: 45)"),
			"floor_snap_length":        optStrProp("Floor snap length (CharacterBody, default: 1.0)"),
			"slide_on_ceiling":         boolProp("Slide on ceiling (CharacterBody, default: true)"),
			"wall_min_slide_angle":     optStrProp("Wall min slide angle in degrees (CharacterBody, default: 15)"),
			"max_slides":               optStrProp("Max slides per frame (CharacterBody, default: 4)"),
			"continuous_cd":            boolProp("Continuous collision detection (RigidBody, default: false)"),
			"contact_monitor":          boolProp("Enable contact monitoring (RigidBody, default: false)"),
			"max_contacts_reported":    optStrProp("Max contacts reported (RigidBody, default: 1)"),
			"physics_material_override": optStrProp("PhysicsMaterial override path"),
			"mass":                     optStrProp("Mass value (RigidBody)"),
			"gravity_scale":            optStrProp("Gravity scale (RigidBody)"),
			"linear_damp":              optStrProp("Linear damping (RigidBody)"),
			"angular_damp":             optStrProp("Angular damping (RigidBody)"),
			"freeze":                   boolProp("Freeze the body (RigidBody, default: false)"),
			"freeze_mode":              optStrProp("Freeze mode: static or kinematic (RigidBody)"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "setup_collision",
		"Add a CollisionShape2D/3D child to a physics body or area node",
		map[string]any{
			"node_path":         strProp("Path to the target node (parent for the collision shape)"),
			"shape":             strProp("Shape type: rectangle, circle, capsule, sphere, box, cylinder, convex_polygon, concave_polygon"),
			"dimension":         optStrProp("Dimension override: 2d or 3d (auto-detected from parent if omitted)"),
			"width":             optStrProp("Width (rectangle/box)"),
			"height":            optStrProp("Height (rectangle/box/capsule/cylinder)"),
			"radius":            optStrProp("Radius (circle/sphere/capsule/cylinder)"),
			"depth":             optStrProp("Depth (box, default: 1.0)"),
			"points":            arrayProp("Polygon points (convex_polygon only)", recordProp("Point {x, y}")),
			"disabled":          boolProp("Disable collision (default: false)"),
			"one_way_collision": boolProp("One-way collision (default: false)"),
			"ax":                optStrProp("One-way collision arrow x direction"),
			"ay":                optStrProp("One-way collision arrow y direction"),
		}, []string{"node_path", "shape"})

	registerSimple(server, godotConn, "set_physics_layers",
		"Set collision layer and/or mask on a physics body or area node",
		map[string]any{
			"node_path":       strProp("Path to the node"),
			"collision_layer": optStrProp("Collision layer bitmask or array of layer numbers (1-32)"),
			"collision_mask":  optStrProp("Collision mask bitmask or array of layer numbers (1-32)"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "get_physics_layers",
		"Get collision layer and mask info",
		map[string]any{
			"node_path": strProp("Path to the node"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "get_collision_info",
		"Get detailed collision information for a node",
		map[string]any{
			"node_path":       strProp("Path to the collision shape or body node"),
			"include_children": boolProp("Include child collision shapes (default: true)"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "add_raycast",
		"Add a RayCast2D/3D child node for collision detection",
		map[string]any{
			"node_path":          strProp("Path to the parent node"),
			"target_x":           optStrProp("Target X coordinate"),
			"target_y":           optStrProp("Target Y coordinate"),
			"target_z":           optStrProp("Target Z coordinate (3D only)"),
			"dimension":          optStrProp("Dimension override: 2d or 3d (auto-detected from parent)"),
			"enabled":            boolProp("Enable raycast (default: true)"),
			"collide_with_bodies": boolProp("Collide with bodies (default: true)"),
			"collide_with_areas":  boolProp("Collide with areas (default: false)"),
			"hit_from_inside":     boolProp("Hit from inside (default: false)"),
		}, []string{"node_path"})
}
