package notifier

import (
	"context"

	"github.com/Struck713/webhook-relay/internal/db"
)

type Store struct {
	db *db.Db
}

func NewStore(db *db.Db) *Store {
	return &Store{db: db}
}

func (s *Store) CreateNotifier(ctx context.Context, slug string, name string, color int, url string) error {
	_, err := s.db.Connection.ExecContext(ctx, "INSERT INTO notifier (slug, name, color, url) VALUES (?, ?, ?, ?)", slug, name, color, url)
	return err
}

func (s *Store) DeleteNotifier(ctx context.Context, id int64) error {
	_, err := s.db.Connection.ExecContext(ctx, "DELETE FROM notifier WHERE id=?", id)
	return err
}

func (s *Store) UpdateNotifier(ctx context.Context, id int64, name string, color int, url string) error {
	_, err := s.db.Connection.ExecContext(ctx, "UPDATE notifier SET name=?, color=?, url=? WHERE id=?", name, color, url, id)
	return err
}

func (s *Store) GetNotifierIdBySlug(ctx context.Context, slug string) (*Notifier, error) {
	var id int64
	var name string

	row := s.db.Connection.QueryRowContext(ctx, "SELECT id, name FROM notifier WHERE slug=?", slug)
	if err := row.Scan(&id, &name); err != nil {
		return nil, err
	}

	return &Notifier{Id: id, Name: name, Slug: slug}, nil
}
