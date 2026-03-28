package reactor

import (
	"strings"
	"sync"

	"cycle/config"
	"cycle/exchange"
	"cycle/view"

	"github.com/wyx0k/fkit"
)

// ReactorPattern describes a single path+source routing pattern.
type ReactorPattern struct {
	Path   string
	Source string
}

// Reactor is implemented by any component that wants to react to view changes.
type Reactor interface {
	Handle(msg *view.ViewMsg)
}

// reactorEntry holds a reactor and its routing patterns.
type reactorEntry struct {
	reactor  Reactor
	patterns []ReactorPattern
}

// ReactorMgr dispatches view messages to registered reactors.
type ReactorMgr struct {
	mu      sync.RWMutex
	entries []reactorEntry
}

var GetReactorManager = sync.OnceValue(func() *ReactorMgr {
	return &ReactorMgr{}
})

// Register adds a Reactor with its routing patterns to the manager.
func (m *ReactorMgr) Register(r Reactor, patterns []ReactorPattern) {
	m.mu.Lock()
	m.entries = append(m.entries, reactorEntry{reactor: r, patterns: patterns})
	m.mu.Unlock()
}

// dispatch fans out a ViewMsg to all matching reactors.
// For each reactor, patterns are OR-matched; first match triggers Handle once (no duplicates).
func (m *ReactorMgr) dispatch(msg *view.ViewMsg) {
	m.mu.RLock()
	entries := m.entries
	m.mu.RUnlock()

	for _, e := range entries {
		for _, p := range e.patterns {
			if matchPath(p.Path, msg.Path) && matchSource(p.Source, msg.Source) {
				e.reactor.Handle(msg)
				break
			}
		}
	}
}

// matchPath matches a registered pattern against msgPath. Path separator is "|".
//   - "" or "*"   → match any path
//   - "a|b*"      → prefix match: "a|b", "a|b|c", etc.
//   - "a|b"       → exact match only
func matchPath(registered, msgPath string) bool {
	if registered == "" || registered == "*" {
		return true
	}
	if strings.HasSuffix(registered, "*") {
		prefix := strings.TrimRight(registered[:len(registered)-1], "|")
		return msgPath == prefix || strings.HasPrefix(msgPath, prefix+"|")
	}
	return registered == msgPath
}

// matchSource matches a registered source pattern against msgSource.
//   - "" or "*"   → match any source
//   - "foo*"      → prefix match
//   - "foo"       → exact match only
func matchSource(registered, msgSource string) bool {
	if registered == "" || registered == "*" {
		return true
	}
	if strings.HasSuffix(registered, "*") {
		return strings.HasPrefix(msgSource, registered[:len(registered)-1])
	}
	return registered == msgSource
}

// Init is the fkit InitHook for reactor. Subscribes to the "view" topic
// and initialises sub-reactors (e.g. alert reactor).
// exchange.Init must run before this hook.
func Init(ctx *fkit.FkitContext[config.Config]) (fkit.CloseHook[config.Config], error) {
	m := GetReactorManager()
	sub := exchange.GetExchange().Subscribe("view", func(msg *exchange.Msg) {
		vm, ok := msg.Data.(*view.ViewMsg)
		if !ok {
			return
		}
		m.dispatch(vm)
	})

	if _, err := InitAlertReactor(ctx, m); err != nil {
		return nil, err
	}

	return func(_ *fkit.FkitContext[config.Config], _ int) error {
		exchange.GetExchange().Unsubscribe("view", sub)
		return nil
	}, nil
}
