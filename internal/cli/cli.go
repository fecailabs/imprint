package cli

import (
	"bufio"
	"flag"
	"io"
	"os"
	"strings"
)

type Config struct {
	Targets     []string
	Concurrency int
	Timeout     int
	Retries     int
	Insecure    bool
	Paths       string
	Rules       string
	Crawl       bool
	JSON        bool
	Output      string
	NoColor     bool
	Quiet       bool
	Version     bool
}

func Parse(args []string, version string) (*Config, error) {
	set := flag.NewFlagSet("imprint", flag.ContinueOnError)
	config := &Config{}
	set.IntVar(&config.Concurrency, "c", 40, "number of concurrent requests")
	set.IntVar(&config.Timeout, "t", 10, "per-request timeout in seconds")
	set.IntVar(&config.Retries, "retries", 2, "retries per request on network error")
	set.BoolVar(&config.Insecure, "k", false, "skip TLS certificate verification")
	set.StringVar(&config.Paths, "paths", "", "extra comma-separated paths to probe (e.g. /admin,/.well-known/security.txt)")
	set.StringVar(&config.Rules, "rules", "", "additional technology fingerprints file (Wappalyzer JSON)")
	set.BoolVar(&config.Crawl, "crawl", false, "follow same-host links from the first response and merge their technologies")
	set.BoolVar(&config.JSON, "json", false, "write results as JSON")
	set.StringVar(&config.Output, "o", "", "write output to a file")
	set.BoolVar(&config.NoColor, "nc", false, "disable coloured output")
	set.BoolVar(&config.Quiet, "q", false, "suppress the banner")
	set.BoolVar(&config.Version, "version", false, "print the version and exit")
	flagArgs, targets := partition(args)
	if err := set.Parse(flagArgs); err != nil {
		return nil, err
	}
	targets = append(targets, set.Args()...)
	config.Targets = dedupe(targets)
	if len(config.Targets) == 0 {
		config.Targets = readStdin(os.Stdin)
	}
	return config, nil
}

func partition(args []string) ([]string, []string) {
	valueFlags := map[string]bool{"c": true, "t": true, "o": true, "retries": true, "paths": true, "rules": true}
	var flagArgs []string
	var targets []string
	for index := 0; index < len(args); index++ {
		token := args[index]
		if strings.HasPrefix(token, "-") && token != "-" {
			flagArgs = append(flagArgs, token)
			name := strings.TrimLeft(token, "-")
			if !strings.Contains(name, "=") && valueFlags[name] && index+1 < len(args) {
				index++
				flagArgs = append(flagArgs, args[index])
			}
			continue
		}
		targets = append(targets, token)
	}
	return flagArgs, targets
}

func readStdin(reader io.Reader) []string {
	info, err := os.Stdin.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice != 0 {
		return nil
	}
	var targets []string
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			targets = append(targets, line)
		}
	}
	return dedupe(targets)
}

func dedupe(values []string) []string {
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		out = append(out, trimmed)
	}
	return out
}
