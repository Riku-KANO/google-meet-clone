package domain

import (
	"time"
)

type MeetingStatus string

const (
	MeetingStatusScheduled MeetingStatus = "scheduled"
	MeetingStatusJoinable  MeetingStatus = "joinable"
	MeetingStatusEnded     MeetingStatus = "ended"
)

type Meeting struct {
	ID            string    `json:"id"`
	Title         string    `json:"title,omitempty"`
	StartsAt      time.Time `json:"startsAt"`
	EndsAt        time.Time `json:"endsAt"`
	HostTokenHash string    `json:"-"`
	CreatedAt     time.Time `json:"createdAt"`
}

// CheckStatus returns the current status of the meeting based on the given time.
func (m *Meeting) CheckStatus(now time.Time) MeetingStatus {
	joinableStart := m.StartsAt.Add(-10 * time.Minute)
	joinableEnd := m.EndsAt.Add(30 * time.Minute)

	if now.Before(joinableStart) {
		return MeetingStatusScheduled
	}
	if now.After(joinableEnd) {
		return MeetingStatusEnded
	}
	return MeetingStatusJoinable
}
