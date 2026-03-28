package prom

import (
	"encoding/json"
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

// Delete removes the entry for the given rule name. Returns true if the map is now empty.
func (d *PromData) Delete(name string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.rules, name)
	return len(d.rules) == 0
}

// Len returns the number of rule entries.
func (d *PromData) Len() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.rules)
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

// MarshalJSON serialises as map[ruleName]PromEntry (version is runtime-only).
func (d *PromData) MarshalJSON() ([]byte, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	m := make(map[string]PromEntry, len(d.rules))
	for name, re := range d.rules {
		m[name] = re.entry
	}
	return json.Marshal(m)
}

// UnmarshalJSON restores from map[ruleName]PromEntry; versions start at 0.
func (d *PromData) UnmarshalJSON(b []byte) error {
	var m map[string]PromEntry
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.rules = make(map[string]*ruleEntry, len(m))
	for name, entry := range m {
		d.rules[name] = &ruleEntry{entry: entry}
	}
	return nil
}
