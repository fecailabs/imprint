package fingerprint

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/fecailabs/imprint/internal/fetch"
	"github.com/fecailabs/imprint/internal/techdb"
)

type Match struct {
	Name       string   `json:"name"`
	Version    string   `json:"version,omitempty"`
	Categories []string `json:"categories,omitempty"`
	CPE        string   `json:"cpe,omitempty"`
	Confidence int      `json:"confidence"`
}

type Engine struct {
	catalog *techdb.Catalog
	byName  map[string]*techdb.Technology
}

type surfaces struct {
	headers     map[string]string
	headerNames map[string]bool
	cookies     map[string]string
	meta        map[string]string
	scripts     []string
	inline      string
	html        string
	url         string
}

type detection struct {
	version    string
	confidence int
}

var (
	metaPattern   = regexp.MustCompile(`(?is)<meta[^>]+>`)
	metaName      = regexp.MustCompile(`(?i)(?:name|property|http-equiv)\s*=\s*["']([^"']+)["']`)
	metaContent   = regexp.MustCompile(`(?i)content\s*=\s*["']([^"']*)["']`)
	scriptPattern = regexp.MustCompile(`(?is)<script[^>]+src\s*=\s*["']([^"']+)["']`)
	inlinePattern = regexp.MustCompile(`(?is)<script(?:\s[^>]*)?>(.*?)</script>`)
)

func NewEngine(catalog *techdb.Catalog) *Engine {
	byName := make(map[string]*techdb.Technology, len(catalog.Technologies))
	for index := range catalog.Technologies {
		technology := &catalog.Technologies[index]
		byName[technology.Name] = technology
	}
	return &Engine{catalog: catalog, byName: byName}
}

func buildSurfaces(response *fetch.Response) surfaces {
	headers := make(map[string]string)
	headerNames := make(map[string]bool)
	for key, values := range response.Headers {
		lower := strings.ToLower(key)
		headers[lower] = strings.Join(values, " ")
		headerNames[lower] = true
	}
	cookies := make(map[string]string)
	for _, cookie := range response.Cookies {
		cookies[cookie.Name] = cookie.Value
	}
	body := string(response.Body)
	meta := make(map[string]string)
	for _, tag := range metaPattern.FindAllString(body, -1) {
		name := metaName.FindStringSubmatch(tag)
		content := metaContent.FindStringSubmatch(tag)
		if name != nil && content != nil {
			meta[strings.ToLower(name[1])] = content[1]
		}
	}
	var scripts []string
	for _, match := range scriptPattern.FindAllStringSubmatch(body, -1) {
		scripts = append(scripts, match[1])
	}
	var inline strings.Builder
	for _, match := range inlinePattern.FindAllStringSubmatch(body, -1) {
		if strings.TrimSpace(match[1]) != "" {
			inline.WriteString(match[1])
			inline.WriteByte('\n')
		}
	}
	return surfaces{
		headers:     headers,
		headerNames: headerNames,
		cookies:     cookies,
		meta:        meta,
		scripts:     scripts,
		inline:      inline.String(),
		html:        body,
		url:         response.URL,
	}
}

func applyVersion(template string, submatches []string) string {
	if template == "" {
		return ""
	}
	result := template
	for index := len(submatches) - 1; index >= 1; index-- {
		result = strings.ReplaceAll(result, "\\"+strconv.Itoa(index), submatches[index])
	}
	return strings.TrimSpace(result)
}

func testPatterns(patterns []techdb.Pattern, subject string) (bool, string, int) {
	for _, pattern := range patterns {
		submatches := pattern.Regex.FindStringSubmatch(subject)
		if submatches != nil {
			return true, applyVersion(pattern.Version, submatches), pattern.Confidence
		}
	}
	return false, "", 0
}

func record(found map[string]detection, name, version string, confidence int) {
	existing, ok := found[name]
	if !ok {
		found[name] = detection{version: version, confidence: confidence}
		return
	}
	if existing.version == "" && version != "" {
		existing.version = version
	}
	if confidence > existing.confidence {
		existing.confidence = confidence
	}
	found[name] = existing
}

func stripName(raw string) string {
	if index := strings.Index(raw, "\\;"); index >= 0 {
		return strings.TrimSpace(raw[:index])
	}
	return strings.TrimSpace(raw)
}

func (e *Engine) scan(view surfaces) map[string]detection {
	found := make(map[string]detection)
	for index := range e.catalog.Technologies {
		technology := &e.catalog.Technologies[index]
		matched, version, confidence := e.evaluate(technology, view)
		if matched {
			record(found, technology.Name, version, confidence)
		}
	}
	return found
}

func (e *Engine) evaluate(technology *techdb.Technology, view surfaces) (bool, string, int) {
	for name, patterns := range technology.Headers {
		if !view.headerNames[name] {
			continue
		}
		if ok, version, confidence := testPatterns(patterns, view.headers[name]); ok {
			return true, version, confidence
		}
	}
	for name, patterns := range technology.Cookies {
		value, present := view.cookies[name]
		if !present {
			continue
		}
		if ok, version, confidence := testPatterns(patterns, value); ok {
			return true, version, confidence
		}
	}
	for name, patterns := range technology.Meta {
		value, present := view.meta[name]
		if !present {
			continue
		}
		if ok, version, confidence := testPatterns(patterns, value); ok {
			return true, version, confidence
		}
	}
	if ok, version, confidence := testPatterns(technology.HTML, view.html); ok {
		return true, version, confidence
	}
	for _, source := range view.scripts {
		if ok, version, confidence := testPatterns(technology.Script, source); ok {
			return true, version, confidence
		}
	}
	if ok, version, confidence := testPatterns(technology.Scripts, view.inline); ok {
		return true, version, confidence
	}
	if ok, version, confidence := testPatterns(technology.URL, view.url); ok {
		return true, version, confidence
	}
	return false, "", 0
}

func (e *Engine) expand(found map[string]detection) {
	for {
		added := false
		for name := range found {
			technology, ok := e.byName[name]
			if !ok {
				continue
			}
			for _, implied := range technology.Implies {
				target := stripName(implied)
				if _, present := found[target]; !present {
					found[target] = detection{confidence: 100}
					added = true
				}
			}
		}
		if !added {
			break
		}
	}
	for name := range found {
		technology, ok := e.byName[name]
		if !ok {
			continue
		}
		for _, excluded := range technology.Excludes {
			delete(found, stripName(excluded))
		}
	}
	for name := range found {
		technology, ok := e.byName[name]
		if !ok {
			continue
		}
		for _, required := range technology.Requires {
			if _, present := found[stripName(required)]; !present {
				delete(found, name)
				break
			}
		}
	}
}

func (e *Engine) Analyze(response *fetch.Response) []Match {
	view := buildSurfaces(response)
	found := e.scan(view)
	e.expand(found)

	matches := make([]Match, 0, len(found))
	for name, info := range found {
		var categories []string
		var cpe string
		if technology, ok := e.byName[name]; ok {
			categories = e.catalog.CategoryNames(technology.Categories)
			cpe = technology.CPE
		}
		matches = append(matches, Match{
			Name:       name,
			Version:    info.version,
			Categories: categories,
			CPE:        cpe,
			Confidence: info.confidence,
		})
	}
	sort.Slice(matches, func(a, b int) bool {
		return matches[a].Name < matches[b].Name
	})
	return matches
}
