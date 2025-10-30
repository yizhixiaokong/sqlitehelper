package html

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"

	"sqlitehelper/internal/client"
)

//go:embed templates
var templateFS embed.FS

type HTMLServer struct {
	port      string
	serverURL string
	client    *client.Client
	defaultDB string
}

type PageData struct {
	ServerURL string
	DefaultDB string
	Title     string
}

type QueryResult struct {
	Success bool                     `json:"success"`
	Data    map[string]interface{}   `json:"data,omitempty"`
	Error   string                   `json:"error,omitempty"`
}

func NewHTMLServer(port, serverURL string) *HTMLServer {
	return &HTMLServer{
		port:      port,
		serverURL: serverURL,
		client:    client.NewClient(serverURL),
		defaultDB: "",
	}
}

func (s *HTMLServer) SetDefaultDB(dbPath string) {
	s.defaultDB = dbPath
}

func (s *HTMLServer) SetServerURL(serverURL string) {
	s.serverURL = serverURL
	s.client = client.NewClient(serverURL)
}

func (s *HTMLServer) Start() error {
	// Static routes
	http.HandleFunc("/", s.handleIndex)
	http.HandleFunc("/api/query", s.handleAPIQuery)
	http.HandleFunc("/api/tables", s.handleAPITables)
	http.HandleFunc("/api/schema", s.handleAPISchema)
	
	// Start server
	addr := ":" + s.port
	log.Printf("HTML Server starting on port %s", s.port)
	return http.ListenAndServe(addr, nil)
}

func (s *HTMLServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	data := PageData{
		ServerURL: s.serverURL,
		DefaultDB: s.defaultDB,
		Title:     "SQLite Helper - Web Interface",
	}

	tmpl, err := template.ParseFS(templateFS, "templates/index.html")
	if err != nil {
		http.Error(w, "Template parsing failed", http.StatusInternalServerError)
		log.Printf("Template parsing error: %v", err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Template execution failed", http.StatusInternalServerError)
		log.Printf("Template execution error: %v", err)
	}
}

func (s *HTMLServer) handleAPIQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		DBPath    string `json:"dbPath"`
		SQL       string `json:"sql"`
		ServerURL string `json:"serverURL,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		s.sendJSONError(w, "Invalid request body")
		return
	}

	if request.DBPath == "" {
		s.sendJSONError(w, "Database path is required")
		return
	}

	if request.SQL == "" {
		s.sendJSONError(w, "SQL query is required")
		return
	}

	// Use dynamic server URL if provided
	clientToUse := s.client
	if request.ServerURL != "" && request.ServerURL != s.serverURL {
		clientToUse = client.NewClient(request.ServerURL)
	}

	// Execute query using the client
	response, err := clientToUse.ExecuteQuery(request.DBPath, request.SQL, nil)
	if err != nil {
		s.sendJSONError(w, fmt.Sprintf("Query execution failed: %v", err))
		return
	}

	if response.Error != "" {
		s.sendJSONError(w, response.Error)
		return
	}

	result := QueryResult{
		Success: true,
		Data: map[string]interface{}{
			"columns": response.Columns,
			"rows":    response.Rows,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (s *HTMLServer) handleAPITables(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		DBPath    string `json:"dbPath"`
		ServerURL string `json:"serverURL,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		s.sendJSONError(w, "Invalid request body")
		return
	}

	if request.DBPath == "" {
		s.sendJSONError(w, "Database path is required")
		return
	}

	// Use dynamic server URL if provided
	clientToUse := s.client
	if request.ServerURL != "" && request.ServerURL != s.serverURL {
		clientToUse = client.NewClient(request.ServerURL)
	}

	// Get tables using .tables meta command
	response, err := clientToUse.ExecuteQuery(request.DBPath, ".tables", nil)
	if err != nil {
		s.sendJSONError(w, fmt.Sprintf("Failed to get tables: %v", err))
		return
	}

	if response.Error != "" {
		s.sendJSONError(w, response.Error)
		return
	}

	result := QueryResult{
		Success: true,
		Data: map[string]interface{}{
			"columns": response.Columns,
			"rows":    response.Rows,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (s *HTMLServer) handleAPISchema(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		DBPath    string `json:"dbPath"`
		Table     string `json:"table,omitempty"`
		ServerURL string `json:"serverURL,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		s.sendJSONError(w, "Invalid request body")
		return
	}

	if request.DBPath == "" {
		s.sendJSONError(w, "Database path is required")
		return
	}

	// Use dynamic server URL if provided
	clientToUse := s.client
	if request.ServerURL != "" && request.ServerURL != s.serverURL {
		clientToUse = client.NewClient(request.ServerURL)
	}

	// Build schema query
	var sql string
	if request.Table != "" {
		sql = fmt.Sprintf(".schema %s", request.Table)
	} else {
		sql = ".schema"
	}

	// Get schema using .schema meta command
	response, err := clientToUse.ExecuteQuery(request.DBPath, sql, nil)
	if err != nil {
		s.sendJSONError(w, fmt.Sprintf("Failed to get schema: %v", err))
		return
	}

	if response.Error != "" {
		s.sendJSONError(w, response.Error)
		return
	}

	result := QueryResult{
		Success: true,
		Data: map[string]interface{}{
			"columns": response.Columns,
			"rows":    response.Rows,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (s *HTMLServer) sendJSONError(w http.ResponseWriter, message string) {
	result := QueryResult{
		Success: false,
		Error:   message,
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(result)
}
