package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/godot-mcp-pro/server/godot"
)

const (
	cliBasePort    = 6510
	cliMaxPort     = 6514
	connectTimeout = 10 * time.Second
	commandTimeout = 30 * time.Second
)

type CommandDef struct {
	Description string
	Args        map[string]string
	Required    []string
	Method      string
}

type GroupDef struct {
	Description string
	Commands    map[string]CommandDef
}

var commands = map[string]GroupDef{
	"project": {
		Description: "Project info, files, and settings",
		Commands: map[string]CommandDef{
			"info":        {Description: "Get project metadata", Method: "get_project_info"},
			"files":       {Description: "List project file tree", Method: "get_filesystem_tree", Args: map[string]string{"path": "Root path", "filter": "Glob filter"}},
			"search":      {Description: "Search for files", Method: "search_files", Args: map[string]string{"query": "Search query", "path": "Directory", "file_type": "Extension filter"}, Required: []string{"query"}},
			"grep":        {Description: "Search inside files", Method: "search_in_files", Args: map[string]string{"query": "Pattern", "path": "Directory", "file_type": "Extension filter"}, Required: []string{"query"}},
			"get-setting": {Description: "Get project settings", Method: "get_project_settings", Args: map[string]string{"category": "Category filter"}},
			"set-setting": {Description: "Set project setting", Method: "set_project_setting", Args: map[string]string{"setting": "Setting path", "value": "Value"}, Required: []string{"setting", "value"}},
		},
	},
	"scene": {
		Description: "Scene tree and scene management",
		Commands: map[string]CommandDef{
			"tree":     {Description: "Get current scene tree", Method: "get_scene_tree", Args: map[string]string{"max_depth": "Max depth"}},
			"create":   {Description: "Create a new scene", Method: "create_scene", Args: map[string]string{"path": "Scene path", "root_type": "Root type", "root_name": "Root name"}, Required: []string{"path"}},
			"open":     {Description: "Open a scene", Method: "open_scene", Args: map[string]string{"path": "Scene path"}, Required: []string{"path"}},
			"save":     {Description: "Save current scene", Method: "save_scene", Args: map[string]string{"path": "Save path"}},
			"play":     {Description: "Run scene", Method: "play_scene", Args: map[string]string{"mode": "main/current/path"}},
			"stop":     {Description: "Stop running scene", Method: "stop_scene"},
			"content":  {Description: "Get scene file content", Method: "get_scene_file_content", Args: map[string]string{"path": "Scene path"}, Required: []string{"path"}},
			"exports":  {Description: "Get exported variables", Method: "get_scene_exports", Args: map[string]string{"path": "Scene path"}, Required: []string{"path"}},
			"delete":   {Description: "Delete scene file", Method: "delete_scene", Args: map[string]string{"path": "Scene path"}, Required: []string{"path"}},
			"instance": {Description: "Instance a scene", Method: "add_scene_instance", Args: map[string]string{"scene_path": "Scene path", "parent_path": "Parent path", "name": "Instance name"}, Required: []string{"scene_path"}},
		},
	},
	"node": {
		Description: "Add, modify, and delete scene nodes",
		Commands: map[string]CommandDef{
			"add":       {Description: "Add a node", Method: "add_node", Args: map[string]string{"type": "Node type", "name": "Node name", "parent_path": "Parent path"}, Required: []string{"type"}},
			"delete":    {Description: "Delete a node", Method: "delete_node", Args: map[string]string{"node_path": "Node path"}, Required: []string{"node_path"}},
			"get":       {Description: "Get node properties", Method: "get_node_properties", Args: map[string]string{"node_path": "Node path"}, Required: []string{"node_path"}},
			"set":       {Description: "Set node property", Method: "update_property", Args: map[string]string{"node_path": "Node path", "property": "Property", "value": "Value"}, Required: []string{"node_path", "property", "value"}},
			"duplicate": {Description: "Duplicate a node", Method: "duplicate_node", Args: map[string]string{"node_path": "Node path", "name": "New name"}, Required: []string{"node_path"}},
			"move":      {Description: "Move/reparent a node", Method: "move_node", Args: map[string]string{"node_path": "Node path", "new_parent_path": "New parent"}, Required: []string{"node_path", "new_parent_path"}},
			"rename":    {Description: "Rename a node", Method: "rename_node", Args: map[string]string{"node_path": "Node path", "new_name": "New name"}, Required: []string{"node_path", "new_name"}},
			"connect":   {Description: "Connect signal", Method: "connect_signal", Args: map[string]string{"source_path": "Source", "signal_name": "Signal", "target_path": "Target", "method_name": "Method"}, Required: []string{"source_path", "signal_name", "target_path", "method_name"}},
			"groups":    {Description: "Get node groups", Method: "get_node_groups", Args: map[string]string{"node_path": "Node path"}, Required: []string{"node_path"}},
		},
	},
	"script": {
		Description: "Read, create, and edit GDScript/C# files",
		Commands: map[string]CommandDef{
			"read":     {Description: "Read script", Method: "read_script", Args: map[string]string{"path": "Script path"}, Required: []string{"path"}},
			"create":   {Description: "Create script", Method: "create_script", Args: map[string]string{"path": "Path", "content": "Content", "base_type": "Base type"}, Required: []string{"path", "content"}},
			"edit":     {Description: "Edit script", Method: "edit_script", Args: map[string]string{"path": "Path", "content": "Content", "start_line": "Start", "end_line": "End"}, Required: []string{"path", "content"}},
			"attach":   {Description: "Attach script to node", Method: "attach_script", Args: map[string]string{"node_path": "Node", "script_path": "Script"}, Required: []string{"node_path", "script_path"}},
			"validate": {Description: "Validate script", Method: "validate_script", Args: map[string]string{"path": "Script path"}, Required: []string{"path"}},
			"list":     {Description: "List all scripts", Method: "list_scripts"},
		},
	},
	"editor": {
		Description: "Editor state, errors, screenshots, and utilities",
		Commands: map[string]CommandDef{
			"errors":            {Description: "Get editor errors", Method: "get_editor_errors"},
			"log":               {Description: "Get editor output log", Method: "get_output_log", Args: map[string]string{"lines": "Number of lines"}},
			"screenshot":        {Description: "Game screenshot", Method: "get_game_screenshot"},
			"editor-screenshot": {Description: "Editor screenshot", Method: "get_editor_screenshot"},
			"exec":              {Description: "Execute GDScript in editor", Method: "execute_editor_script", Args: map[string]string{"code": "GDScript code"}, Required: []string{"code"}},
			"signals":           {Description: "Get node signals", Method: "get_signals", Args: map[string]string{"node_path": "Node path"}, Required: []string{"node_path"}},
			"reload":            {Description: "Reload project", Method: "reload_project"},
		},
	},
	"input": {
		Description: "Simulate keyboard, mouse, and input actions",
		Commands: map[string]CommandDef{
			"key":    {Description: "Simulate key press", Method: "simulate_key", Args: map[string]string{"key": "Key name", "duration": "Hold duration", "pressed": "true/false"}, Required: []string{"key"}},
			"click":  {Description: "Simulate mouse click", Method: "simulate_mouse_click", Args: map[string]string{"x": "X", "y": "Y", "button": "left/right/middle"}, Required: []string{"x", "y"}},
			"action": {Description: "Simulate input action", Method: "simulate_action", Args: map[string]string{"action": "Action name", "pressed": "true/false", "duration": "Hold duration"}, Required: []string{"action"}},
			"actions": {Description: "List input actions", Method: "get_input_actions"},
		},
	},
	"runtime": {
		Description: "Inspect and control the running game",
		Commands: map[string]CommandDef{
			"tree": {Description: "Get game scene tree", Method: "get_game_scene_tree", Args: map[string]string{"max_depth": "Max depth"}},
			"get":  {Description: "Get node properties in game", Method: "get_game_node_properties", Args: map[string]string{"node_path": "Node path", "properties": "Comma-separated properties"}, Required: []string{"node_path"}},
			"set":  {Description: "Set node property in game", Method: "set_game_node_property", Args: map[string]string{"node_path": "Node path", "property": "Property", "value": "Value"}, Required: []string{"node_path", "property", "value"}},
			"exec": {Description: "Execute GDScript in game", Method: "execute_game_script", Args: map[string]string{"code": "GDScript", "node_path": "Context node"}, Required: []string{"code"}},
			"ui":   {Description: "Find UI elements in game", Method: "find_ui_elements", Args: map[string]string{"type_filter": "Filter by type"}},
		},
	},
}

