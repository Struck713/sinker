package notifier

import (
	"context"

	"github.com/Struck713/sinker/internal/db"
)

type Store interface {
	CreateNotifier(ctx context.Context, params db.CreateNotifierParams) (db.Notifier, error)
	DeleteNotifier(ctx context.Context, id int64) error
	UpdateNotifier(context.Context, db.UpdateNotifierParams) error
	GetNotifierIdBySlug(context.Context, string) (db.Notifier, error)
}
