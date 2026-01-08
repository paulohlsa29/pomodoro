package app

import (
	"pomodoro/adapters"
	"pomodoro/domain"
	"pomodoro/ports"

	"go.uber.org/fx"
)

func NewPomodoro(cfg *Config) *domain.Pomodoro {
	return domain.NewPomodoro(cfg.Duration, cfg.Tick)
}

func NewConsoleAdapter() ports.TimerOutputPort {
	return adapters.NewConsoleAdapter()
}

func NewAnimatedAdapter(p *domain.Pomodoro) ports.TimerOutputPort {
	return adapters.NewAnimatedAdapter(p.Duration)
}

var Module = fx.Options(
	fx.Provide(
		NewConfig,
		NewPomodoro,
		NewAnimatedAdapter,
	),
	fx.Invoke(StartTimer),
)

func StartTimer(p *domain.Pomodoro, out ports.TimerOutputPort) {
	go p.Start(out.OnTick, out.OnDone)
}
