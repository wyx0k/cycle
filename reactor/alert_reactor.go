package reactor

import (
	"sync"
	"time"

	"cycle/config"
	"cycle/view"

	"github.com/wyx0k/fkit"
	"github.com/wyx0k/fkit/log"
)

// trackKey uniquely identifies a tracked alert item.
type trackKey struct {
	path    string
	source  string
	alertID string
}

// trackState holds the timing state for one tracked item.
type trackState struct {
	firstSeen time.Time // when the anomaly first appeared in current streak
	message   string
	data      any
	firing    bool      // true = alert already triggered
	alertTime time.Time // when the alert was triggered
	// for recovery: when the data disappeared in current streak
	goneAt    time.Time
	goneStart bool // true = currently in "gone" streak
}

// AlertReactor watches view changes and produces alerts based on timing thresholds.
type AlertReactor struct {
	conf config.AlertConf

	mu     sync.Mutex
	tracks map[trackKey]*trackState

	// active alerts indexed by path → AlertData (same ref stored in view tree)
	alertsMu sync.RWMutex
	alerts   map[string]*AlertData
}

// NewAlertReactor creates and returns an AlertReactor. Call Register() to wire it.
func NewAlertReactor(conf config.AlertConf) *AlertReactor {
	if conf.TriggerMin <= 0 {
		conf.TriggerMin = 5
	}
	if conf.RecoverMin <= 0 {
		conf.RecoverMin = 5
	}
	return &AlertReactor{
		conf:   conf,
		tracks: make(map[trackKey]*trackState),
		alerts: make(map[string]*AlertData),
	}
}

// ActiveAlerts returns a snapshot of all active alerts across all paths.
func (ar *AlertReactor) ActiveAlerts() []*AlertDetail {
	ar.alertsMu.RLock()
	defer ar.alertsMu.RUnlock()
	var result []*AlertDetail
	for _, ad := range ar.alerts {
		for _, detail := range ad.All() {
			result = append(result, detail)
		}
	}
	return result
}

// Handle is called for view changes that match the reactor's routing patterns.
func (ar *AlertReactor) Handle(msg *view.ViewMsg) {
	if msg.Source == alertSource {
		return // prevent alert self-loop
	}
	switch msg.Op {
	case view.OpUpsert:
		ar.handleUpsert(msg)
	case view.OpDel:
		ar.handleDel(msg)
	}
}

func (ar *AlertReactor) handleUpsert(msg *view.ViewMsg) {
	now := time.Now()
	items := ar.extractItems(msg)

	for alertID, item := range items {
		key := trackKey{path: msg.Path, source: msg.Source, alertID: alertID}
		ar.mu.Lock()
		st, exists := ar.tracks[key]
		if !exists {
			st = &trackState{
				firstSeen: now,
				message:   item.message,
				data:      item.data,
			}
			ar.tracks[key] = st
		} else {
			// data reappeared — reset recovery streak, update data
			st.goneStart = false
			st.goneAt = time.Time{}
			st.message = item.message
			st.data = item.data
		}
		ar.mu.Unlock()
	}
}

func (ar *AlertReactor) handleDel(msg *view.ViewMsg) {
	now := time.Now()
	ar.mu.Lock()
	for key, st := range ar.tracks {
		if key.path == msg.Path && key.source == msg.Source {
			if !st.goneStart {
				st.goneStart = true
				st.goneAt = now
			}
		}
	}
	ar.mu.Unlock()
}

type extractedItem struct {
	message string
	data    any
}

func (ar *AlertReactor) extractItems(msg *view.ViewMsg) map[string]extractedItem {
	items := make(map[string]extractedItem)
	if a, ok := msg.Data.(view.Alertable); ok {
		for id, message := range a.Alerts() {
			items[id] = extractedItem{
				message: message,
				data:    a.GetTargetData(id),
			}
		}
	} else {
		id := msg.Path + "|" + msg.Source
		items[id] = extractedItem{
			message: msg.Path + ":" + msg.Source,
			data:    msg.Data,
		}
	}
	return items
}

