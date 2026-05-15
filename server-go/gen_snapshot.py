import subprocess, json, threading, time

proc = subprocess.Popen(
    ['node', r'E:\godot-mcp-pro-go\server\build\index.js'],
    stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
    text=True, bufsize=1
)

requests = [
    {"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"snapshot","version":"1"}}},
    {"jsonrpc":"2.0","method":"notifications/initialized","params":{}},
    {"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}},
]

for req in requests:
    proc.stdin.write(json.dumps(req) + '\n')
proc.stdin.flush()

result = [None]
stderr_data = [""]

def read_stdout():
    for line in proc.stdout:
        line = line.strip()
        if line:
            try:
                msg = json.loads(line)
                if msg.get('id') == 2 and 'result' in msg:
                    result[0] = msg['result']
                    return
            except json.JSONDecodeError:
                pass

def read_stderr():
    stderr_data[0] = proc.stderr.read()

t_out = threading.Thread(target=read_stdout)
t_err = threading.Thread(target=read_stderr)
t_out.start()
t_err.start()
t_out.join(timeout=5)

proc.kill()
proc.wait()
t_err.join(timeout=1)

if result[0]:
    with open(r'E:\godot-mcp-pro\server-go\node_tools_snapshot.json', 'w', encoding='utf-8') as f:
        json.dump(result[0], f, indent=2, ensure_ascii=False)
    print(f'Saved {len(result[0].get("tools", []))} tools from real MCP tools/list')
else:
    print('Failed to get tools/list response')
    print('STDERR:', stderr_data[0][:500])
