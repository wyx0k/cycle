package reactor

import (
	"strings"
	"sync"

	"cycle/exchange"
	"cycle/view"

	"github.com/wyx0k/fkit"
)

// ReactorRegistryInfo describes a single path+source subscription within a Reactor.
type ReactorRegistryInfo struct {
	Path    string
	Source  string
	Handler func(msg *view.ViewMsg)
}

// Reactor is implemented by any component that wants to react to view changes.
type Reactor interface {
	RegistryInfo() []ReactorRegistryInfo
	Handle(msg *view.ViewMsg)
}

// entry holds a compiled registration for fast dispatch.
type entry struct {
	path    string
	source  string
	handler func(msg *view.ViewMsg)
}

// ReactorMgr dispatches view messages to registered reactors.
type ReactorMgr struct {
	mu      sync.RWMutex
	entries []entry
}

var GetReactorManager = sync.OnceValue(func() *ReactorMgr {
	return &ReactorMgr{}
})

// Register adds a Reactor's subscriptions to the manager.
func (m *ReactorMgr) Register(r Reactor) {
	infos := r.RegistryInfo()
	entries := make([]entry, 0, len(infos))
	for _, info := range infos {
		entries = append(entries, entry{
			path:    strings.TrimRight(info.Path, "/"),
			source:  info.Source,
			handler: info.Handler,
		})
	}
	m.mu.Lock()
	m.entries = append(m.entries, entries...)
	m.mu.Unlock()
}

// dispatch fans out a ViewMsg to all matching entries.
// Path matching rules:
//   - "" or "*"    → any path
//   - "a/b/*"      → prefix match: "a/b", "a/b/c", "a/b/c/d"
//   - "a/b"        → exact match only
//
// Source matching rules:
//   - "" or "*"    → any source
//   - "sensor"     → exact match only
func (m *ReactorMgr) dispatch(msg *view.ViewMsg) {
	msgPath := strings.TrimRight(msg.Path, "/")

	m.mu.RLock()
	entries := m.entries
	m.mu.RUnlock()

	for _, e := range entries {
		if !matchPath(e.path, msgPath) {
			continue
		}
		if e.source != "" && e.source != "*" && e.source != msg.Source {
			continue
		}
		e.handler(msg)
	}
}

// matchPath matches registered pattern against msgPath.
//
//   - ""  or "*"        → match any path
//   - "device/*"        → prefix match: matches "device/x", "device/x/y", etc.
//   - "device"          → exact match only
func matchPath(registered, msgPath string) bool {
	if registered == "" || registered == "*" {
		return true
	}
	if strings.HasSuffix(registered, "/*") {
		prefix := registered[:len(registered)-2]
		return msgPath == prefix || strings.HasPrefix(msgPath, prefix+"/")
	}
	return registered == msgPath
}

// Init is the fkit InitHook for reactor. Subscribes to the "view" topic.
// exchange.Init must run before this hook.
func Init[T any](_ *fkit.FkitContext[T]) (fkit.CloseHook[T], error) {
	m := GetReactorManager()
	sub := exchange.GetExchange().Subscribe("view", func(msg *exchange.Msg) {
		vm, ok := msg.Data.(*view.ViewMsg)
		if !ok {
			return
		}
		m.dispatch(vm)
	})
	return func(_ *fkit.FkitContext[T], _ int) error {
		exchange.GetExchange().Unsubscribe("view", sub)
		return nil
	}, nil
}
