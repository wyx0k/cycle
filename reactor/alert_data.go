package reactor

import (
	"encoding/json"
	"sync"
	"time"
)

const alertSource = "alert"

// AlertDetail holds the details of a single alert item.
type AlertDetail struct {
	AlertID    string `json:"alert_id"`
	Path       string `json:"path"`
	Source     string `json:"source"`
	Message    string `json:"message"`
	TargetData any    `json:"target_data"`
	FirstSeen  time.Time `json:"first_seen"`  // when the anomaly first appeared
	AlertTime  time.Time `json:"alert_time"`  // when the threshold was crossed
}

// AlertData is stored in the view tree as the "alert" source.
// Key is alert unique ID → AlertDetail.
type AlertData struct {
	mu     sync.RWMutex
	alerts map[string]*AlertDetail
}

func NewAlertData() *AlertData {
	return &AlertData{alerts: make(map[string]*AlertDetail)}
}

func (d *AlertData) Set(id string, detail *AlertDetail) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.alerts[id] = detail
}

func (d *AlertData) Delete(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.alerts, id)
}

func (d *AlertData) Get(id string) (*AlertDetail, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	a, ok := d.alerts[id]
	return a, ok
}

func (d *AlertData) Len() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.alerts)
}

func (d *AlertData) All() map[string]*AlertDetail {
	d.mu.RLock()
	defer d.mu.RUnlock()
	cp := make(map[string]*AlertDetail, len(d.alerts))
	for k, v := range d.alerts {
		cp[k] = v
	}
	return cp
}

func (d *AlertData) MarshalJSON() ([]byte, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return json.Marshal(d.alerts)
}

func (d *AlertData) UnmarshalJSON(b []byte) error {
	var m map[string]*AlertDetail
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.alerts = m
	return nil
}
