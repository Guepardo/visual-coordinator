package sqlite

import (
	"fmt"
	"time"
)

type Repository struct{ store *Store }

func NewRepository(store *Store) *Repository { return &Repository{store: store} }

func parseStoredTime(value string) (time.Time, error) {
	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02 15:04:05.999999999 -0700 MST",
		"2006-01-02 15:04:05 -0700 MST",
	} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported timestamp format %q", value)
}
