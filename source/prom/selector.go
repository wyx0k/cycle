package prom

import (
	"strings"

	"cycle/models"
)

// Matches returns true if the given labels satisfy the selector.
// Outer slice = OR, inner slice = AND. Term "*" = all, "foo" = exact, "foo*" = prefix.
func selectorMatches(sel models.Selector, labels []string) bool {
	if len(sel) == 0 {
		return true
	}
	set := make(map[string]struct{}, len(labels))
	for _, l := range labels {
		set[l] = struct{}{}
	}
	for _, andGroup := range sel {
		if matchesAndGroup(andGroup, set) {
			return true
		}
	}
	return false
}

func matchesAndGroup(terms []string, set map[string]struct{}) bool {
	for _, term := range terms {
		if !matchesTerm(term, set) {
			return false
		}
	}
	return true
}

func matchesTerm(term string, set map[string]struct{}) bool {
	if term == "*" {
		return true
	}
	if strings.HasSuffix(term, "*") {
		prefix := term[:len(term)-1]
		for l := range set {
			if strings.HasPrefix(l, prefix) {
				return true
			}
		}
		return false
	}
	_, ok := set[term]
	return ok
}
