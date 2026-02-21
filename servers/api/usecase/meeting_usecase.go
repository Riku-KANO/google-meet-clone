package usecase

import (
	"context"
	"errors"
	"google-meeting-clone/servers/api/domain"
	"google-meeting-clone/servers/api/pkg/hash"
	"google-meeting-clone/servers/api/pkg/token"
	"time"

	"github.com/google/uuid"
)

type CreateMeetingResponse struct {
	MeetingID string `json:"meetingId"`
	JoinURL   string `json:"joinUrl"`
	HostToken string `json:"hostToken"`
}

type GetMeetingResponse struct {
	MeetingID string               `json:"meetingId"`
	Title     string               `json:"title"`
	StartsAt  time.Time            `json:"startsAt"`
	EndsAt    time.Time            `json:"endsAt"`
	Status    domain.MeetingStatus `json:"status"`
}

type JoinMeetingResponse struct {
	LivekitToken string `json:"livekitToken"`
	Role         string `json:"role"`
	Identity     string `json:"identity"`
}

type MeetingUsecase interface {
	CreateMeeting(ctx context.Context, title string, startsAt, endsAt time.Time) (*CreateMeetingResponse, error)
	GetMeeting(ctx context.Context, meetingID string) (*GetMeetingResponse, error)
	JoinMeeting(ctx context.Context, meetingID string, displayName string, hostToken string) (*JoinMeetingResponse, error)
}

type meetingUsecase struct {
	repo    domain.MeetingRepository
	livekit domain.LiveKitClient
}

func NewMeetingUsecase(repo domain.MeetingRepository, livekit domain.LiveKitClient) MeetingUsecase {
	return &meetingUsecase{
		repo:    repo,
		livekit: livekit,
	}
}

func (u *meetingUsecase) CreateMeeting(ctx context.Context, title string, startsAt, endsAt time.Time) (*CreateMeetingResponse, error) {
	if startsAt.After(endsAt) {
		return nil, errors.New("startsAt must be before endsAt")
	}

	meetingID := uuid.New().String()
	hostToken, err := token.GenerateHostToken()
	if err != nil {
		return nil, err
	}

	hostTokenHash, err := hash.HashPassword(hostToken)
	if err != nil {
		return nil, err
	}

	meeting := &domain.Meeting{
		ID:            meetingID,
		Title:         title,
		StartsAt:      startsAt,
		EndsAt:        endsAt,
		HostTokenHash: hostTokenHash,
		CreatedAt:     time.Now(),
	}

	if err := u.repo.Create(ctx, meeting); err != nil {
		return nil, err
	}

	return &CreateMeetingResponse{
		MeetingID: meetingID,
		JoinURL:   "/m/" + meetingID,
		HostToken: hostToken,
	}, nil
}

func (u *meetingUsecase) GetMeeting(ctx context.Context, meetingID string) (*GetMeetingResponse, error) {
	meeting, err := u.repo.GetByID(ctx, meetingID)
	if err != nil {
		return nil, err
	}

	return &GetMeetingResponse{
		MeetingID: meeting.ID,
		Title:     meeting.Title,
		StartsAt:  meeting.StartsAt,
		EndsAt:    meeting.EndsAt,
		Status:    meeting.CheckStatus(time.Now()),
	}, nil
}

func (u *meetingUsecase) JoinMeeting(ctx context.Context, meetingID string, displayName string, hostToken string) (*JoinMeetingResponse, error) {
	meeting, err := u.repo.GetByID(ctx, meetingID)
	if err != nil {
		return nil, err
	}

	if meeting.CheckStatus(time.Now()) != domain.MeetingStatusJoinable {
		return nil, errors.New("meeting is not joinable")
	}

	role := "participant"
	isHost := false

	if hostToken != "" {
		if !hash.CheckPasswordHash(hostToken, meeting.HostTokenHash) {
			return nil, errors.New("invalid host token")
		}
		role = "host"
		isHost = true
	}

	identity := uuid.New().String()
	if displayName == "" {
		displayName = "Guest-" + identity[:8]
	}

	livekitToken, err := u.livekit.GenerateToken(ctx, meetingID, identity, displayName, isHost)
	if err != nil {
		return nil, err
	}

	return &JoinMeetingResponse{
		LivekitToken: livekitToken,
		Role:         role,
		Identity:     identity,
	}, nil
}
