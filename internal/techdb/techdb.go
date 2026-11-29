package techdb

import (
	"encoding/json"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Pattern struct {
	Regex      *regexp.Regexp
	Version    string
	Confidence int
}

type Technology struct {
	Name       string
	Categories []int
	Headers    map[string][]Pattern
	Cookies    map[string][]Pattern
	Meta       map[string][]Pattern
	HTML       []Pattern
	Script     []Pattern
	Scripts    []Pattern
	URL        []Pattern
	Implies    []string
	Requires   []string
	Excludes   []string
	Website    string
	CPE        string
}

type Catalog struct {
	Technologies []Technology
	Categories   map[int]string
}

type flexStrings []string

func (f *flexStrings) UnmarshalJSON(b []byte) error {
	trimmed := strings.TrimSpace(string(b))
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	if trimmed[0] == '[' {
		var arr []string
		if err := json.Unmarshal(b, &arr); err != nil {
			return err
		}
		*f = arr
		return nil
	}
	var single string
	if err := json.Unmarshal(b, &single); err != nil {
		return err
	}
	*f = flexStrings{single}
	return nil
}

type rawTech struct {
	Cats     []int                  `json:"cats"`
	Headers  map[string]flexStrings `json:"headers"`
	Cookies  map[string]flexStrings `json:"cookies"`
	Meta     map[string]flexStrings `json:"meta"`
	HTML     flexStrings            `json:"html"`
	Script   flexStrings            `json:"scriptSrc"`
	Scripts  flexStrings            `json:"scripts"`
	URL      flexStrings            `json:"url"`
	Implies  flexStrings            `json:"implies"`
	Requires flexStrings            `json:"requires"`
	Excludes flexStrings            `json:"excludes"`
	Website  string                 `json:"website"`
	CPE      string                 `json:"cpe"`
}

func parsePattern(raw string) (Pattern, bool) {
	parts := strings.Split(raw, "\\;")
	expr := parts[0]
	pattern := Pattern{Confidence: 100}
	for _, token := range parts[1:] {
		if value, ok := strings.CutPrefix(token, "version:"); ok {
			pattern.Version = value
		} else if value, ok := strings.CutPrefix(token, "confidence:"); ok {
			if parsed, err := strconv.Atoi(value); err == nil {
				pattern.Confidence = parsed
			}
		}
	}
	compiled, err := regexp.Compile("(?i)" + expr)
	if err != nil {
		return Pattern{}, false
	}
	pattern.Regex = compiled
	return pattern, true
}

func compileList(values flexStrings) []Pattern {
	out := make([]Pattern, 0, len(values))
	for _, value := range values {
		if pattern, ok := parsePattern(value); ok {
			out = append(out, pattern)
		}
	}
	return out
}

func compileMap(values map[string]flexStrings) map[string][]Pattern {
	if len(values) == 0 {
		return nil
	}
	out := make(map[string][]Pattern, len(values))
	for key, list := range values {
		out[strings.ToLower(key)] = compileList(list)
	}
	return out
}

func parseTechnologies(raw map[string]rawTech) []Technology {
	technologies := make([]Technology, 0, len(raw))
	for name, entry := range raw {
		technologies = append(technologies, Technology{
			Name:       name,
			Categories: entry.Cats,
			Headers:    compileMap(entry.Headers),
			Cookies:    compileMap(entry.Cookies),
			Meta:       compileMap(entry.Meta),
			HTML:       compileList(entry.HTML),
			Script:     compileList(entry.Script),
			Scripts:    compileList(entry.Scripts),
			URL:        compileList(entry.URL),
			Implies:    entry.Implies,
			Requires:   entry.Requires,
			Excludes:   entry.Excludes,
			Website:    entry.Website,
			CPE:        entry.CPE,
		})
	}
	return technologies
}

func Load(extraFiles ...string) (*Catalog, error) {
	var rawCategories map[string]string
	if err := json.Unmarshal([]byte(categoriesJSON), &rawCategories); err != nil {
		return nil, err
	}
	categories := make(map[int]string, len(rawCategories))
	for key, name := range rawCategories {
		if id, err := strconv.Atoi(key); err == nil {
			categories[id] = name
		}
	}

	var rawTechnologies map[string]rawTech
	if err := json.Unmarshal([]byte(technologiesJSON), &rawTechnologies); err != nil {
		return nil, err
	}
	technologies := parseTechnologies(rawTechnologies)

	for _, path := range extraFiles {
		if path == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var extra map[string]rawTech
		if err := json.Unmarshal(data, &extra); err != nil {
			return nil, err
		}
		technologies = append(technologies, parseTechnologies(extra)...)
	}

	sort.Slice(technologies, func(a, b int) bool {
		return technologies[a].Name < technologies[b].Name
	})
	return &Catalog{Technologies: technologies, Categories: categories}, nil
}

func (c *Catalog) CategoryNames(ids []int) []string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		if name, ok := c.Categories[id]; ok {
			names = append(names, name)
		}
	}
	return names
}
