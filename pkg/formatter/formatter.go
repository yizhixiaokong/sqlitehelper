package formatter

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"sqlitehelper/pkg/types"
)

// OutputFormat represents different output formats
type OutputFormat int

const (
	TableFormat OutputFormat = iota
	LineFormat
	JSONFormat
	CSVFormat
)

// Formatter handles different output formats for query results
type Formatter struct {
	format OutputFormat
	colors bool
}

// NewFormatter creates a new formatter with specified format and color options
func NewFormatter(format OutputFormat, colors bool) *Formatter {
	return &Formatter{
		format: format,
		colors: colors,
	}
}

// Format formats the query response according to the configured format
func (f *Formatter) Format(response *types.QueryResponse) error {
	if response.Error != "" {
		f.printError(response.Error)
		return nil
	}

	if len(response.Rows) == 0 {
		f.printInfo("没有查询结果")
		return nil
	}

	switch f.format {
	case TableFormat:
		return f.formatTable(response)
	case LineFormat:
		return f.formatLine(response)
	case JSONFormat:
		return f.formatJSON(response)
	case CSVFormat:
		return f.formatCSV(response)
	default:
		return f.formatTable(response)
	}
}

// formatTable formats output as a table (default format)
func (f *Formatter) formatTable(response *types.QueryResponse) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	// Print headers
	for i, col := range response.Columns {
		if f.colors {
			fmt.Fprint(w, f.colorize(col, "cyan"))
		} else {
			fmt.Fprint(w, col)
		}
		if i < len(response.Columns)-1 {
			fmt.Fprint(w, "\t")
		}
	}
	fmt.Fprintln(w)

	// Print separator
	for i := range response.Columns {
		separator := strings.Repeat("-", len(response.Columns[i]))
		if f.colors {
			fmt.Fprint(w, f.colorize(separator, "cyan"))
		} else {
			fmt.Fprint(w, separator)
		}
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
	
	// Print summary
	summary := fmt.Sprintf("返回记录数: %d", len(response.Rows))
	if f.colors {
		fmt.Printf("\n%s\n", f.colorize(summary, "green"))
	} else {
		fmt.Printf("\n%s\n", summary)
	}
	
	return nil
}

// formatLine formats output in line mode (each field on a separate line)
func (f *Formatter) formatLine(response *types.QueryResponse) error {
	for rowIndex, row := range response.Rows {
		if f.colors {
			fmt.Printf("\n%s\n", f.colorize(fmt.Sprintf("--- 记录 %d ---", rowIndex+1), "yellow"))
		} else {
			fmt.Printf("\n--- 记录 %d ---\n", rowIndex+1)
		}

		for i, col := range response.Columns {
			value := "NULL"
			if row[i] != nil {
				value = fmt.Sprintf("%v", row[i])
			}

			if f.colors {
				fmt.Printf("%s = %s\n", 
					f.colorize(fmt.Sprintf("%15s", col), "cyan"), 
					value)
			} else {
				fmt.Printf("%15s = %s\n", col, value)
			}
		}
	}

	// Print summary
	summary := fmt.Sprintf("\n返回记录数: %d", len(response.Rows))
	if f.colors {
		fmt.Printf("%s\n", f.colorize(summary, "green"))
	} else {
		fmt.Printf("%s\n", summary)
	}

	return nil
}

// formatJSON formats output as JSON
func (f *Formatter) formatJSON(response *types.QueryResponse) error {
	// Simple JSON output without external dependencies, preserving column order
	fmt.Println("[")
	for i, row := range response.Rows {
		fmt.Print("  {")
		for j, col := range response.Columns {
			if j > 0 {
				fmt.Print(", ")
			}
			if row[j] == nil {
				fmt.Printf("\"%s\": null", col)
			} else {
				// Escape quotes in string values
				str := fmt.Sprintf("%v", row[j])
				str = strings.ReplaceAll(str, "\"", "\\\"")
				fmt.Printf("\"%s\": \"%s\"", col, str)
			}
		}
		fmt.Print("}")
		if i < len(response.Rows)-1 {
			fmt.Print(",")
		}
		fmt.Println()
	}
	fmt.Println("]")

	return nil
}

// formatCSV formats output as CSV
func (f *Formatter) formatCSV(response *types.QueryResponse) error {
	// Print headers
	for i, col := range response.Columns {
		fmt.Print(col)
		if i < len(response.Columns)-1 {
			fmt.Print(",")
		}
	}
	fmt.Println()

	// Print rows
	for _, row := range response.Rows {
		for i, val := range row {
			if val == nil {
				fmt.Print("NULL")
			} else {
				// Simple CSV escaping
				str := fmt.Sprintf("%v", val)
				if strings.Contains(str, ",") || strings.Contains(str, "\"") || strings.Contains(str, "\n") {
					str = "\"" + strings.ReplaceAll(str, "\"", "\"\"") + "\""
				}
				fmt.Print(str)
			}
			if i < len(row)-1 {
				fmt.Print(",")
			}
		}
		fmt.Println()
	}

	return nil
}

// printError prints error messages
func (f *Formatter) printError(msg string) {
	if f.colors {
		fmt.Printf("%s\n", f.colorize("错误: "+msg, "red"))
	} else {
		fmt.Printf("错误: %s\n", msg)
	}
}

// printInfo prints info messages
func (f *Formatter) printInfo(msg string) {
	if f.colors {
		fmt.Printf("%s\n", f.colorize(msg, "yellow"))
	} else {
		fmt.Printf("%s\n", msg)
	}
}

// colorize adds ANSI color codes to text
func (f *Formatter) colorize(text, color string) string {
	if !f.colors {
		return text
	}

	colors := map[string]string{
		"red":    "\033[31m",
		"green":  "\033[32m",
		"yellow": "\033[33m",
		"blue":   "\033[34m",
		"cyan":   "\033[36m",
		"reset":  "\033[0m",
	}

	if code, ok := colors[color]; ok {
		return code + text + colors["reset"]
	}
	return text
}

// ParseFormat parses format string to OutputFormat
func ParseFormat(format string) OutputFormat {
	switch strings.ToLower(format) {
	case "line":
		return LineFormat
	case "json":
		return JSONFormat
	case "csv":
		return CSVFormat
	default:
		return TableFormat
	}
}
