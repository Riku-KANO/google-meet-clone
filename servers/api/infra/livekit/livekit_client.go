package livekit

import (
	"context"
	"errors"
	"google-meeting-clone/servers/api/domain"
	"time"

	"github.com/livekit/protocol/auth"
)

type liveKitClient struct {
	apiKey    string
	apiSecret string
}

func NewLiveKitClient(apiKey, apiSecret string) domain.LiveKitClient {
	return &liveKitClient{
		apiKey:    apiKey,
		apiSecret: apiSecret,
	}
}

func (c *liveKitClient) GenerateToken(ctx context.Context, room string, identity string, name string, isHost bool) (string, error) {
	if c.apiKey == "" || c.apiSecret == "" {
		return "", errors.New("LiveKit API Key or Secret is not configured")
	}

	canPublish := true
	canSubscribe := true
	canPublishData := true

	videoGrant := &auth.VideoGrant{
		RoomJoin:       true,
		Room:           room,
		CanPublish:     &canPublish,
		CanSubscribe:   &canSubscribe,
		CanPublishData: &canPublishData,
	}

	if isHost {
		// MVP: Host can administrate the room if needed
		// For now, standard participant permissions + custom role string handled in our API
	}

	at := auth.NewAccessToken(c.apiKey, c.apiSecret).
		AddGrant(videoGrant).
		SetIdentity(identity).
		SetName(name).
		SetValidFor(time.Hour * 2) // Token valid for 2 hours

	return at.ToJWT()
}

// MuteParticipant, RemoveParticipant, DeleteRoom are omitted for Phase 3 MVP,
// normally we'd use livekit/server-sdk-go RoomServiceClient here.
func (c *liveKitClient) MuteParticipant(ctx context.Context, room string, identity string) error {
	return errors.New("not implemented")
}

func (c *liveKitClient) RemoveParticipant(ctx context.Context, room string, identity string) error {
	return errors.New("not implemented")
}

func (c *liveKitClient) DeleteRoom(ctx context.Context, room string) error {
	return errors.New("not implemented")
}
