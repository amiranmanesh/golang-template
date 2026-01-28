package startupbanner

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// AppConfig represents the minimal configuration needed for the startup banner
type AppConfig interface {
	GetAppName() string
	GetVersion() string
	GetEnvironment() string
	GetPort() string
}

// SimpleConfig is a basic implementation of AppConfig
type SimpleConfig struct {
	AppName     string
	Version     string
	Environment string
	Port        string
}

func (c *SimpleConfig) GetAppName() string     { return c.AppName }
func (c *SimpleConfig) GetVersion() string     { return c.Version }
func (c *SimpleConfig) GetEnvironment() string { return c.Environment }
func (c *SimpleConfig) GetPort() string        { return c.Port }

// -----------------------------------------------------------------------------
// Public API
// -----------------------------------------------------------------------------

func Print(cfg AppConfig) {
	PrintTo(os.Stdout, cfg)
}

func PrintTo(w io.Writer, cfg AppConfig) {
	rows := buildRows(cfg)
	lines := renderLines(rows)

	width := maxLineWidth(lines) + 4

	printBox(w, lines, width)
}

// -----------------------------------------------------------------------------
// Core structures
// -----------------------------------------------------------------------------

type row struct {
	key string
	val string
}

// -----------------------------------------------------------------------------
// Row builders
// -----------------------------------------------------------------------------

func buildRows(cfg AppConfig) []row {
	var rows []row

	add := func(k, v string) {
		if strings.TrimSpace(v) != "" {
			rows = append(rows, row{k, v})
		}
	}

	add("Application", cfg.GetAppName())
	add("Version", cfg.GetVersion())
	add("Environment", cfg.GetEnvironment())
	add("Port", cfg.GetPort())
	add("PID", fmt.Sprintf("%d", os.Getpid()))
	add("Started At", time.Now().UTC().Format(time.RFC3339))

	return rows
}

// -----------------------------------------------------------------------------
// Rendering
// -----------------------------------------------------------------------------

func renderLines(rows []row) []string {
	keyWidth := maxKeyWidth(rows)

	lines := []string{
		center("HubChain Service"),
		"",
	}

	for _, r := range rows {
		lines = append(lines, fmt.Sprintf(
			"%-*s : %s",
			keyWidth,
			r.key,
			r.val,
		))
	}

	return lines
}

func printBox(w io.Writer, lines []string, width int) {
	borderTop := "╔" + strings.Repeat("═", width) + "╗"
	borderMid := "╠" + strings.Repeat("═", width) + "╣"
	borderBot := "╚" + strings.Repeat("═", width) + "╝"

	fmt.Fprintln(w, borderTop)
	for i, line := range lines {
		if i == 1 {
			fmt.Fprintln(w, borderMid)
			continue
		}
		fmt.Fprintf(w, "║ %-*s ║\n", width-2, line)
	}
	fmt.Fprintln(w, borderBot)
	fmt.Fprintln(w)
}

// -----------------------------------------------------------------------------
// Helpers
// -----------------------------------------------------------------------------

func center(s string) string {
	return s // centering is handled by box width
}

func maxKeyWidth(rows []row) int {
	max := 0
	for _, r := range rows {
		if len(r.key) > max {
			max = len(r.key)
		}
	}
	return max
}

func maxLineWidth(lines []string) int {
	max := 0
	for _, l := range lines {
		if len(l) > max {
			max = len(l)
		}
	}
	return max
}
