package notification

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

func (s *Store) CreateNotification(ctx context.Context, notifierId int64, body string) error {
	_, err := s.db.Connection.ExecContext(ctx, "INSERT INTO notifications (notifier_id, body) VALUES (?, ?)", notifierId, body)
	return err
}

func (s *Store) GetNotifications(ctx context.Context, notifierId int64) ([]Notification, error) {
	rows, err := s.db.Connection.QueryContext(ctx, "SELECT message FROM notifications WHERE notifier_id=?", notifierId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []Notification
	for rows.Next() {
		var notification Notification
		if err := rows.Scan(&notification.Message); err != nil {
			return nil, err
		}
		notifications = append(notifications, notification)
	}

	return notifications, nil
}
