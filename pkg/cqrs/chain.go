package cqrs

// ApplyCommandMiddleware wraps a CommandHandler with a chain of middleware.
// First middleware in the list executes first (outermost).
func ApplyCommandMiddleware[TCommand, TResult any](
	handler CommandHandler[TCommand, TResult],
	middlewares ...CommandMiddleware[TCommand, TResult],
) CommandHandler[TCommand, TResult] {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

// ApplyQueryMiddleware wraps a QueryHandler with a chain of middleware.
func ApplyQueryMiddleware[TQuery, TResult any](
	handler QueryHandler[TQuery, TResult],
	middlewares ...QueryMiddleware[TQuery, TResult],
) QueryHandler[TQuery, TResult] {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}