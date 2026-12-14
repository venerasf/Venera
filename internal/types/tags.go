package types

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// TagKey maps each rune to a common representative of its strings.EqualFold class.
func TagKey(name string) string {
	return strings.Map(func(r rune) rune {
		if r < utf8.RuneSelf {
			if 'a' <= r && r <= 'z' {
				return r - ('a' - 'A')
			}
			return r
		}
		// SimpleFold visits the class in ascending order and then wraps.
		for {
			next := unicode.SimpleFold(r)
			if next <= r {
				return next
			}
			r = next
		}
	}, name)
}

type TagSet map[string]bool

// Add reports whether name introduced a distinct tag.
func (set TagSet) Add(name string) bool {
	key := TagKey(name)
	if set[key] {
		return false
	}
	set[key] = true
	return true
}

// UniqueTags keeps the first spelling and declaration order for display.
func UniqueTags(names []string) []string {
	if len(names) < 2 {
		return names
	}
	seen := make(TagSet, len(names))
	result := make([]string, 0, len(names))
	for _, name := range names {
		if seen.Add(name) {
			result = append(result, name)
		}
	}
	return result
}

// TagSearch holds case-insensitive substrings for catalog and package searches.
type TagSearch []string

func NewTagSearch(terms []string) TagSearch {
	var queries TagSearch
	seen := make(map[string]bool)
	for _, term := range terms {
		query := TagKey(strings.TrimSpace(term))
		if query != "" && !seen[query] {
			queries = append(queries, query)
			seen[query] = true
		}
	}
	return queries
}

func (queries TagSearch) Matches(tags []string) bool {
	for _, tag := range tags {
		tag = TagKey(tag)
		for _, query := range queries {
			if strings.Contains(tag, query) {
				return true
			}
		}
	}
	return false
}
