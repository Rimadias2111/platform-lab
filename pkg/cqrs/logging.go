package cqrs

import (
	"context"
	"log"
	"time"
)

func LoggingCommand[TCommand, TResult any](log *log.Logger, label string) CommandMiddleware[TCommand, TResult] {
	return func(next CommandHandler[TCommand, TResult]) CommandHandler[TCommand, TResult] {
		return CommandHandlerFunc[TCommand, TResult](func(ctx context.Context, cmd TCommand) (TResult, error) {

			start := time.Now()

			log.Printf("logger started for %s", label)

			res, err := next.Handle(ctx, cmd)

			elapsed := time.Since(start)
			log.Printf("elapsed %s", elapsed)

			return res, err
		})
	}
}
