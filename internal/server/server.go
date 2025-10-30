package server

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"sqlitehelper/pkg/types"

	_ "github.com/mattn/go-sqlite3"
)

type Server struct {
	port    string
	dbCache map[string]*sql.DB
	mu      sync.Mutex
}

func NewServer(port string) *Server {
	return &Server{
		port:    port,
		dbCache: make(map[string]*sql.DB),
	}
}

func (s *Server) Start() error {
	http.HandleFunc("/query", s.handleQuery)
	http.HandleFunc("/health", s.handleHealthCheck)

	addr := ":" + s.port
	log.Printf("Server starting on port %s\n", s.port)
	return http.ListenAndServe(addr, nil)
}

func (s *Server) handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (s *Server) handleQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req types.QueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.DBPath == "" {
		http.Error(w, "db_path is required", http.StatusBadRequest)
		return
	}

	if req.SQL == "" {
		http.Error(w, "SQL query is required", http.StatusBadRequest)
		return
	}

	db, err := s.getDBConnection(req.DBPath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to connect to database: %v", err), http.StatusInternalServerError)
		return
	}

	// Handle SQLite meta commands
	sql, args := s.processSQLiteMetaCommands(req.SQL, req.Args)
	response := s.executeQuery(db, sql, args)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) getDBConnection(dbPath string) (*sql.DB, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if db, ok := s.dbCache[dbPath]; ok {
		return db, nil
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	s.dbCache[dbPath] = db
	return db, nil
}

// processSQLiteMetaCommands converts SQLite meta commands to SQL queries
func (s *Server) processSQLiteMetaCommands(sql string, args []interface{}) (string, []interface{}) {
	trimmedSQL := strings.TrimSpace(sql)
	
	// Handle .database command
	if strings.EqualFold(trimmedSQL, ".database") || strings.EqualFold(trimmedSQL, ".databases") {
		return "PRAGMA database_list;", nil
	}
	
	// Handle .tables command
	if strings.EqualFold(trimmedSQL, ".tables") {
		return "SELECT name FROM sqlite_master WHERE type='table' ORDER BY name;", nil
	}
	
	// Handle .schema command (show all schemas)
	if strings.EqualFold(trimmedSQL, ".schema") {
		return "SELECT sql FROM sqlite_master WHERE sql IS NOT NULL ORDER BY type, name;", nil
	}
	
	// Handle .schema <table> command (show specific table schema)
	if strings.HasPrefix(strings.ToLower(trimmedSQL), ".schema ") {
		tableName := strings.TrimSpace(trimmedSQL[8:]) // Remove ".schema "
		return "SELECT sql FROM sqlite_master WHERE name = ? AND sql IS NOT NULL;", []interface{}{tableName}
	}
	
	// Handle .indexes command
	if strings.EqualFold(trimmedSQL, ".indexes") || strings.EqualFold(trimmedSQL, ".indices") {
		return "SELECT name FROM sqlite_master WHERE type='index' ORDER BY name;", nil
	}
	
	// Handle .indexes <table> command
	if strings.HasPrefix(strings.ToLower(trimmedSQL), ".indexes ") || strings.HasPrefix(strings.ToLower(trimmedSQL), ".indices ") {
		parts := strings.Fields(trimmedSQL)
		if len(parts) >= 2 {
			tableName := parts[1]
			return "SELECT name FROM sqlite_master WHERE type='index' AND tbl_name = ? ORDER BY name;", []interface{}{tableName}
		}
	}
	
	// Handle .dump command
	if strings.EqualFold(trimmedSQL, ".dump") {
		return "SELECT sql FROM sqlite_master WHERE sql IS NOT NULL ORDER BY type DESC, name;", nil
	}
	
	// If it's not a meta command, return the original SQL
	return sql, args
}

func (s *Server) executeQuery(db *sql.DB, sqlStr string, args []interface{}) types.QueryResponse {
	rows, err := db.Query(sqlStr, args...)
	if err != nil {
		return types.QueryResponse{Error: err.Error()}
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return types.QueryResponse{Error: err.Error()}
	}

	var resultRows [][]interface{}

	for rows.Next() {
		values := make([]interface{}, len(columns))
		pointers := make([]interface{}, len(columns))
		for i := range values {
			pointers[i] = &values[i]
		}

		if err := rows.Scan(pointers...); err != nil {
			return types.QueryResponse{Error: err.Error()}
		}

		rowData := make([]interface{}, len(columns))
		for i, val := range values {
			switch v := val.(type) {
			case []byte:
				rowData[i] = string(v)
			case int64:
				rowData[i] = strconv.FormatInt(v, 10)
			case float64:
				rowData[i] = strconv.FormatFloat(v, 'f', -1, 64)
			case bool:
				rowData[i] = v
			case time.Time:
				// 尝试保持原始的时间格式，检查是否有时区信息
				if v.Location() != time.UTC && v.Location() != time.Local {
					// 如果有明确的时区，使用 RFC3339Nano 但用空格替换 T
					formatted := v.Format(time.RFC3339Nano)
					// 将 T 替换为空格以匹配原始格式
					formatted = strings.Replace(formatted, "T", " ", 1)
					rowData[i] = formatted
				} else {
					// 否则使用标准格式
					rowData[i] = v.Format(time.RFC3339Nano)
				}
			case nil:
				rowData[i] = nil	
			default:
				rowData[i] = fmt.Sprintf("%v", v)
			}
		}

		resultRows = append(resultRows, rowData)
	}

	if err := rows.Err(); err != nil {
		return types.QueryResponse{Error: err.Error()}
	}

	return types.QueryResponse{
		Columns: columns,
		Rows:    resultRows,
	}
}
