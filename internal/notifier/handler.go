package notifier

type NotifierHandler interface {
	Send(notifier *Notifier, text string)
}
