package scan

import (
	"regexp"
	"strings"
)

const crawlLimit = 10

var linkPattern = regexp.MustCompile(`(?i)(?:href|src)\s*=\s*["']([^"'#>]+)["']`)

func originOf(raw string) string {
	scheme := strings.Index(raw, "://")
	if scheme < 0 {
		return ""
	}
	after := scheme + 3
	if slash := strings.Index(raw[after:], "/"); slash >= 0 {
		return raw[:after+slash]
	}
	return raw
}

func directoryOf(raw string) string {
	trimmed := raw
	if cut := strings.IndexAny(trimmed, "?#"); cut >= 0 {
		trimmed = trimmed[:cut]
	}
	scheme := strings.Index(trimmed, "://")
	start := 0
	if scheme >= 0 {
		start = scheme + 3
	}
	if slash := strings.LastIndex(trimmed[start:], "/"); slash >= 0 {
		return trimmed[:start+slash+1]
	}
	return trimmed + "/"
}

func resolveLink(link, origin, directory string) string {
	if cut := strings.Index(link, "#"); cut >= 0 {
		link = link[:cut]
	}
	link = strings.TrimSpace(link)
	if link == "" {
		return ""
	}
	var candidate string
	switch {
	case strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://"):
		candidate = link
	case strings.HasPrefix(link, "//"):
		scheme := "https"
		if index := strings.Index(origin, "://"); index >= 0 {
			scheme = origin[:index]
		}
		candidate = scheme + ":" + link
	case strings.HasPrefix(link, "/"):
		candidate = origin + link
	case strings.HasPrefix(link, "javascript:"), strings.HasPrefix(link, "mailto:"), strings.HasPrefix(link, "data:"), strings.HasPrefix(link, "tel:"):
		return ""
	default:
		candidate = directory + link
	}
	if strings.HasPrefix(candidate, origin) {
		return candidate
	}
	return ""
}

func extractLinks(body []byte, base string, limit int) []string {
	origin := originOf(base)
	if origin == "" {
		return nil
	}
	directory := directoryOf(base)
	seen := make(map[string]bool)
	var out []string
	for _, match := range linkPattern.FindAllSubmatch(body, -1) {
		link := resolveLink(string(match[1]), origin, directory)
		if link == "" || link == base || seen[link] {
			continue
		}
		seen[link] = true
		out = append(out, link)
		if len(out) >= limit {
			break
		}
	}
	return out
}
