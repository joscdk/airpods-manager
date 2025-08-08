package magicpods

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// WebSocketClient handles WebSocket communication with MagicPodsCore
type WebSocketClient struct {
	url        string
	conn       *websocket.Conn
	mu         sync.Mutex
	timeout    time.Duration
	msgCounter int
}

// NewWebSocketClient creates a new WebSocket client
func NewWebSocketClient(port int) *WebSocketClient {
	return &WebSocketClient{
		url:     fmt.Sprintf("ws://localhost:%d", port),
		timeout: 3 * time.Second, // Faster WebSocket timeout
	}
}

// JSONRPCRequest represents a JSON-RPC style request to MagicPodsCore
type JSONRPCRequest struct {
	Method    string                 `json:"method"`
	Arguments map[string]interface{} `json:"arguments,omitempty"`
	ID        int                    `json:"id,omitempty"`
}

// JSONRPCResponse represents a response from MagicPodsCore
type JSONRPCResponse struct {
	Result map[string]interface{} `json:"result,omitempty"`
	Error  map[string]interface{} `json:"error,omitempty"`
	ID     int                    `json:"id,omitempty"`
}

// DeviceInfo represents device information from MagicPodsCore
type WSDeviceInfo struct {
	Name         string                 `json:"name"`
	Address      string                 `json:"address"`
	Connected    bool                   `json:"connected"`
	Battery      map[string]interface{} `json:"battery,omitempty"`
	Capabilities map[string]interface{} `json:"capabilities,omitempty"`
}

// Connect establishes WebSocket connection
func (ws *WebSocketClient) Connect(ctx context.Context) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	if ws.conn != nil {
		return nil // Already connected
	}

	u, err := url.Parse(ws.url)
	if err != nil {
		return fmt.Errorf("invalid WebSocket URL: %w", err)
	}

	dialer := websocket.Dialer{
		HandshakeTimeout: ws.timeout,
	}

	conn, _, err := dialer.DialContext(ctx, u.String(), nil)
	if err != nil {
		return fmt.Errorf("failed to connect to WebSocket: %w", err)
	}

	ws.conn = conn
	log.Printf("Connected to MagicPodsCore WebSocket at %s", ws.url)
	return nil
}

// Disconnect closes the WebSocket connection
func (ws *WebSocketClient) Disconnect() error {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	if ws.conn == nil {
		return nil
	}

	err := ws.conn.Close()
	ws.conn = nil
	return err
}

// IsConnected checks if WebSocket is connected
func (ws *WebSocketClient) IsConnected() bool {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	return ws.conn != nil
}

