package godot

// JsonRpcRequest is a JSON-RPC 2.0 request sent to Godot.
type JsonRpcRequest struct {
	JsonRpc string         `json:"jsonrpc"`
	Method  string         `json:"method"`
	Params  map[string]any `json:"params,omitempty"`
	ID      string         `json:"id"`
}

// JsonRpcError represents an error in a JSON-RPC response.
type JsonRpcError struct {
	Code    int            `json:"code"`
	Message string         `json:"message"`
	Data    map[string]any `json:"data,omitempty"`
}

// JsonRpcResponse is a JSON-RPC 2.0 response from Godot.
type JsonRpcResponse struct {
	JsonRpc string         `json:"jsonrpc"`
	Result  any            `json:"result,omitempty"`
	Error   *JsonRpcError  `json:"error,omitempty"`
	ID      string         `json:"id"`
}
