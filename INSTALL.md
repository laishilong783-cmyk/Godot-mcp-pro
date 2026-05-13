# Godot MCP Pro - Installation Guide

## What's in the zip

```
godot-mcp-pro/
├── addons/godot_mcp/   ← Godot plugin (copy into your Godot project)
├── server-go/          ← Go MCP server (keep anywhere, runs alongside Godot)
├── instructions/       ← AI client instruction files (optional)
├── INSTALL.md          ← This file
├── README.md
├── CHANGELOG.md
└── ...
```

The **addon** and **server** are two separate pieces:
- **Addon** → goes inside your Godot project
- **Server** → stays wherever you extracted it (does NOT go inside Godot)

## Step 1: Install the Godot Plugin

Copy the `addons/godot_mcp/` folder from the zip into your Godot project's `addons/` directory.

Enable the plugin in Godot:
**Project → Project Settings → Plugins → Godot MCP Pro → Enable**

You should see "MCP Pro" in the bottom panel with a green connection dot.

> **Note**: You do NOT need to download anything from the Godot Asset Library. The paid zip includes everything.

## Step 2: Build the MCP Server

The server requires **Go**. Check with `go version`.

Open a terminal and run from the `server-go/` directory:

```bash
cd /path/to/extracted/server-go
go build -o godot-mcp-pro.exe .
```

This produces a standalone `godot-mcp-pro.exe`.

## Step 3: Configure Your AI Client

### Manual Configuration

If you prefer to configure manually, add this to your project's `.mcp.json`:

```json
{
  "mcpServers": {
    "godot-mcp-pro": {
      "command": "/path/to/extracted/server-go/godot-mcp-pro.exe",
      "args": []
    }
  }
}
```

Replace `/path/to/extracted/` with the actual path where you extracted the zip.

### Claude Desktop

For Claude Desktop, add the same config to:
- **Windows**: `%APPDATA%\Claude\claude_desktop_config.json`
- **macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`

## Step 4: Use It

1. Open your Godot project with the plugin enabled
2. Start your AI client (Claude Code, Cursor, Cline, etc.) in your project directory
3. Ask the AI to interact with your Godot editor

The MCP Pro bottom panel in Godot shows connection status. A green dot means connected.

## Updating to a New Version

To update:
1. Close Godot
2. Replace `addons/godot_mcp/` in your Godot project with the new version from the zip
3. Replace the `server-go/` folder with the new one, then rebuild:
   ```bash
   cd /path/to/new/server-go
   go build -o godot-mcp-pro.exe .
   ```
4. Reopen Godot

Your `.mcp.json` configuration stays the same — no need to reconfigure.

## Troubleshooting

- **Plugin not connecting**: Make sure the MCP server is running (your AI client starts it automatically via `.mcp.json`)
- **"Godot editor is not connected" error**: This is usually caused by Godot not running, the plugin not being enabled, or a stale server process holding the port. Stop the old process and restart your AI client.
- **Port conflict / `GODOT_MCP_PORT`**: Avoid setting a fixed `GODOT_MCP_PORT` in your config — the server auto-scans ports 6505–6509 and Godot connects to all of them automatically. A fixed port can cause silent failures if a stale process is already using it.
- **Bottom panel shows "Waiting for connection"**: Start your AI client — it launches the MCP server which connects to Godot
- **Need help?**: Contact abyo.software@gmail.com or join [Discord](https://discord.gg/zJ2u5zNUBZ)

## Documentation

- Landing page & tool reference: https://godot-mcp.abyo.net
- Full tool list: `README.md`
