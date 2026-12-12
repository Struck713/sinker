package dashboard

import (
	"context"

	"github.com/Struck713/sinker/internal/db"
)

type Store interface {
	GetNotifiers(ctx context.Context) ([]string, error)
	GetNotifierIdBySlug(context.Context, string) (db.Notifier, error)
	GetNotifications(context.Context, int64) ([]db.Notification, error)
	CreateNotifier(ctx context.Context, params db.CreateNotifierParams) (db.Notifier, error)
}
