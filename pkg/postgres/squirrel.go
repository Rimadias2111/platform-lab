package postgres

import sq "github.com/Masterminds/squirrel"

// QueryBuilder is a pre-configured squirrel builder with PostgreSQL $1, $2 placeholders.
var QueryBuilder = sq.StatementBuilder.PlaceholderFormat(sq.Dollar)