package domain

import "context"

type LiveKitClient interface {
	GenerateToken(ctx context.Context, room string, identity string, name string, isHost bool) (string, error)
	MuteParticipant(ctx context.Context, room string, identity string) error
	RemoveParticipant(ctx context.Context, room string, identity string) error
	DeleteRoom(ctx context.Context, room string) error
}