func isPortFree(port int) bool {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	ln.Close()
	return true
}

func findFreePort(preferred int) int {
	if preferred > 0 && isPortFree(preferred) {
		return preferred
	}
	for p := cliBasePort; p <= cliMaxPort; p++ {
		if isPortFree(p) {
			return p
		}
	}
	return 0
}

func Run(args []string) {
	if len(args) == 0 {
		showMainHelp()
		os.Exit(0)
	}

	groupName := args[0]
	group, ok := commands[groupName]
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown group: %s\n", groupName)
		showMainHelp()
		os.Exit(1)
	}

	if len(args) == 1 {
		showGroupHelp(groupName, group)
		os.Exit(0)
	}

	cmdName := args[1]
	cmd, ok := group.Commands[cmdName]
	if !ok {
		fmt.Fprintf(os.Stderr, "Unknown command: %s %s\n", groupName, cmdName)
		showGroupHelp(groupName, group)
		os.Exit(1)
	}

	// Parse flags
	flags := parseFlags(args[2:])
	if _, ok := flags["help"]; ok {
		showCommandHelp(groupName, cmdName, cmd)
		os.Exit(0)
	}

	// Validate required args
	for _, r := range cmd.Required {
		if _, ok := flags[r]; !ok {
			fmt.Fprintf(os.Stderr, "Missing required option: --%s\n", r)
			showCommandHelp(groupName, cmdName, cmd)
			os.Exit(1)
		}
	}

	// Build params
	params := make(map[string]any)
	for k, v := range flags {
		if k == "port" || k == "help" {
			continue
		}
		params[k] = autoType(v)
	}

	preferredPort := 0
	if p, ok := flags["port"]; ok {
		preferredPort, _ = strconv.Atoi(p)
	}

	port := findFreePort(preferredPort)
	if port == 0 {
		fmt.Fprintf(os.Stderr, "No free ports in range %d-%d\n", cliBasePort, cliMaxPort)
		os.Exit(1)
	}

	// Start WebSocket server and wait for Godot
	fmt.Fprintf(os.Stderr, "Waiting for Godot on port %d...", port)
	client, wss, err := waitForGodot(port)
	if err != nil {
		fmt.Fprintf(os.Stderr, "\n%s\n", err.Error())
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, " connected!\n")

	result, err := sendCommand(client, cmd.Method, params)
	client.Close()
	wss.Close()

	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err.Error())
		os.Exit(1)
	}

	if result != nil {
		switch v := result.(type) {
		case string:
			fmt.Println(v)
		default:
			b, _ := json.MarshalIndent(result, "", "  ")
			fmt.Println(string(b))
		}
	}
}

