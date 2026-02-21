package mock

import (
	"context"
	"errors"
	"google-meeting-clone/servers/api/domain"
	"sync"
)

type MeetingRepositoryMock struct {
	mu       sync.RWMutex
	meetings map[string]*domain.Meeting
}

func NewMeetingRepositoryMock() *MeetingRepositoryMock {
	return &MeetingRepositoryMock{
		meetings: make(map[string]*domain.Meeting),
	}
}

func (m *MeetingRepositoryMock) Create(ctx context.Context, meeting *domain.Meeting) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.meetings[meeting.ID] = meeting
	return nil
}

func (m *MeetingRepositoryMock) GetByID(ctx context.Context, id string) (*domain.Meeting, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	meeting, ok := m.meetings[id]
	if !ok {
		return nil, errors.New("meeting not found")
	}
	return meeting, nil
}
