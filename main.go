package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fecailabs/imprint/internal/banner"
	"github.com/fecailabs/imprint/internal/cli"
	"github.com/fecailabs/imprint/internal/fingerprint"
	"github.com/fecailabs/imprint/internal/output"
	"github.com/fecailabs/imprint/internal/scan"
	"github.com/fecailabs/imprint/internal/techdb"
)

const version = "0.1.0"

func main() {
	config, err := cli.Parse(os.Args[1:], version)
	if err != nil {
		os.Exit(2)
	}

	if config.Version {
		fmt.Println(version)
		return
	}

	color := !config.NoColor && os.Getenv("NO_COLOR") == ""
	if !config.Quiet {
		fmt.Fprintln(os.Stderr, banner.Render(version, color))
	}

	if len(config.Targets) == 0 {
		fmt.Fprintln(os.Stderr, "error: provide at least one target (argument or stdin)")
		os.Exit(2)
	}

	catalog, err := techdb.Load(config.Rules)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: failed to load fingerprint catalog: %v\n", err)
		os.Exit(1)
	}
	engine := fingerprint.NewEngine(catalog)

	results := scan.Run(context.Background(), config.Targets, engine, scan.Options{
		Concurrency: config.Concurrency,
		Timeout:     time.Duration(config.Timeout) * time.Second,
		Retries:     config.Retries,
		Insecure:    config.Insecure,
		Paths:       paths(config.Paths),
		Crawl:       config.Crawl,
	})

	writer := os.Stdout
	if config.Output != "" {
		file, createErr := os.Create(config.Output)
		if createErr != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", createErr)
			os.Exit(1)
		}
		defer file.Close()
		writer = file
	}

	if config.JSON {
		if writeErr := output.WriteJSON(writer, results); writeErr != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", writeErr)
			os.Exit(1)
		}
		return
	}
	output.PrintNormal(writer, results, color && config.Output == "")
}

func paths(spec string) []string {
	var out []string
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !strings.HasPrefix(part, "/") {
			part = "/" + part
		}
		out = append(out, part)
	}
	return out
}
