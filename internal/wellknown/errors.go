package wellknown

import (
	"errors"
	"fmt"
)

// Box-drawing characters: ├ └ ┬ ─

// Error hierarchy

var (
	/* error */
	/* └── */ ErrInternal = errors.New("golang-showcase internal")
	/*        └── */ ErrConfig = fmt.Errorf("%w: configuration", ErrInternal)
	/*        └── */ ErrDatastore = fmt.Errorf("%w: datastore", ErrInternal)
	/*               └── */ ErrDatabase = fmt.Errorf("%w: db", ErrDatastore)
	/*                      ├── */ ErrBadDbConn = fmt.Errorf("%w: could not reach", ErrDatabase)
	/*                      ├── */ ErrBadDbUrl = fmt.Errorf("%w: malformed database URL", ErrDatabase)
	/*                      └── */ ErrNewDbPool = fmt.Errorf(`%w: could not create connection pool`, ErrDatabase)
)
