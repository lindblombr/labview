package domain

import "time"

// ServiceVerification is one recorded service verification attempt.
type ServiceVerification struct {
	EntityMAC       string
	Port            int
	Protocol        string
	PossibleService string
	Status          string
	Success         bool
	RetryCount      int
	VerifiedAt      time.Time
}

// Service is the current persisted state of a discovered service.
type Service struct {
	EntityMAC       string
	Port            int
	Protocol        string
	PossibleService string
	Status          string
	FirstSeenAt     time.Time
	LastSeenAt      time.Time
	// LastVerifiedAt is the time of the last successful verification.
	LastVerifiedAt *time.Time
	RetryCount     int
	StateSince     *time.Time
}
