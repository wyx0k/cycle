package prom

import (
	"strings"

	"cycle/models"
)

// activeRule is a resolved rule ready for execution.
type activeRule struct {
	id   uint
	name string
	expr string
}

// buildRuleGroups filters rules matching the source selector and splits into groups of groupSize.
func buildRuleGroups(src models.PromSource, allRules []models.PromRule, groupSize int) [][]activeRule {
	var matched []activeRule
	for _, r := range allRules {
		if !r.Enabled {
			continue
		}
		if selectorMatches(src.Selector, []string(r.Labels)) {
			matched = append(matched, activeRule{id: r.ID, name: r.Name, expr: r.Expr})
		}
	}
	if len(matched) == 0 {
		return nil
	}
	var groups [][]activeRule
	for i := 0; i < len(matched); i += groupSize {
		end := min(i+groupSize, len(matched))
		groups = append(groups, matched[i:end])
	}
	return groups
}

func groupKey(group []activeRule) string {
	var sb strings.Builder
	for i, r := range group {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(r.expr)
	}
	return sb.String()
}
