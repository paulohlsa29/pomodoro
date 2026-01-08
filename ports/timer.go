package ports

import "time"

// TimerOutputPort defines how timer updates are sent to the outside world
type TimerOutputPort interface {
	OnTick(remaining time.Duration)
	OnDone()
}
