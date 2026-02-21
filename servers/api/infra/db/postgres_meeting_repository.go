package db

import (
	"context"
	"database/sql"
	"errors"
	"google-meeting-clone/servers/api/domain"

	_ "github.com/lib/pq"
)

type postgresMeetingRepository struct {
	db *sql.DB
}

func NewPostgresMeetingRepository(db *sql.DB) domain.MeetingRepository {
	return &postgresMeetingRepository{
		db: db,
	}
}

func (r *postgresMeetingRepository) Create(ctx context.Context, meeting *domain.Meeting) error {
	query := `
		INSERT INTO meetings (id, title, starts_at, ends_at, created_at, host_token_hash, settings_json)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	settingsJSON := "{}"
	_, err := r.db.ExecContext(ctx, query,
		meeting.ID,
		meeting.Title,
		meeting.StartsAt,
		meeting.EndsAt,
		meeting.CreatedAt,
		meeting.HostTokenHash,
		settingsJSON,
	)
	if err != nil {
		return err
	}
	return nil
}

func (r *postgresMeetingRepository) GetByID(ctx context.Context, id string) (*domain.Meeting, error) {
	query := `
		SELECT id, title, starts_at, ends_at, created_at, host_token_hash, settings_json
		FROM meetings
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)

	var meeting domain.Meeting
	var settingsJSON []byte

	err := row.Scan(
		&meeting.ID,
		&meeting.Title,
		&meeting.StartsAt,
		&meeting.EndsAt,
		&meeting.CreatedAt,
		&meeting.HostTokenHash,
		&settingsJSON,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("meeting not found")
		}
		return nil, err
	}

	return &meeting, nil
}
