package types

// QueryRequest represents the request structure for database queries
type QueryRequest struct {
	DBPath string        `json:"db_path"`
	SQL    string        `json:"sql"`
	Args   []interface{} `json:"args"`
}

// QueryResponse represents the response structure for database queries
type QueryResponse struct {
	Columns []string        `json:"columns"`
	Rows    [][]interface{} `json:"rows"`
	Error   string          `json:"error,omitempty"`
}
