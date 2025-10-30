package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"sqlitehelper/pkg/types"
)

type Client struct {
	serverURL  string
	httpClient *http.Client
}

func NewClient(serverURL string) *Client {
	return &Client{
		serverURL: serverURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) ExecuteQuery(dbPath, sql string, args []interface{}) (*types.QueryResponse, error) {
	reqBody := types.QueryRequest{
		DBPath: dbPath,
		SQL:    sql,
		Args:   args,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %v", err)
	}

	url := strings.TrimSuffix(c.serverURL, "/") + "/query"
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned status: %s", resp.Status)
	}

	var response types.QueryResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %v", err)
	}

	if response.Error != "" {
		return nil, fmt.Errorf("server error: %s", response.Error)
	}

	return &response, nil
}

// PrintResponse is deprecated, use pkg/formatter instead
// Kept for backward compatibility
func PrintResponse(response *types.QueryResponse) {
	if response.Error != "" {
		fmt.Printf("Error: %s\n", response.Error)
		return
	}

	if len(response.Rows) == 0 {
		fmt.Println("No results found.")
		return
	}

	// Create a tab writer for formatted output
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	// Print headers
	for i, col := range response.Columns {
		fmt.Fprint(w, col)
		if i < len(response.Columns)-1 {
			fmt.Fprint(w, "\t")
		}
	}
	fmt.Fprintln(w)

	// Print separator
	for i := range response.Columns {
		fmt.Fprint(w, strings.Repeat("-", len(response.Columns[i])))
		if i < len(response.Columns)-1 {
			fmt.Fprint(w, "\t")
		}
	}
	fmt.Fprintln(w)

	// Print rows
	for _, row := range response.Rows {
		for i, val := range row {
			if val == nil {
				fmt.Fprint(w, "NULL")
			} else {
				fmt.Fprint(w, val)
			}
			if i < len(row)-1 {
				fmt.Fprint(w, "\t")
			}
		}
		fmt.Fprintln(w)
	}

	w.Flush()
	fmt.Printf("\nTotal rows: %d\n", len(response.Rows))
}
