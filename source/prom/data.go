package prom

import (
	"sync"
	"time"
)

// PromEntry holds the result of a single promql query for one time series.
type PromEntry struct {
	Labels    map[string]string `json:"labels"`
	Value     float64           `json:"value"`
	Timestamp time.Time         `json:"timestamp"`
}

type ruleEntry struct {
	entry   PromEntry
	version uint64
}

// PromData is stored in the view tree as the data for a prom source node.
// Key is rule name → PromEntry. Thread-safe, versioned for change tracking.
type PromData struct {
	mu      sync.RWMutex
	version uint64
	rules   map[string]*ruleEntry
}

func NewPromData() *PromData {
	return &PromData{rules: make(map[string]*ruleEntry)}
}

// Update sets the entry for the given rule name and bumps the global version.
func (d *PromData) Update(name string, entry PromEntry) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.version++
	d.rules[name] = &ruleEntry{entry: entry, version: d.version}
}

// Version returns the current global version of this PromData.
func (d *PromData) Version() uint64 {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.version
}

// Get returns the PromEntry for the given rule name.
func (d *PromData) Get(name string) (PromEntry, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	re, ok := d.rules[name]
	if !ok {
		return PromEntry{}, false
	}
	return re.entry, true
}

// ChangedSince returns rule names that changed after the given version id.
func (d *PromData) ChangedSince(versionID uint64) []string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	var names []string
	for name, re := range d.rules {
		if re.version > versionID {
			names = append(names, name)
		}
	}
	return names
}
