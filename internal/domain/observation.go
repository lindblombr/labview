package domain

import "time"

// PendingObservation is a discovery observation without a known MAC identity.
type PendingObservation struct {
	ID           int64
	IP           string
	Hostname     string
	DiscoveredAt time.Time
}
