package handlers

import (
	"github.com/Struck713/sinker/internal/notifier"
)

type DiscordHandler struct{}

func (*DiscordHandler) Send(notifier *notifier.Notifier, text string) {
	// webhook.Webhook{}
}
