package prom

import (
	"context"
	"strings"
	"sync"
	"time"

	"cycle/models"
	"cycle/view"

	promv1 "github.com/prometheus/client_golang/api/prometheus/v1"
	prommodel "github.com/prometheus/common/model"
	"github.com/wyx0k/fkit/log"
)

const sourceName = "prom"

// sourceWorker manages one PromSource: holds active rule groups and drives ticks.
type sourceWorker struct {
	src       models.PromSource
	api       promv1.API
	groupSize int

	mu     sync.RWMutex
	groups [][]activeRule // current rule groups, each run in its own goroutine per tick

	// tracks which vpaths each rule wrote to last tick, for recovery cleanup
	prevPaths   map[string]map[string]bool // ruleName → set of vpaths
	prevPathsMu sync.Mutex

	reloadCh chan struct{}
	cancel   context.CancelFunc
}

func newSourceWorker(src models.PromSource, api promv1.API, groupSize int) *sourceWorker {
	return &sourceWorker{
		src:       src,
		api:       api,
		groupSize: groupSize,
		prevPaths: make(map[string]map[string]bool),
		reloadCh:  make(chan struct{}, 1),
	}
}

// triggerReload signals the worker to reload its rule groups (non-blocking).
func (w *sourceWorker) triggerReload() {
	select {
	case w.reloadCh <- struct{}{}:
	default:
	}
}

// reload fetches all rules from DB and does an incremental diff:
// only replaces groups whose content changed.
func (w *sourceWorker) reload(allRules []models.PromRule) {
	newGroups := buildRuleGroups(w.src, allRules, w.groupSize)

	w.mu.Lock()
	defer w.mu.Unlock()

	// build lookup of existing group keys
	oldKeys := make(map[string]bool, len(w.groups))
	for _, g := range w.groups {
		oldKeys[groupKey(g)] = true
	}
	newKeys := make(map[string]bool, len(newGroups))
	for _, g := range newGroups {
		newKeys[groupKey(g)] = true
	}

	// only update if something actually changed
	changed := len(oldKeys) != len(newKeys)
	if !changed {
		for k := range newKeys {
			if !oldKeys[k] {
				changed = true
				break
			}
		}
	}
	if changed {
		w.groups = newGroups
		log.Infof("[prom] source %q reloaded: %d rules in %d groups", w.src.Name, countRules(newGroups), len(newGroups))
	}

	// clean up prevPaths entries for rules that no longer exist
	newRuleNames := make(map[string]bool)
	for _, g := range newGroups {
		for _, r := range g {
			newRuleNames[r.name] = true
		}
	}
	w.prevPathsMu.Lock()
	for name := range w.prevPaths {
		if !newRuleNames[name] {
			delete(w.prevPaths, name)
		}
	}
	w.prevPathsMu.Unlock()
}

func (w *sourceWorker) tick(ctx context.Context) {
	w.mu.RLock()
	groups := w.groups
	src := w.src
	w.mu.RUnlock()

	if len(groups) == 0 {
		return
	}

	var wg sync.WaitGroup
	for _, group := range groups {
		wg.Add(1)
		go func(rules []activeRule) {
			defer wg.Done()
			w.execGroup(ctx, src, rules)
		}(group)
	}
	wg.Wait()
}

func (w *sourceWorker) execGroup(ctx context.Context, src models.PromSource, rules []activeRule) {
	for _, rule := range rules {
		result, warnings, err := w.api.Query(ctx, rule.expr, time.Now())
		errPath := "prom|" + src.Name + "|" + rule.name
		if err != nil {
			queryErrData := map[string]string{"name": "Prometheus规则语句查询失败", "rule_name": rule.name, "data_source": src.Name, "error": err.Error()}
			log.Warnf("[prom] %s rule %q query error: %v", src.Name, rule.name, err)
			view.GetView().Upsert(errPath, sourceName, queryErrData, true)
			continue
		}
		// clear previous error node if query recovered
		view.GetView().Del(errPath, sourceName)
		if len(warnings) > 0 {
			log.Warnf("[prom] %s rule %q warnings: %v", src.Name, rule.name, warnings)
		}
		vec, ok := result.(prommodel.Vector)
		if !ok {
			vec = nil
		}

		curPaths := make(map[string]bool, len(vec))
		for _, sample := range vec {
			labels := make(map[string]string, len(sample.Metric))
			for k, v := range sample.Metric {
				labels[string(k)] = string(v)
			}
			entry := PromEntry{
				Labels:    labels,
				Value:     float64(sample.Value),
				Timestamp: sample.Timestamp.Time(),
			}
			vpath := viewPath(src, labels)
			curPaths[vpath] = true
			raw, ok := view.GetView().Get(vpath, sourceName)
			var pd *PromData
			if ok {
				pd, _ = raw.(*PromData)
			}
			if pd == nil {
				pd = NewPromData()
			}
			pd.Update(rule.name, entry)
			view.GetView().Upsert(vpath, sourceName, pd, true)
		}

		// clean up vpaths that had data last tick but not this tick
		w.prevPathsMu.Lock()
		prev := w.prevPaths[rule.name]
		w.prevPaths[rule.name] = curPaths
		w.prevPathsMu.Unlock()

		for vpath := range prev {
			if curPaths[vpath] {
				continue
			}
			raw, ok := view.GetView().Get(vpath, sourceName)
			if !ok {
				continue
			}
			pd, _ := raw.(*PromData)
			if pd == nil {
				continue
			}
			if pd.Delete(rule.name) {
				view.GetView().Del(vpath, sourceName)
			} else {
				view.GetView().Upsert(vpath, sourceName, pd, true)
			}
		}
	}
}

func (w *sourceWorker) run(ctx context.Context, interval time.Duration, allRulesFn func() ([]models.PromRule, error)) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// initial load
	if rules, err := allRulesFn(); err == nil {
		w.reload(rules)
	}
	w.tick(ctx)

	for {
		select {
		case <-ticker.C:
			w.tick(ctx)
		case <-w.reloadCh:
			if rules, err := allRulesFn(); err == nil {
				w.reload(rules)
			}
		case <-ctx.Done():
			return
		}
	}
}

func viewPath(src models.PromSource, labels map[string]string) string {
	parts := []string{strings.Trim(src.ViewPrefix, "|")}
	if v, ok := labels[src.LabelAsPath]; ok && v != "" {
		parts = append(parts, v)
	}
	return strings.Join(parts, "|")
}

func countRules(groups [][]activeRule) int {
	n := 0
	for _, g := range groups {
		n += len(g)
	}
	return n
}