func parseFlags(args []string) map[string]string {
	flags := make(map[string]string)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if strings.HasPrefix(arg, "--") {
			key := arg[2:]
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
				flags[key] = args[i+1]
				i++
			} else {
				flags[key] = "true"
			}
		}
	}
	return flags
}

func autoType(value string) any {
	if value == "true" {
		return true
	}
	if value == "false" {
		return false
	}
	if value == "null" {
		return nil
	}
	if n, err := strconv.Atoi(value); err == nil {
		return n
	}
	if f, err := strconv.ParseFloat(value, 64); err == nil {
		return f
	}
	if strings.HasPrefix(value, "[") || strings.HasPrefix(value, "{") {
		var out any
		if json.Unmarshal([]byte(value), &out) == nil {
			return out
		}
	}
	return value
}

func waitForGodot(port int) (*godot.WsConn, *http.Server, error) {
	upgrader := godot.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	var client *godot.WsConn

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r)
		if err != nil {
			return
		}
		client = conn
	})

	server := &http.Server{Addr: fmt.Sprintf("127.0.0.1:%d", port), Handler: mux}
	go func() {
		server.ListenAndServe()
	}()

	// Wait for connection
	timeout := time.After(connectTimeout)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			server.Close()
			return nil, nil, fmt.Errorf("Godot plugin did not connect within %v. Make sure Godot editor is running with MCP plugin enabled.", connectTimeout)
		case <-ticker.C:
			if client != nil {
				return client, server, nil
			}
		}
	}
}

func sendCommand(client *godot.WsConn, method string, params map[string]any) (any, error) {
	id := fmt.Sprintf("cli-%d", time.Now().UnixNano())
	req := map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
		"params":  params,
		"id":      id,
	}

	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	if err := client.WriteMessage(1, data); err != nil {
		return nil, err
	}

	client.SetReadDeadline(time.Now().Add(commandTimeout))
	_, respData, err := client.ReadMessage()
	if err != nil {
		return nil, fmt.Errorf("command '%s' timed out after %v", method, commandTimeout)
	}

	var resp struct {
		Result any            `json:"result"`
		Error  map[string]any `json:"error"`
		ID     string         `json:"id"`
	}
	if err := json.Unmarshal(respData, &resp); err != nil {
		return nil, err
	}

	if resp.Error != nil {
		msg, _ := resp.Error["message"].(string)
		return nil, fmt.Errorf("Godot error: %s", msg)
	}

	return resp.Result, nil
}

func showMainHelp() {
	fmt.Println(`godot-cli — Control Godot editor from the command line

Usage: godot-cli <group> <command> [options]

Groups:`)
	for name, group := range commands {
		fmt.Printf("  %-12s %s\n", name, group.Description)
	}
	fmt.Println(`
Options:
  --port <N>   Godot WebSocket port (default: auto-detect 6510-6514)
  --help       Show help for a group or command

Examples:
  godot-cli project info
  godot-cli scene tree
  godot-cli node add --type CharacterBody3D --name Player
  godot-cli script read --path res://player.gd
  godot-cli scene play
  godot-cli input key --key W --duration 0.5`)
}

func showGroupHelp(groupName string, group GroupDef) {
	fmt.Printf("godot-cli %s — %s\n\nCommands:\n", groupName, group.Description)
	for name, cmd := range group.Commands {
		fmt.Printf("  %-18s %s\n", name, cmd.Description)
	}
	fmt.Printf("\nUse: godot-cli %s <command> --help for details\n", groupName)
}

func showCommandHelp(groupName, cmdName string, cmd CommandDef) {
	fmt.Printf("godot-cli %s %s — %s\n", groupName, cmdName, cmd.Description)
	if len(cmd.Args) > 0 {
		fmt.Println("\nOptions:")
		for name, desc := range cmd.Args {
			req := ""
			for _, r := range cmd.Required {
				if r == name {
					req = " (required)"
					break
				}
			}
			fmt.Printf("  --%-16s %s%s\n", name, desc, req)
		}
	}
}

func init() {
	// Ensure we don't buffer output
	bufio.NewWriter(os.Stdout).Flush()
}
