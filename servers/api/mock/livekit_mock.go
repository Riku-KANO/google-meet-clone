package mock

import (
	"context"
)

type LiveKitClientMock struct {
	GenerateTokenFunc     func(ctx context.Context, room string, identity string, name string, isHost bool) (string, error)
	MuteParticipantFunc   func(ctx context.Context, room string, identity string) error
	RemoveParticipantFunc func(ctx context.Context, room string, identity string) error
	DeleteRoomFunc        func(ctx context.Context, room string) error
}

func (m *LiveKitClientMock) GenerateToken(ctx context.Context, room string, identity string, name string, isHost bool) (string, error) {
	if m.GenerateTokenFunc != nil {
		return m.GenerateTokenFunc(ctx, room, identity, name, isHost)
	}
	return "mocked-jwt-token", nil
}

func (m *LiveKitClientMock) MuteParticipant(ctx context.Context, room string, identity string) error {
	if m.MuteParticipantFunc != nil {
		return m.MuteParticipantFunc(ctx, room, identity)
	}
	return nil
}

func (m *LiveKitClientMock) RemoveParticipant(ctx context.Context, room string, identity string) error {
	if m.RemoveParticipantFunc != nil {
		return m.RemoveParticipantFunc(ctx, room, identity)
	}
	return nil
}

func (m *LiveKitClientMock) DeleteRoom(ctx context.Context, room string) error {
	if m.DeleteRoomFunc != nil {
		return m.DeleteRoomFunc(ctx, room)
	}
	return nil
}
