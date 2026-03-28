package view

import (
	"encoding/json"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"cycle/exchange"
	"cycle/models"

	"github.com/wyx0k/fkit"
	"github.com/wyx0k/fkit/log"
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
	temps    map[string]bool // tracks which sources are temp (skip DB)
}

func newNode() *node {
	return &node{
		children: make(map[string]*node),
		sources:  make(map[string]any),
		temps:    make(map[string]bool),
	}
}

// ViewTree is the singleton view tree. Access via GetView().
type ViewTree struct {
	mu            sync.RWMutex
	root          *node
	dataVersion   atomic.Int64 // updated on every Upsert/Del
	structVersion atomic.Int64 // updated only when paths are added or pruned
}

// GetView returns the global singleton view tree.
var GetView = sync.OnceValue(func() *ViewTree {
	return &ViewTree{root: newNode()}
})

func splitPath(path string) []string {
	path = strings.Trim(path, "|")
	if path == "" {
		return nil
	}
	return strings.Split(path, "|")
}

func (v *ViewTree) upsertMem(path, source string, data any, temp bool) (isNew bool) {
	segs := splitPath(path)
	n := v.root
	for _, seg := range segs {
		child, ok := n.children[seg]
		if !ok {
			child = newNode()
			n.children[seg] = child
			isNew = true
		}
		n = child
	}
	n.sources[source] = data
	n.temps[source] = temp
	return
}

// DataVersion returns the unix timestamp (seconds) of the last data mutation.
func (v *ViewTree) DataVersion() int64 {
	return v.dataVersion.Load()
}

// StructVersion returns the unix timestamp (seconds) of the last structural change (path added or pruned).
func (v *ViewTree) StructVersion() int64 {
	return v.structVersion.Load()
}

func (v *ViewTree) bumpData() {
	v.dataVersion.Store(time.Now().Unix())
}

func (v *ViewTree) bumpStruct() {
	now := time.Now().Unix()
	v.structVersion.Store(now)
	v.dataVersion.Store(now)
}

// Upsert sets data for the given source at path, publishes, and persists to DB unless temp is true.
func (v *ViewTree) Upsert(path, source string, data any, temp bool) {
	v.mu.Lock()
	isNew := v.upsertMem(path, source, data, temp)
	v.mu.Unlock()

	if !temp {
		if err := models.UpsertViewNode(path, source, data); err != nil {
			log.Warnf("[view] persist failed path=%s source=%s: %v", path, source, err)
		}
	}
	if isNew {
		v.bumpStruct()
	} else {
		v.bumpData()
	}
	exchange.GetExchange().Publish(viewTopic, &ViewMsg{Op: OpUpsert, Path: path, Source: source, Data: data})
	log.Debugf("[view] [source %s]:%s updated", source, path)
}

// Del removes the source entry at path, deletes from DB (unless temp), and publishes.
// If the node becomes empty (no sources and no children), it is pruned from the tree.
func (v *ViewTree) Del(path, source string) {
	v.mu.Lock()
	segs := splitPath(path)
	// track parent chain for pruning |a|b|c
	parents := make([]*node, 0, len(segs))
	n := v.root
	for _, seg := range segs {
		child, ok := n.children[seg]
		if !ok {
			v.mu.Unlock()
			return
		}
		parents = append(parents, n)
		n = child
	}
	if _, exist := n.sources[source]; !exist {
		v.mu.Unlock()
		return
	}
	temp := n.temps[source]
	delete(n.sources, source)
	delete(n.temps, source)

	// prune empty nodes bottom-up
	pruned := false
	for i := len(segs) - 1; i >= 0; i-- {
		cur := parents[i].children[segs[i]]
		if len(cur.sources) == 0 && len(cur.children) == 0 {
			delete(parents[i].children, segs[i])
			pruned = true
		} else {
			break
		}
	}
	v.mu.Unlock()

	if !temp {
		models.DelViewNode(path, source)
	}
	if pruned {
		v.bumpStruct()
	} else {
		v.bumpData()
	}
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

// NodeView is the tree-shaped result returned by Query.
type NodeView struct {
	Sources  map[string]any       `json:"sources,omitempty"`
	Children map[string]*NodeView `json:"children,omitempty"`
}

func buildNodeView(n *node, showSource bool) *NodeView {
	nv := &NodeView{}
	if showSource && len(n.sources) > 0 {
		nv.Sources = make(map[string]any, len(n.sources))
		for k, v := range n.sources {
			nv.Sources[k] = v
		}
	}
	if len(n.children) > 0 {
		nv.Children = make(map[string]*NodeView, len(n.children))
		for k, child := range n.children {
			nv.Children[k] = buildNodeView(child, showSource)
		}
	}
	return nv
}

// Query returns the node at path.
// - path empty: returns first-level children keys only.
// - path ends with "*": returns full subtree rooted at the prefix.
// - otherwise: returns sources (if showSource) and one-level children keys of the exact node.
// showSource controls whether sources data is included at every level.
func (v *ViewTree) Query(path string, showSource bool) *NodeView {
	deep := strings.HasSuffix(path, "*")
	if deep {
		path = strings.TrimRight(strings.TrimSuffix(path, "*"), "|")
	}

	segs := splitPath(path)
	v.mu.RLock()
	defer v.mu.RUnlock()
	n := v.root
	for _, seg := range segs {
		child, ok := n.children[seg]
		if !ok {
			return nil
		}
		n = child
	}

	if deep {
		return buildNodeView(n, showSource)
	}

	// shallow: sources (if showSource) + one-level children keys only
	nv := &NodeView{}
	if showSource && len(n.sources) > 0 {
		nv.Sources = make(map[string]any, len(n.sources))
		for k, val := range n.sources {
			nv.Sources[k] = val
		}
	}
	if len(n.children) > 0 {
		nv.Children = make(map[string]*NodeView, len(n.children))
		for k := range n.children {
			nv.Children[k] = &NodeView{}
		}
	}
	return nv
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
			vt.upsertMem(node.Path, node.Source, data, false)
		}
	}
	vt.mu.Unlock()
	ctx.Logger().Infof("[view] loaded %d nodes from db", len(nodes))
	return nil, nil
}
