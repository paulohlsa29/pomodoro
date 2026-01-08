package adapters

import (
	"fmt"
	"time"
)

const (
	FilledBlock = "█"
	EmptyBlock  = "░"
	TomatoEmoji = "🍅"
)

type AnimatedAdapter struct {
	totalDuration time.Duration
}

func NewAnimatedAdapter(totalDuration time.Duration) *AnimatedAdapter {
	return &AnimatedAdapter{
		totalDuration: totalDuration,
	}
}

func (a *AnimatedAdapter) OnTick(remaining time.Duration) {
	// Clear the line and move cursor to beginning
	fmt.Print("\r\033[K")

	// Calculate progress
	elapsed := a.totalDuration - remaining
	progress := float64(elapsed) / float64(a.totalDuration)
	barWidth := 50
	filled := int(progress * float64(barWidth))

	// Build progress bar
	bar := "["
	for i := 0; i < barWidth; i++ {
		if i < filled {
			bar += FilledBlock
		} else {
			bar += EmptyBlock
		}
	}
	bar += "]"

	// Format time
	minutes := int(remaining.Minutes())
	seconds := int(remaining.Seconds()) % 60

	// Print animated line
	fmt.Printf("%s %d:%02d remaining (%.0f%%)", bar, minutes, seconds, progress*100)
}

func (a *AnimatedAdapter) OnDone() {
	fmt.Print("\r\033[K")
	fmt.Printf("%s Pomodoro finished! Great work!\n", TomatoEmoji)
}
