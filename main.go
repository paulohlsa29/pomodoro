package main

import (
	"pomodoro/app"

	"go.uber.org/fx"
)

func main() {
	fx.New(
		app.Module,
	).Run()
}
