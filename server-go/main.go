package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/godot-mcp-pro/server/cli"
	"github.com/godot-mcp-pro/server/godot"
	"github.com/godot-mcp-pro/server/mcp"
	"github.com/godot-mcp-pro/server/tools"
)

func main() {
	// Detect subcommands
	if len(os.Args) > 1 {
		first := os.Args[1]
		if first == "setup" {
			runSetup(os.Args[2:])
			return
		}
		if first != "--minimal" && first != "--lite" && first != "--3d" && first != "--http" && first != "--help" && !strings.HasPrefix(first, "--") {
			if isCliGroup(first) {
				cli.Run(os.Args[1:])
				return
			}
		}
	}

	minimalMode := hasArg("--minimal")
	threeDMode := hasArg("--3d")
	liteMode := hasArg("--lite") || minimalMode || threeDMode
	httpMode := hasArg("--http")
	httpPort := parseIntDefault(argValue("--http-port", os.Getenv("GODOT_MCP_HTTP_PORT")), 8001)

	serverName := "godot-mcp-pro"
	if minimalMode {
		serverName = "godot-mcp-pro-minimal"
	} else if threeDMode {
		serverName = "godot-mcp-pro-3d"
	} else if liteMode {
		serverName = "godot-mcp-pro-lite"
	}

	instructions := tools.LoadInstructions()

	explicitPort := os.Getenv("GODOT_MCP_PORT")
	godotPort := parseIntDefault(explicitPort, 6505)
	godotConn := godot.New(godotPort, explicitPort != "")
	server := mcp.NewServer(serverName, "1.13.1", instructions)

	// Attempt initial connection to Godot (non-blocking)
	go func() {
		if err := godotConn.Connect(); err != nil {
			fmt.Fprintf(os.Stderr, "[MCP] Initial Godot connection failed: %v. Will retry on first command.\n", err)
		}
	}()

	// Core tools (always registered)
	tools.RegisterProjectTools(server, godotConn, minimalMode)
	tools.RegisterSceneTools(server, godotConn, minimalMode)
	tools.RegisterNodeTools(server, godotConn, minimalMode)
	tools.RegisterScriptTools(server, godotConn, minimalMode)
	tools.RegisterEditorTools(server, godotConn, minimalMode)
	tools.RegisterInputTools(server, godotConn, minimalMode)
	tools.RegisterRuntimeTools(server, godotConn, minimalMode)
	tools.RegisterInputMapTools(server, godotConn, minimalMode)

	// 3D-critical tools (registered in FULL and --3d modes)
	if !liteMode || threeDMode {
		tools.RegisterPhysicsTools(server, godotConn)
		tools.RegisterAnimationTreeTools(server, godotConn)
		tools.RegisterNavigationTools(server, godotConn)
	}

	// Extended tools (Full mode only)
	if !liteMode {
		tools.RegisterAnimationTools(server, godotConn)
		tools.RegisterAudioTools(server, godotConn)
		tools.RegisterBatchTools(server, godotConn)
		tools.RegisterExportTools(server, godotConn)
		tools.RegisterParticleTools(server, godotConn)
		tools.RegisterProfilingTools(server, godotConn)
		tools.RegisterResourceTools(server, godotConn)
		tools.RegisterScene3DTools(server, godotConn)
		tools.RegisterShaderTools(server, godotConn)
		tools.RegisterTestTools(server, godotConn)
		tools.RegisterThemeTools(server, godotConn)
		tools.RegisterTilemapTools(server, godotConn)
		tools.RegisterAnalysisTools(server, godotConn)
		tools.RegisterAndroidTools(server, godotConn)
	}

	if minimalMode {
		server.FilterTools(tools.MinimalToolSet)
	}

	modeLabel := ""
	if minimalMode {
		modeLabel = "MINIMAL "
	} else if threeDMode {
		modeLabel = "3D "
	} else if liteMode {
		modeLabel = "LITE "
	}
	if httpMode {
		fmt.Fprintf(os.Stderr, "[MCP] Godot MCP Pro %sstarted (HTTP transport on http://127.0.0.1:%d/mcp)\n", modeLabel, httpPort)
		if err := runHTTP(server, httpPort); err != nil {
			fmt.Fprintf(os.Stderr, "[MCP] Fatal error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	fmt.Fprintf(os.Stderr, "[MCP] Godot MCP Pro %sstarted (stdio transport)\n", modeLabel)
	if err := server.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "[MCP] Fatal error: %v\n", err)
		os.Exit(1)
	}
}

func hasArg(s string) bool {
	for _, a := range os.Args[1:] {
		if a == s {
			return true
		}
	}
	return false
}

func argValue(name, fallback string) string {
	for i, a := range os.Args[1:] {
		if a == name && i+2 <= len(os.Args[1:]) {
			return os.Args[i+2]
		}
	}
	return fallback
}

func parseIntDefault(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[MCP] Invalid integer %q, using %d\n", value, fallback)
		return fallback
	}
	return n
}

func runHTTP(server *mcp.Server, port int) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		resp, ok := server.HandleJSON(body)
		if !ok {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(resp)
	})
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), mux)
}

func runSetup(args []string) {
	tools.RunSetup(args)
}

func isCliGroup(name string) bool {
	groups := []string{"project", "scene", "node", "script", "editor", "input", "runtime"}
	for _, g := range groups {
		if g == name {
			return true
		}
	}
	return false
}
