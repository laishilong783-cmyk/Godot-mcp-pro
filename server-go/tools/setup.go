package tools

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func RunSetup(args []string) {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Println("godot-mcp-setup")
		fmt.Println("Usage: godot-mcp-pro setup <command>")
		fmt.Println("Commands: install, configure, doctor, check-update")
		os.Exit(0)
	}
	cmd := args[0]
	switch cmd {
	case "install":
		cmdInstall()
	case "configure":
		cmdConfigure()
	case "doctor":
		cmdDoctor()
	case "check-update":
		fmt.Println("Current version: 1.13.1")
	case "--version", "-v":
		fmt.Println("1.13.1")
	default:
		fmt.Fprintf(os.Stderr, "Unknown: %s\n", cmd)
		os.Exit(1)
	}
}

func getExeDir() string {
	ex, err := os.Executable()
	if err != nil {
		ex, _ = filepath.Abs(".")
	}
	return filepath.Dir(ex)
}

func cmdInstall() {
	dir := getExeDir()
	fmt.Println("Building server...")
	name := "godot-mcp-pro"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	out := filepath.Join(dir, name)
	if b, err := exec.Command("go", "build", "-o", out, ".").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "Build failed:\n%s\n", string(b))
		os.Exit(1)
	}
	fmt.Printf("Built: %s\n", out)
}

func cmdConfigure() {
	dir := getExeDir()
	name := "godot-mcp-pro"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	serverPath := filepath.Join(dir, name)
	if _, err := os.Stat(serverPath); os.IsNotExist(err) {
		fmt.Fprintln(os.Stderr, "Server not built. Run setup install first.")
		os.Exit(1)
	}
	serverPath = filepath.ToSlash(serverPath)
	home := os.Getenv("HOME")
	if home == "" {
		home = os.Getenv("USERPROFILE")
	}
	cwd, _ := os.Getwd()

	type info struct {
		name       string
		configPath string
		configKey  string
	}
	candidates := []info{
		{name: "Claude Code", configPath: filepath.Join(cwd, ".mcp.json"), configKey: "godot-mcp-pro"},
		{name: "Cursor", configPath: filepath.Join(cwd, ".cursor", "mcp.json"), configKey: "godot-mcp-pro"},
		{name: "Windsurf", configPath: filepath.Join(cwd, ".windsurf", "mcp.json"), configKey: "godot-mcp-pro"},
	}
	if runtime.GOOS == "windows" {
		candidates = append(candidates, info{name: "Claude Desktop", configPath: filepath.Join(home, "AppData", "Roaming", "Claude", "claude_desktop_config.json"), configKey: "godot-mcp-pro"})
	} else if runtime.GOOS == "darwin" {
		candidates = append(candidates, info{name: "Claude Desktop", configPath: filepath.Join(home, "Library", "Application Support", "Claude", "claude_desktop_config.json"), configKey: "godot-mcp-pro"})
	} else {
		candidates = append(candidates, info{name: "Claude Desktop", configPath: filepath.Join(home, ".config", "claude", "claude_desktop_config.json"), configKey: "godot-mcp-pro"})
	}

	for _, c := range candidates {
		if _, err := os.Stat(c.configPath); err == nil {
			fmt.Printf("Found: %s\n", c.configPath)
		}
	}
	target := candidates[0]
	entry := map[string]any{"command": serverPath, "args": []string{}}
	var config map[string]any
	if data, err := os.ReadFile(target.configPath); err == nil {
		json.Unmarshal(data, &config)
	}
	if config == nil {
		config = make(map[string]any)
	}
	servers, _ := config["mcpServers"].(map[string]any)
	if servers == nil {
		servers = make(map[string]any)
		config["mcpServers"] = servers
	}
	servers[target.configKey] = entry
	os.MkdirAll(filepath.Dir(target.configPath), 0755)
	data, _ := json.MarshalIndent(config, "", "  ")
	os.WriteFile(target.configPath, append(data, byte(10)), 0644)
	fmt.Printf("Wrote: %s\n", target.configPath)
}

func cmdDoctor() {
	fmt.Println("Environment Check")
	goVer, _ := exec.Command("go", "version").CombinedOutput()
	fmt.Printf("Go: %s\n", strings.TrimSpace(string(goVer)))
	name := "godot-mcp-pro"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if _, err := os.Stat(filepath.Join(getExeDir(), name)); err == nil {
		fmt.Println("Server: built")
	} else {
		fmt.Println("Server: not built")
	}
	fmt.Println("Version: 1.13.1")
}
