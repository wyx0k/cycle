package prom

import (
	"context"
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
	// startWorker launches a new worker goroutine; captured from fkit ctx at Start time.
	startWorker func(src models.PromSource) error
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
	// capture ctx capabilities so NotifySourceChanged can start new workers later
	m.startWorker = func(src models.PromSource) error {
		return addWorker(m, src, ctx)
	}

	sources, err := models.ListPromSources()
	if err != nil {
		return fmt.Errorf("prom: load sources: %w", err)
	}
	for _, src := range sources {
		if !src.Enabled {
			continue
		}
		if err := m.startWorker(src); err != nil {
			return err
		}
	}
	globalManager = m
	return nil
}

// NotifySourceChanged is called by the service layer after a PromSource is
// created, updated, or deleted.
// - new/re-enabled source  → start a new worker
// - updated source         → update config + trigger rule reload
// - disabled/deleted       → stop the worker
func NotifySourceChanged(sourceID uint) {
	if globalManager == nil {
		return
	}
	src, err := models.GetPromSource(sourceID)

	globalManager.mu.RLock()
	_, exists := globalManager.workers[sourceID]
	globalManager.mu.RUnlock()

	// deleted or disabled — stop if running
	if err != nil || !src.Enabled {
		if exists {
			globalManager.stopWorker(sourceID)
			log.Infof("[prom] source id=%d stopped", sourceID)
		}
		return
	}

	if exists {
		// stop the old worker and start a fresh one with the new config
		globalManager.stopWorker(sourceID)
		if err := globalManager.startWorker(*src); err != nil {
			log.Warnf("[prom] source %q failed to restart: %v", src.Name, err)
		}
		log.Infof("[prom] source %q restarted with new config", src.Name)
	} else {
		// new source — start a worker
		if err := globalManager.startWorker(*src); err != nil {
			log.Warnf("[prom] source %q failed to start: %v", src.Name, err)
		}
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

	// give the worker its own cancel so stopWorker can terminate its goroutine
	workerCtx, cancel := context.WithCancel(ctx.Ctx())
	w.cancel = cancel

	ctx.SafeGo(func() {
		w.run(workerCtx, interval, models.ListPromRules)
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
