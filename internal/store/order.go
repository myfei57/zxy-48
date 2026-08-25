package store

type OrderLog struct {
	Ops []string
}

func NewOrderLog() *OrderLog {
	return &OrderLog{
		Ops: []string{},
	}
}

func (o *OrderLog) Add(op string) {
	o.Ops = append(o.Ops, op)
}
