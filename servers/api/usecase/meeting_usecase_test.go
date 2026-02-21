package usecase

import (
	"context"
	"google-meeting-clone/servers/api/domain"
	"google-meeting-clone/servers/api/mock"
	"testing"
	"time"
)

func TestMeetingUsecase_CreateMeeting(t *testing.T) {
	repo := mock.NewMeetingRepositoryMock()
	livekit := &mock.LiveKitClientMock{}
	uc := NewMeetingUsecase(repo, livekit)

	ctx := context.Background()
	title := "Test Meeting"
	startsAt := time.Now().Add(1 * time.Hour)
	endsAt := startsAt.Add(2 * time.Hour)

	res, err := uc.CreateMeeting(ctx, title, startsAt, endsAt)
	if err != nil {
		t.Fatalf("CreateMeeting failed: %v", err)
	}

	if res.MeetingID == "" {
		t.Errorf("expected MeetingID to be generated")
	}
	if res.HostToken == "" {
		t.Errorf("expected HostToken to be generated")
	}

	meeting, err := repo.GetByID(ctx, res.MeetingID)
	if err != nil {
		t.Errorf("failed to get saved meeting: %v", err)
	}
	if meeting.Title != title {
		t.Errorf("expected title %v, got %v", title, meeting.Title)
	}
}

func TestMeetingUsecase_GetMeeting(t *testing.T) {
	repo := mock.NewMeetingRepositoryMock()
	livekit := &mock.LiveKitClientMock{}
	uc := NewMeetingUsecase(repo, livekit)

	ctx := context.Background()
	now := time.Now()

	meeting := &domain.Meeting{
		ID:            "joinable-id",
		Title:         "Joinable Meeting",
		StartsAt:      now.Add(-5 * time.Minute),
		EndsAt:        now.Add(55 * time.Minute),
		HostTokenHash: "hash",
		CreatedAt:     now,
	}
	_ = repo.Create(ctx, meeting)

	res, err := uc.GetMeeting(ctx, "joinable-id")
	if err != nil {
		t.Fatalf("GetMeeting failed: %v", err)
	}

	if res.Status != domain.MeetingStatusJoinable {
		t.Errorf("expected status joinable, got %v", res.Status)
	}
}

func TestMeetingUsecase_JoinMeeting(t *testing.T) {
	repo := mock.NewMeetingRepositoryMock()
	livekit := &mock.LiveKitClientMock{
		GenerateTokenFunc: func(ctx context.Context, room string, identity string, name string, isHost bool) (string, error) {
			return "fake-jwt", nil
		},
	}
	uc := NewMeetingUsecase(repo, livekit)

	ctx := context.Background()

	resCreate, _ := uc.CreateMeeting(ctx, "Test Join", time.Now().Add(-5*time.Minute), time.Now().Add(1*time.Hour))

	resJoin, err := uc.JoinMeeting(ctx, resCreate.MeetingID, "General User", "")
	if err != nil {
		t.Fatalf("JoinMeeting failed: %v", err)
	}
	if resJoin.Role != "participant" {
		t.Errorf("expected role participant, got %v", resJoin.Role)
	}
	if resJoin.LivekitToken != "fake-jwt" {
		t.Errorf("expected token fake-jwt, got %v", resJoin.LivekitToken)
	}

	resHost, err := uc.JoinMeeting(ctx, resCreate.MeetingID, "Host User", resCreate.HostToken)
	if err != nil {
		t.Fatalf("JoinMeeting as host failed: %v", err)
	}
	if resHost.Role != "host" {
		t.Errorf("expected role host, got %v", resHost.Role)
	}

	_, err = uc.JoinMeeting(ctx, resCreate.MeetingID, "Host Hack", "wrongToken")
	if err == nil {
		t.Errorf("expected error with wrong host token")
	}
}
