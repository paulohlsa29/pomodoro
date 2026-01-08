package adapters

import (
	"fmt"
	"time"
)

type ConsoleAdapter struct{}

func NewConsoleAdapter() *ConsoleAdapter {
	return &ConsoleAdapter{}
}

func (c *ConsoleAdapter) OnTick(remaining time.Duration) {
	fmt.Printf("Time left: %v\n", remaining.Round(time.Second))
}

func (c *ConsoleAdapter) OnDone() {
	fmt.Println("Pomodoro finished!")
}
