package alarm

type Notifier struct {
	OnAlarm func(item *Alarm)
}

func NewNotifier() *Notifier {
	return &Notifier{}
}

func (n *Notifier) SetHandler(handler func(item *Alarm)) {
	n.OnAlarm = handler
}