// tick is called periodically to evaluate thresholds.
func (ar *AlertReactor) tick() {
	now := time.Now()
	triggerDur := time.Duration(ar.conf.TriggerMin) * time.Minute
	recoverDur := time.Duration(ar.conf.RecoverMin) * time.Minute

	ar.mu.Lock()
	defer ar.mu.Unlock()

	for key, st := range ar.tracks {
		if !st.firing {
			// check trigger: data present continuously for triggerDur
			if !st.firstSeen.IsZero() && !st.goneStart && now.Sub(st.firstSeen) >= triggerDur {
				st.firing = true
				st.alertTime = now
				ar.fireAlert(key, st)
			}
		} else {
			// check recovery: data gone continuously for recoverDur
			if st.goneStart && now.Sub(st.goneAt) >= recoverDur {
				ar.recoverAlert(key)
				delete(ar.tracks, key)
			}
		}
	}
}

func (ar *AlertReactor) fireAlert(key trackKey, st *trackState) {
	detail := &AlertDetail{
		AlertID:    key.alertID,
		Path:       key.path,
		Source:     key.source,
		Message:    st.message,
		TargetData: st.data,
		FirstSeen:  st.firstSeen,
		AlertTime:  st.alertTime,
	}

	ar.alertsMu.Lock()
	ad, ok := ar.alerts[key.path]
	if !ok {
		ad = NewAlertData()
		ar.alerts[key.path] = ad
	}
	ar.alertsMu.Unlock()

	ad.Set(key.alertID, detail)
	// persist alert to view tree
	view.GetView().Upsert(key.path, alertSource, ad, false)
	log.Infof("[alert] FIRED path=%s source=%s id=%s", key.path, key.source, key.alertID)
}

func (ar *AlertReactor) recoverAlert(key trackKey) {
	ar.alertsMu.Lock()
	ad, ok := ar.alerts[key.path]
	ar.alertsMu.Unlock()
	if !ok {
		return
	}

	ad.Delete(key.alertID)
	if ad.Len() == 0 {
		// no more alerts at this path — remove alert source
		view.GetView().Del(key.path, alertSource)
		ar.alertsMu.Lock()
		delete(ar.alerts, key.path)
		ar.alertsMu.Unlock()
	} else {
		view.GetView().Upsert(key.path, alertSource, ad, false)
	}
	log.Infof("[alert] RECOVERED path=%s source=%s id=%s", key.path, key.source, key.alertID)
}

// InitAlertReactor creates the alert reactor, builds routing patterns from config,
// registers it with m, and starts the tick loop.
func InitAlertReactor(ctx *fkit.FkitContext[config.Config], m *ReactorMgr) (fkit.CloseHook[config.Config], error) {
	conf := ctx.Conf().Alert
	if len(conf.Sources) == 0 {
		return nil, nil // no sources configured, skip
	}
	ar := NewAlertReactor(conf)

	// build routing patterns: cross-product of PathPrefix × Sources
	var patterns []ReactorPattern
	paths := conf.PathPrefix
	if len(paths) == 0 {
		paths = []string{"*"}
	}
	for _, p := range paths {
		for _, s := range conf.Sources {
			patterns = append(patterns, ReactorPattern{Path: p, Source: s})
		}
	}
	m.Register(ar, patterns)

	// store globally for API access
	globalAlertReactor = ar

	runCtx := ctx.Ctx()
	ctx.SafeGo(func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				ar.tick()
			case <-runCtx.Done():
				return
			}
		}
	}, "alert_reactor")

	ctx.Logger().Infof("[alert] reactor started, trigger=%dm recover=%dm paths=%v sources=%v",
		conf.TriggerMin, conf.RecoverMin, conf.PathPrefix, conf.Sources)
	return nil, nil
}

var globalAlertReactor *AlertReactor

// GetAlertReactor returns the global alert reactor instance (may be nil if not configured).
func GetAlertReactor() *AlertReactor {
	return globalAlertReactor
}
