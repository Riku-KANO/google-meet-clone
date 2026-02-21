package domain

import (
	"testing"
	"time"
)

func TestMeeting_CheckStatus(t *testing.T) {
	now := time.Now()
	startsAt := now.Add(1 * time.Hour)    // Starts in 1 hour
	endsAt := startsAt.Add(1 * time.Hour) // Ends in 2 hours

	meeting := &Meeting{
		ID:            "test-id",
		Title:         "Test Meeting",
		StartsAt:      startsAt,
		EndsAt:        endsAt,
		HostTokenHash: "hash",
		CreatedAt:     now,
	}

	tests := []struct {
		name       string
		checkTime  time.Time
		wantStatus MeetingStatus
	}{
		{
			name:       "Before joinable time (> 10m before start)",
			checkTime:  startsAt.Add(-11 * time.Minute),
			wantStatus: MeetingStatusScheduled,
		},
		{
			name:       "Exactly 10m before start",
			checkTime:  startsAt.Add(-10 * time.Minute),
			wantStatus: MeetingStatusJoinable,
		},
		{
			name:       "During meeting",
			checkTime:  startsAt.Add(30 * time.Minute),
			wantStatus: MeetingStatusJoinable,
		},
		{
			name:       "Exactly at end time",
			checkTime:  endsAt,
			wantStatus: MeetingStatusJoinable,
		},
		{
			name:       "Within 30m after end time",
			checkTime:  endsAt.Add(29 * time.Minute),
			wantStatus: MeetingStatusJoinable,
		},
		{
			name:       "Exactly 30m after end time",
			checkTime:  endsAt.Add(30 * time.Minute),
			wantStatus: MeetingStatusJoinable,
		},
		{
			name:       "After joinable time (> 30m after end time)",
			checkTime:  endsAt.Add(31 * time.Minute),
			wantStatus: MeetingStatusEnded,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := meeting.CheckStatus(tt.checkTime); got != tt.wantStatus {
				t.Errorf("Meeting.CheckStatus() = %v, want %v", got, tt.wantStatus)
			}
		})
	}
}
