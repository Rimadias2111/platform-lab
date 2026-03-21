package cqrs

import "context"

// CommandHandler для действий изменяющих состояние (все command будут имплементировать этот интерфейс)
type CommandHandler[TCommand, TResult any] interface {
	Handle(ctx context.Context, command TCommand) (TResult, error)
}

// QueryHandler для получения данных (все query будут имплементировать этот интерфейс)
type QueryHandler[TQuery, TResult any] interface {
	Handle(ctx context.Context, query TQuery) (TResult, error)
}

// CommandHandlerFunc для приведения анонимных функций к CommandHandler (понадобится при использовании декораторов)
type CommandHandlerFunc[TCommand, TResult any] func(context.Context, TCommand) (TResult, error)

func (f CommandHandlerFunc[TCommand, TResult]) Handle(ctx context.Context, cmd TCommand) (TResult, error) {
	return f(ctx, cmd)
}

// QueryHandlerFunc для приведения анонимных функций к QueryHandler (понадобится при использовании декораторов)
type QueryHandlerFunc[TQuery, TResult any] func(context.Context, TQuery) (TResult, error)

func (f QueryHandlerFunc[TQuery, TResult]) Handle(ctx context.Context, query TQuery) (TResult, error) {
	return f(ctx, query)
}
