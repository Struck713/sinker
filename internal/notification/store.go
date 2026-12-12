package notification

import (
	"context"

	"github.com/Struck713/sinker/internal/db"
)

type Store interface {
	CreateNotification(context.Context, db.CreateNotificationParams) (db.Notification, error)
	GetNotifications(context.Context, int64) ([]db.Notification, error)
	GetNotifierIdBySlug(context.Context, string) (db.Notifier, error)
}
