package view

// Alertable is implemented by source data types that can produce structured alerts.
// When a source's data implements this interface, the alert reactor uses it to
// extract individual alert items instead of treating the whole data as one alert.
type Alertable interface {
	// Alerts returns a map of alert unique ID → human-readable description.
	Alerts() map[string]string
	// GetTargetData returns the raw observed data for a specific alert ID.
	GetTargetData(alertID string) any
}
