package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/fecailabs/imprint/internal/scan"
)

const (
	reset   = "\x1b[0m"
	bold    = "\x1b[1m"
	dim     = "\x1b[90m"
	green   = "\x1b[32m"
	cyan    = "\x1b[36m"
	yellow  = "\x1b[33m"
	magenta = "\x1b[35m"
	red     = "\x1b[31m"
)

func WriteJSON(writer io.Writer, results []scan.Result) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(results)
}

func PrintNormal(writer io.Writer, results []scan.Result, color bool) {
	for _, result := range results {
		if result.Error != "" {
			if color {
				fmt.Fprintf(writer, "%s%s%s  %s%s%s\n", red, result.Target, reset, dim, result.Error, reset)
			} else {
				fmt.Fprintf(writer, "%s  error: %s\n", result.Target, result.Error)
			}
			continue
		}
		printHeader(writer, result, color)
		printTechnologies(writer, result, color)
		fmt.Fprintln(writer)
	}
}

func printHeader(writer io.Writer, result scan.Result, color bool) {
	status := fmt.Sprintf("%d", result.Status)
	meta := strings.TrimSpace(strings.Join(nonEmpty(result.IP, result.Server, result.Title), "  "))
	if color {
		fmt.Fprintf(writer, "%s%s%s  %s[%s]%s  %s%s%s\n", bold, result.URL, reset, statusColor(result.Status), status, reset, dim, meta, reset)
	} else {
		fmt.Fprintf(writer, "%s  [%s]  %s\n", result.URL, status, meta)
	}
}

func printTechnologies(writer io.Writer, result scan.Result, color bool) {
	if len(result.Technologies) == 0 {
		if color {
			fmt.Fprintf(writer, "  %sno technologies identified%s\n", dim, reset)
		} else {
			fmt.Fprintln(writer, "  no technologies identified")
		}
		return
	}
	for _, tech := range result.Technologies {
		label := tech.Name
		if tech.Version != "" {
			label += " " + tech.Version
		}
		categories := strings.Join(tech.Categories, ", ")
		if color {
			fmt.Fprintf(writer, "  %s%s%s  %s%s%s\n", cyan, label, reset, dim, categories, reset)
		} else {
			fmt.Fprintf(writer, "  %-28s %s\n", label, categories)
		}
	}
}

func statusColor(status int) string {
	switch {
	case status >= 200 && status < 300:
		return green
	case status >= 300 && status < 400:
		return cyan
	case status >= 400 && status < 500:
		return yellow
	default:
		return magenta
	}
}

func nonEmpty(values ...string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			out = append(out, value)
		}
	}
	return out
}
