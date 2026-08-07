package main

import (
    "encoding/json"
    "log"
    "net/http"
    "time"
    "os"
)

func getPort() string {
    port := "7000"
    for i, arg := range os.Args {
        if arg == "--port" && i+1 < len(os.Args) {
            return os.Args[i+1]
        }
    }
    return port
}

type LogEntry struct {
    Timestamp string `json:"timestamp"`
    Level     string `json:"level"`
    Service   string `json:"service"`
    Message   string `json:"message"`
    Path      string `json:"path"`
    Method    string `json:"method"`
    ClientIP  string `json:"client_ip"`
}

func logJSON(level string, message string, r *http.Request) {
    entry := LogEntry{
	Timestamp: time.Now().UTC().Format("2006-01-02T15:04:05Z"),
	Level:     level,
	Service:   "go-backend",
	Message:   message,
	Path:      func() string { if r != nil { return r.URL.Path }; return "" }(),
	Method:    func() string { if r != nil { return r.Method }; return "" }(),
	ClientIP:  func() string { if r != nil { return r.RemoteAddr }; return "" }(),
    }

    jsonData, _ := json.Marshal(entry)
    log.Println(string(jsonData))
}

type Response struct {
    Message string `json:"message"`
}

// Simple timestamped logger
func logInfo(message string) {
    timestamp := time.Now().UTC().Format(time.RFC3339)
    log.Printf("%s [INFO] go-backend %s\n", timestamp, message)
}

func handler(w http.ResponseWriter, r *http.Request) {
    logJSON("INFO", "Received request", r)

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(Response{
	Message: "Hello AB from Go backend on site3!",
    })
}

// --- HEALTH CHECK ENDPOINT ---
func healthHandler(w http.ResponseWriter, r *http.Request) {
    logJSON("INFO", "Received request", r)
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("OK"))
}
// -----------------------------

func main() {
    // Force all Go logs to stdout instead of stderr
    log.SetOutput(os.Stdout)

    logJSON("INFO", "Starting Go backend service on port 7000...", nil)

    http.HandleFunc("/api", handler)
    http.HandleFunc("/health", healthHandler)

    if err := http.ListenAndServe(":"+getPort(), nil); err != nil {
    logInfo("Server error: " + err.Error())
    }
}


