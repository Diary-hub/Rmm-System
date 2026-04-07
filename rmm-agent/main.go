package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/gorilla/websocket"
)

const (
	BackendURL        = "http://10.0.0.98:8080"
	BackendWSS        = "ws://10.0.0.98:8080"
	RegistrationToken = "client-A-secret" // Hardcoded for this phase, normally passed via installer CLI
	ConfigFilePath    = "agent_token.txt" // Where we save the secure token locally
)

// WSMessage is what we receive FROM the server
type WSMessage struct {
	Type     string `json:"type"`      // e.g., "shell"
	Payload  string `json:"payload"`   // e.g., "ipconfig"
	FileName string `json:"file_name"` // NEW: Name of the file being transferred
	FileData []byte `json:"file_data"` // NEW: The raw bytes of the chunk
	IsLast   bool   `json:"is_last"`   // NEW: Tells the agent to close the file
}

// WSResponse is what we send BACK to the server
type WSResponse struct {
	Type   string `json:"type"`   // e.g., "shell_result"
	Output string `json:"output"` // The terminal output
	Error  string `json:"error"`  // Any execution errors
}

func executeShell(command string) (string, error) {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", command)
	} else {
		cmd = exec.Command("/bin/sh", "-c", command)
	}

	// Capture both standard output and standard error
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func main() {
	log.Println("Starting RMM Agent...")

	// 1. Check if we already have a token
	agentToken := loadToken()

	// 2. If no token, we must register the device
	if agentToken == "" {
		log.Println("No token found. Gathering telemetry and registering...")
		agentToken = registerDevice()
		saveToken(agentToken)
	}

	// 3. Connect to the WebSocket Hub
	connectWebSocket(agentToken)
}

func registerDevice() string {
	info := GetTelemetry()

	// Add the registration token to our payload
	payload := map[string]interface{}{
		"registration_token": RegistrationToken,
		"uuid":               info.UUID,
		"hostname":           info.Hostname,
		"os_type":            info.OSType,
		"os_version":         info.OSVersion,
		"platform":           info.Platform,     // NEW
		"architecture":       info.Architecture, // NEW
		"last_boot_time":     info.LastBootTime, // NEW
		"cpu_name":           info.CPUName,      // NEW
		"cpu_cores":          info.CPUCores,     // NEW
		"ram":                info.RAM,          // NEW
		"disk":               info.Disk,         // NEW
		"ip_address":         info.IPAddress,
		"mac_address":        info.MACAddress,
		"agent_ver":          info.AgentVer,
	}

	jsonData, _ := json.Marshal(payload)
	resp, err := http.Post(BackendURL+"/api/v1/agent/register", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("Failed to connect to backend: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		log.Fatalf("Registration failed: %s", string(body))
	}

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	token := result["agent_token"].(string)
	log.Printf("Successfully registered! Token received.")
	return token
}

func connectWebSocket(token string) {
	wsURL := BackendWSS + "/api/v1/ws?token=" + token
	log.Printf("Connecting to Hub...")

	// Dial the WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		log.Fatalf("WebSocket connection failed: %v", err)
	}
	defer conn.Close()

	log.Println("✅ Connected to RMM Hub. Awaiting commands...")

	// Infinite loop to keep connection alive and listen for backend commands
	// Infinite loop to keep connection alive and listen for backend commands
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			log.Println("Connection to hub lost. Reconnecting in 5 seconds...")
			time.Sleep(5 * time.Second)
			connectWebSocket(token) // Auto-reconnect
			return
		}

		// 1. Parse the incoming command
		var msg WSMessage
		if err := json.Unmarshal(message, &msg); err != nil {
			log.Printf("Failed to parse message: %v", err)
			continue
		}

		// 2. Route the command based on Type
		if msg.Type == "shell" {
			log.Printf("Executing shell command: %s", msg.Payload)

			// 3. Execute and capture output
			output, execErr := executeShell(msg.Payload)

			// 4. Prepare the response
			response := WSResponse{
				Type:   "shell_result",
				Output: output,
			}
			if execErr != nil {
				response.Error = execErr.Error()
			}

			// 5. Send result back to server
			conn.WriteJSON(response)
		} else if msg.Type == "file_chunk" {
			// 1. Open or create the file in append mode
			// In a real system, you'd save this to a Temp directory. For now, we save it next to the agent.
			f, err := os.OpenFile(msg.FileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				conn.WriteJSON(WSResponse{Type: "file_error", Error: "Cannot open file: " + err.Error()})
				continue
			}

			// 2. Write the chunk to the file
			if _, err := f.Write(msg.FileData); err != nil {
				f.Close()
				conn.WriteJSON(WSResponse{Type: "file_error", Error: "Cannot write chunk: " + err.Error()})
				continue
			}
			f.Close()

			// 3. If it's the last chunk, notify the server!
			if msg.IsLast {
				log.Printf("File %s fully received and saved.", msg.FileName)
				conn.WriteJSON(WSResponse{Type: "file_success", Output: "File uploaded successfully: " + msg.FileName})
			}
		}
	}
}

// --- Helper Functions for File Storage ---
func saveToken(token string) {
	os.WriteFile(ConfigFilePath, []byte(token), 0600) // 0600 means only the current user can read this file
}

func loadToken() string {
	data, err := os.ReadFile(ConfigFilePath)
	if err != nil {
		return ""
	}
	return string(data)
}