// sendRequest sends a JSON-RPC request and waits for response
func (ws *WebSocketClient) sendRequest(ctx context.Context, method string, args map[string]interface{}) (*JSONRPCResponse, error) {
	// Always ensure fresh connection for each request to avoid broken pipe issues
	ws.mu.Lock()
	if ws.conn != nil {
		ws.conn.Close()
		ws.conn = nil
	}
	ws.mu.Unlock()

	if err := ws.Connect(ctx); err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}

	ws.mu.Lock()
	defer ws.mu.Unlock()

	ws.msgCounter++
	request := JSONRPCRequest{
		Method:    method,
		Arguments: args,
		ID:        ws.msgCounter,
	}

	// Set write timeout
	ws.conn.SetWriteDeadline(time.Now().Add(ws.timeout))
	if err := ws.conn.WriteJSON(request); err != nil {
		ws.conn.Close()
		ws.conn = nil
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	// Set read timeout
	ws.conn.SetReadDeadline(time.Now().Add(ws.timeout))
	var response JSONRPCResponse
	if err := ws.conn.ReadJSON(&response); err != nil {
		ws.conn.Close()
		ws.conn = nil
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Close connection after each request to prevent stale connections
	ws.conn.Close()
	ws.conn = nil

	if response.Error != nil {
		return nil, fmt.Errorf("API error: %v", response.Error)
	}

	return &response, nil
}

// GetDevices retrieves list of available devices
func (ws *WebSocketClient) GetDevices(ctx context.Context) ([]WSDeviceInfo, error) {
	resp, err := ws.sendRequest(ctx, "GetDevices", nil)
	if err != nil {
		return nil, fmt.Errorf("GetDevices request failed: %w", err)
	}

	// Parse devices from response
	var devices []WSDeviceInfo
	if devicesData, ok := resp.Result["devices"].([]interface{}); ok {
		for _, deviceData := range devicesData {
			if deviceMap, ok := deviceData.(map[string]interface{}); ok {
				device := WSDeviceInfo{}
				if name, ok := deviceMap["name"].(string); ok {
					device.Name = name
				}
				if address, ok := deviceMap["address"].(string); ok {
					device.Address = address
				}
				if connected, ok := deviceMap["connected"].(bool); ok {
					device.Connected = connected
				}
				devices = append(devices, device)
			}
		}
	}

	return devices, nil
}

// GetActiveDeviceInfo retrieves detailed info for the active device
func (ws *WebSocketClient) GetActiveDeviceInfo(ctx context.Context) (*WSDeviceInfo, error) {
	// Use GetAll method as it provides comprehensive information
	resp, err := ws.sendRequest(ctx, "GetAll", nil)
	if err != nil {
		return nil, fmt.Errorf("GetAll request failed: %w", err)
	}

	device := &WSDeviceInfo{}
	
	// MagicPodsCore returns data directly in the response, not wrapped in Result
	if resp.Result != nil && len(resp.Result) > 0 {
		// This is the old JSON-RPC format that's not being used
		log.Printf("DEBUG: Got JSON-RPC wrapped response (unexpected)")
		return device, nil
	}
	
	// Parse the response as raw JSON (this is the actual format)
	rawResp := make(map[string]interface{})
	if err := ws.sendRawRequest(ctx, "GetAll", &rawResp); err != nil {
		return nil, fmt.Errorf("Raw GetAll request failed: %w", err)
	}
	
	log.Printf("DEBUG: Got raw response with keys: %v", getKeys(rawResp))
	
	// Look for info field which contains device details
	if info, ok := rawResp["info"].(map[string]interface{}); ok {
		if name, ok := info["name"].(string); ok {
			device.Name = name
		}
		if address, ok := info["address"].(string); ok {
			device.Address = address
		}
		if connected, ok := info["connected"].(bool); ok {
			device.Connected = connected
		}
		
		// Extract capabilities which contain battery and ANC info
		if capabilities, ok := info["capabilities"].(map[string]interface{}); ok {
			device.Capabilities = capabilities
			
			// Extract battery info from capabilities
			if battery, ok := capabilities["battery"].(map[string]interface{}); ok {
				device.Battery = battery
				log.Printf("DEBUG: Extracted battery data: %+v", battery)
			}
		}
	}

	return device, nil
}

// sendRawRequest sends a request and gets the raw response without JSON-RPC wrapping
func (ws *WebSocketClient) sendRawRequest(ctx context.Context, method string, result interface{}) error {
	// Try to reuse existing connection first
	ws.mu.Lock()
	needsConnect := ws.conn == nil
	ws.mu.Unlock()
	
	if needsConnect {
		if err := ws.Connect(ctx); err != nil {
			return fmt.Errorf("failed to connect: %w", err)
		}
	}

	ws.mu.Lock()
	defer ws.mu.Unlock()

	request := map[string]interface{}{
		"method": method,
	}

	// Send request with shorter timeout
	ws.conn.SetWriteDeadline(time.Now().Add(1 * time.Second))
	if err := ws.conn.WriteJSON(request); err != nil {
		// Connection failed, mark as disconnected for next time
		ws.conn.Close()
		ws.conn = nil
		return fmt.Errorf("failed to send request: %w", err)
	}

	// Read response with shorter timeout
	ws.conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if err := ws.conn.ReadJSON(result); err != nil {
		// Connection failed, mark as disconnected for next time
		ws.conn.Close()
		ws.conn = nil
		return fmt.Errorf("failed to read response: %w", err)
	}

	// Keep connection open for reuse (don't close it)
	return nil
}

// getKeys returns keys from a map for debugging
func getKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// SetCapabilities sets device capabilities (like ANC mode)
func (ws *WebSocketClient) SetCapabilities(ctx context.Context, address string, capabilities map[string]interface{}) error {
	args := map[string]interface{}{
		"address":      address,
		"capabilities": capabilities,
	}

	_, err := ws.sendRequest(ctx, "SetCapabilities", args)
	if err != nil {
		return fmt.Errorf("SetCapabilities request failed: %w", err)
	}

	return nil
}

// ConvertToBatteryInfo converts WebSocket battery data to our BatteryInfo struct
func (device *WSDeviceInfo) ConvertToBatteryInfo() *BatteryInfo {
	battery := &BatteryInfo{Left: -1, Right: -1, Case: -1}

	if device.Battery != nil {
		log.Printf("DEBUG: Raw battery data: %+v", device.Battery)
		
		// Parse MagicPodsCore format: battery.{left,right,case}.battery
		if leftData, ok := device.Battery["left"].(map[string]interface{}); ok {
			if batteryLevel, ok := leftData["battery"].(float64); ok {
				battery.Left = int(batteryLevel)
			} else if batteryLevel, ok := leftData["battery"].(int); ok {
				battery.Left = batteryLevel
			}
		}

		if rightData, ok := device.Battery["right"].(map[string]interface{}); ok {
			if batteryLevel, ok := rightData["battery"].(float64); ok {
				battery.Right = int(batteryLevel)
			} else if batteryLevel, ok := rightData["battery"].(int); ok {
				battery.Right = batteryLevel
			}
		}

		if caseData, ok := device.Battery["case"].(map[string]interface{}); ok {
			if batteryLevel, ok := caseData["battery"].(float64); ok {
				battery.Case = int(batteryLevel)
			} else if batteryLevel, ok := caseData["battery"].(int); ok {
				battery.Case = batteryLevel
			}
		}

		// Also try single battery for non-split devices
		if singleData, ok := device.Battery["single"].(map[string]interface{}); ok {
			if batteryLevel, ok := singleData["battery"].(float64); ok && battery.Left == -1 && battery.Right == -1 {
				battery.Left = int(batteryLevel)
				battery.Right = int(batteryLevel)
			} else if batteryLevel, ok := singleData["battery"].(int); ok && battery.Left == -1 && battery.Right == -1 {
				battery.Left = batteryLevel
				battery.Right = batteryLevel
			}
		}
		
		log.Printf("DEBUG: Parsed battery - Left: %d, Right: %d, Case: %d", battery.Left, battery.Right, battery.Case)
	} else {
		log.Printf("DEBUG: No battery data in WebSocket response")
	}

	return battery
}

// parsePercentageString parses strings like "98%" or "0% NotAvailable"
func parsePercentageString(s string) int {
	if s == "" {
		return -1
	}
	
	// Remove "%" and any extra text
	parts := strings.Fields(s)
	if len(parts) == 0 {
		return -1
	}
	
	percentStr := strings.TrimSuffix(parts[0], "%")
	if val, err := strconv.Atoi(percentStr); err == nil {
		return val
	}
	
	return -1
}

// ConvertToDeviceInfo converts WebSocket device data to our DeviceInfo struct
func (device *WSDeviceInfo) ConvertToDeviceInfo() *DeviceInfo {
	return &DeviceInfo{
		Model:           device.Name,
		FirmwareVersion: "Unknown", // Not provided by WebSocket API
		SerialNumber:    device.Address,
		Connected:       device.Connected,
	}
}