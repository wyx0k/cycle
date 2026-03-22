package prom

import (
	"fmt"
	"sync"
	"time"

	"cycle/models"

	"github.com/prometheus/client_golang/api"
	promv1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/wyx0k/fkit"
	"github.com/wyx0k/fkit/log"
)

const defaultGroupSize = 5

// Manager owns all sourceWorkers and is the single entry point for
// lifecycle events (start, source changed, rule changed).
type Manager struct {
	mu        sync.RWMutex
	workers   map[uint]*sourceWorker // keyed by PromSource.ID
	groupSize int
}

var globalManager *Manager

// Start initialises the manager, loads all enabled sources from DB, and
// launches their workers. Called once from source.Init.
func Start[T any](ctx *fkit.FkitContext[T], groupSize int) error {
	if groupSize <= 0 {
		groupSize = defaultGroupSize
	}
	m := &Manager{
		workers:   make(map[uint]*sourceWorker),
		groupSize: groupSize,
	}
	globalManager = m

	sources, err := models.ListPromSources()
	if err != nil {
		return fmt.Errorf("prom: load sources: %w", err)
	}
	for _, src := range sources {
		if !src.Enabled {
			continue
		}
		if err := addWorker(m, src, ctx); err != nil {
			return err
		}
	}
	return nil
}

// StartOne starts a single new source worker at runtime (e.g. after API create).
func StartOne[T any](sourceID uint, ctx *fkit.FkitContext[T]) error {
	if globalManager == nil {
		return fmt.Errorf("prom: manager not initialised")
	}
	src, err := models.GetPromSource(sourceID)
	if err != nil {
		return fmt.Errorf("prom: source %d not found: %w", sourceID, err)
	}
	if !src.Enabled {
		return nil
	}
	return addWorker(globalManager, *src, ctx)
}

// NotifySourceChanged is called by the service layer after a PromSource is
// created, updated, or deleted. It performs an incremental adjustment:
// - updated source → update config + trigger rule reload
// - disabled/deleted → stop the worker
// For new sources, call StartOne explicitly after creation.
func NotifySourceChanged(sourceID uint) {
	if globalManager == nil {
		return
	}
	src, err := models.GetPromSource(sourceID)

	globalManager.mu.RLock()
	w, exists := globalManager.workers[sourceID]
	globalManager.mu.RUnlock()

	// deleted or disabled
	if err != nil || !src.Enabled {
		if exists {
			globalManager.stopWorker(sourceID)
			log.Infof("[prom] source id=%d stopped", sourceID)
		}
		return
	}

	if exists {
		w.reloadSource(*src)
		w.triggerReload()
		log.Infof("[prom] source %q config updated", src.Name)
	}
}

// NotifyRuleChanged is called by the service layer after any PromRule is
// created, updated (expr/labels/enabled), or deleted.
// All workers re-evaluate their selector against the updated rule set.
func NotifyRuleChanged() {
	if globalManager == nil {
		return
	}
	globalManager.mu.RLock()
	workers := make([]*sourceWorker, 0, len(globalManager.workers))
	for _, w := range globalManager.workers {
		workers = append(workers, w)
	}
	globalManager.mu.RUnlock()

	for _, w := range workers {
		w.triggerReload()
	}
}

// --- internal ---

func addWorker[T any](m *Manager, src models.PromSource, ctx *fkit.FkitContext[T]) error {
	interval, err := parseInterval(src)
	if err != nil {
		return err
	}
	client, err := api.NewClient(api.Config{Address: src.URL})
	if err != nil {
		return fmt.Errorf("prom: source %q create client: %w", src.Name, err)
	}
	w := newSourceWorker(src, promv1.NewAPI(client), m.groupSize)
	runCtx := ctx.Ctx()

	ctx.SafeGo(func() {
		w.run(runCtx, interval, models.ListPromRules)
	}, "prom:"+src.Name)

	m.mu.Lock()
	m.workers[src.ID] = w
	m.mu.Unlock()

	log.Infof("[prom] source %q started, interval=%s", src.Name, interval)
	return nil
}

func (m *Manager) stopWorker(id uint) {
	m.mu.Lock()
	w, ok := m.workers[id]
	if ok {
		delete(m.workers, id)
	}
	m.mu.Unlock()
	if ok && w.cancel != nil {
		w.cancel()
	}
}

func parseInterval(src models.PromSource) (time.Duration, error) {
	if src.Interval == "" {
		return 30 * time.Second, nil
	}
	d, err := time.ParseDuration(src.Interval)
	if err != nil {
		return 0, fmt.Errorf("prom: source %q invalid interval %q: %w", src.Name, src.Interval, err)
	}
	return d, nil
}
