package events

import (
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

type Client interface {
	CreateEvent(*EventInput) (*Event, error)
	ListEvents() ([]*Event, error)
	FindEventByID(uuid.UUID) (*Event, error)
}

type client struct {
	db *sql.DB
}

func NewClient(db *sql.DB) Client {
	return &client{
		db: db,
	}
}

func (c *client) CreateEvent(input *EventInput) (*Event, error) {
	titleLen := len(input.Title)
	if titleLen == 0 {
		return nil, ErrNoTitle
	}

	if titleLen > 100 {
		return nil, ErrTitleTooLong
	}

	if !input.StartTime.Before(input.EndTime) {
		return nil, ErrEventTimesInconsistency
	}

	query := `
INSERT INTO "events" ("title", "description", "start_time", "end_time")
VALUES ($1, $2, $3, $4)
RETURNING "id", "created_at";`

	row := c.db.QueryRow(
		query,
		input.Title,
		input.Description,
		input.StartTime,
		input.EndTime,
	)

	var newEvent Event
	err := row.Scan(
		&newEvent.ID,
		&newEvent.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("error inserting new event: %w", err)
	}

	newEvent.EventInput = *input

	return &newEvent, nil
}

func (c *client) ListEvents() ([]*Event, error) {
	query := `
SELECT "id", "title", "description", "start_time", "end_time", "created_at"
FROM "events"
ORDER BY "start_time" ASC;`

	rows, err := c.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error querying events: %w", err)
	}

	result := make([]*Event, 0)
	for rows.Next() {
		var event Event
		rows.Scan(
			&event.ID,
			&event.EventInput.Title,
			&event.EventInput.Description,
			&event.EventInput.StartTime,
			&event.EventInput.EndTime,
			&event.CreatedAt,
		)
		result = append(result, &event)
	}

	return result, nil
}

func (c *client) FindEventByID(id uuid.UUID) (*Event, error) {
	query := `
SELECT "id", "title", "description", "start_time", "end_time", "created_at"
FROM "events"
WHERE "id" = $1;`

	row := c.db.QueryRow(query, id)

	var event Event
	err := row.Scan(
		&event.ID,
		&event.EventInput.Title,
		&event.EventInput.Description,
		&event.EventInput.StartTime,
		&event.EventInput.EndTime,
		&event.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("error querying for event: %w", err)
	}

	return &event, nil
}
