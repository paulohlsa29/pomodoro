package domain

import (
	"time"
)

type Pomodoro struct {
	Duration time.Duration
	Tick     time.Duration
}

func NewPomodoro(duration, tick time.Duration) *Pomodoro {
	return &Pomodoro{
		Duration: duration,
		Tick:     tick,
	}
}

// Start runs the timer and calls the callback on each tick
func (p *Pomodoro) Start(onTick func(remaining time.Duration), onDone func()) {
	remaining := p.Duration
	ticker := time.NewTicker(p.Tick)
	defer ticker.Stop()
	for remaining > 0 {
		<-ticker.C
		remaining -= p.Tick
		if remaining < 0 {
			remaining = 0
		}
		onTick(remaining)
	}
	onDone()
}
