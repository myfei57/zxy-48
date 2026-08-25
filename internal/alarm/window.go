package alarm

import "time"

type Window struct {
	Level    int
	Deadline time.Duration
}
