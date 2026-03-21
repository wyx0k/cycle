package view

import (
	"encoding/json"
	"strings"
	"sync"

	"cycle/exchange"
	"cycle/models"

	"github.com/wyx0k/fkit"
)

const viewTopic = "view"

// Op represents the type of view change.
type Op string

const (
	OpUpsert Op = "upsert"
	OpDel    Op = "del"
)

// ViewMsg is published to the exchange on every view mutation.
type ViewMsg struct {
	Op     Op
	Path   string
	Source string
	Data   any
}

type node struct {
	children map[string]*node
	sources  map[string]any
}

func newNode() *node {
	return &node{
		children: make(map[string]*node),
		sources:  make(map[string]any),
	}
}

// ViewTree is the singleton view tree. Access via GetView().
type ViewTree struct {
	mu   sync.RWMutex
	root *node
}

// GetView returns the global singleton view tree.
var GetView = sync.OnceValue(func() *ViewTree {
	return &ViewTree{root: newNode()}
})

func splitPath(path string) []string {
	path = strings.Trim(path, "/")
	if path == "" {
		return nil
	}
	return strings.Split(path, "/")
}

func (v *ViewTree) upsertMem(path, source string, data any) {
	segs := splitPath(path)
	n := v.root
	for _, seg := range segs {
		child, ok := n.children[seg]
		if !ok {
			child = newNode()
			n.children[seg] = child
		}
		n = child
	}
	n.sources[source] = data
}

// Upsert sets data for the given source at path, persists to DB, and publishes.
func (v *ViewTree) Upsert(path, source string, data any) {
	v.mu.Lock()
	v.upsertMem(path, source, data)
	v.mu.Unlock()

	models.UpsertViewNode(path, source, data)
	exchange.GetExchange().Publish(viewTopic, &ViewMsg{Op: OpUpsert, Path: path, Source: source, Data: data})
}

// Del removes the source entry at path, deletes from DB, and publishes.
func (v *ViewTree) Del(path, source string) {
	v.mu.Lock()
	segs := splitPath(path)
	n := v.root
	for _, seg := range segs {
		child, ok := n.children[seg]
		if !ok {
			v.mu.Unlock()
			return
		}
		n = child
	}
	delete(n.sources, source)
	v.mu.Unlock()

	models.DelViewNode(path, source)
	exchange.GetExchange().Publish(viewTopic, &ViewMsg{Op: OpDel, Path: path, Source: source})
}

// Get returns the data for the given source at path.
func (v *ViewTree) Get(path, source string) (any, bool) {
	segs := splitPath(path)
	v.mu.RLock()
	defer v.mu.RUnlock()
	n := v.root
	for _, seg := range segs {
		child, ok := n.children[seg]
		if !ok {
			return nil, false
		}
		n = child
	}
	data, ok := n.sources[source]
	return data, ok
}

// Init is the fkit InitHook for view. Loads persisted ViewNodes into memory.
// models.Init must run before this hook.
func Init[T any](ctx *fkit.FkitContext[T]) (fkit.CloseHook[T], error) {
	nodes, err := models.LoadViewNodes()
	if err != nil {
		return nil, err
	}
	vt := GetView()
	vt.mu.Lock()
	for _, node := range nodes {
		var data any
		if json.Unmarshal(node.Data, &data) == nil {
			vt.upsertMem(node.Path, node.Source, data)
		}
	}
	vt.mu.Unlock()
	ctx.Logger().Infof("[view] loaded %d nodes from db", len(nodes))
	return nil, nil
}
