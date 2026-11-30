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
)
