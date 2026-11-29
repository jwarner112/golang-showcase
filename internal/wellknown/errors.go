package wellknown

import (
	"errors"
)

// Box-drawing characters: ├ └ ┬ ─

// Error hierarchy

var (
	/* error */
	/* └── */ ErrInternal = errors.New("golang-showcase internal")
)
