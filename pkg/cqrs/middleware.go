package cqrs

// CommandMiddleware тип для декораторов команд
// принимает команду и возвращает обернутую команду
type CommandMiddleware[TCommand, TResult any] func(handler CommandHandler[TCommand, TResult]) CommandHandler[TCommand, TResult]

// QueryMiddleware тип для декораторов запросов
type QueryMiddleware[TQuery, TResult any] func(handler QueryHandler[TQuery, TResult]) QueryHandler[TQuery, TResult]
