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
			"floor_stop_on_slope":      boolProp("CharacterBody: stop on slopes when not moving"),
			"floor_max_angle":          optNumProp("Floor max angle in degrees (CharacterBody, default: 45)"),
			"floor_snap_length":        optNumProp("Floor snap length (CharacterBody, default: 1.0)"),
			"slide_on_ceiling":         boolProp("Slide on ceiling (CharacterBody, default: true)"),
			"wall_min_slide_angle":     optNumProp("Wall min slide angle in degrees (CharacterBody, default: 15)"),
			"max_slides":               optNumProp("Max slides per frame (CharacterBody, default: 4)"),
			"continuous_cd":            unionProp("RigidBody: continuous collision detection. 2D: 'disabled'/'cast_ray'/'cast_shape'. 3D: true/false", strProp("CCD mode string"), boolProp("CCD enabled")),
			"contact_monitor":          boolProp("Enable contact monitoring (RigidBody, default: false)"),
			"max_contacts_reported":    optNumProp("Max contacts reported (RigidBody, default: 1)"),
			"mass":                     optNumProp("RigidBody: mass in kg (default: 1)"),
			"gravity_scale":            optNumProp("Gravity scale (RigidBody)"),
			"linear_damp":              optNumProp("Linear damping (RigidBody)"),
			"angular_damp":             optNumProp("Angular damping (RigidBody)"),
			"freeze":                   boolProp("Freeze the body (RigidBody, default: false)"),
			"freeze_mode":              optStrProp("Freeze mode: static or kinematic (RigidBody)"),
		}, []string{"node_path"})

	registerSimple(server, godotConn, "setup_collision",
		"Add a CollisionShape2D/3D child to a physics body or area node",
		map[string]any{
			"node_path":         strProp("Path to the target node (parent for the collision shape)"),
			"shape":             strProp("Shape type: rectangle, circle, capsule, sphere, box, cylinder, convex_polygon, concave_polygon"),
			"dimension":         optStrProp("Dimension override: 2d or 3d (auto-detected from parent if omitted)"),
			"width":             optNumProp("Width (rectangle/box)"),
			"height":            optNumProp("Height (rectangle/box/capsule/cylinder)"),
			"radius":            optNumProp("Radius (circle/sphere/capsule/cylinder)"),
			"depth":             optNumProp("Depth (box, default: 1.0)"),
			"points":            arrayProp("Convex polygon points as [[x,y],...] for 2D or [[x,y,z],...] for 3D", arrayProp("Coordinate pair", numProp(""))),
			"disabled":          boolProp("Disable collision (default: false)"),
			"one_way_collision": boolProp("One-way collision (default: false)"),
			"ax":                optNumProp("One-way collision arrow x direction"),
			"ay":                optNumProp("One-way collision arrow y direction"),
			"bx":                optNumProp("One-way collision arrow x direction (alternative)"),
			"by":                optNumProp("One-way collision arrow y direction (alternative)"),
		}, []string{"node_path", "shape"})

	registerSimple(server, godotConn, "set_physics_layers",
		"Set collision layer and/or mask on a physics body or area node",
		map[string]any{
			"node_path":       strProp("Path to the node"),
			"collision_layer": unionProp("Collision layer: bitmask integer or array of layer numbers [1,3,5]", numProp("Bitmask integer"), arrayProp("Array of layer numbers", numProp(""))),
			"collision_mask":  unionProp("Collision mask: bitmask integer or array of layer numbers [1,2,4]", numProp("Bitmask integer"), arrayProp("Array of layer numbers", numProp(""))),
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
			"target_x":           optNumProp("Target X coordinate"),
			"target_y":           optNumProp("Target Y coordinate"),
			"target_z":           optNumProp("Target Z coordinate (3D only)"),
			"dimension":          optStrProp("Dimension override: 2d or 3d (auto-detected from parent)"),
			"enabled":            boolProp("Enable raycast (default: true)"),
			"collide_with_bodies": boolProp("Collide with bodies (default: true)"),
			"collide_with_areas":  boolProp("Collide with areas (default: false)"),
			"hit_from_inside":     boolProp("Hit from inside (default: false)"),
			"collision_mask":      optNumProp("Collision mask bitmask (default: 1)"),
			"name":                optStrProp("Node name (default: RayCast2D/RayCast3D)"),
		}, []string{"node_path"})
}
