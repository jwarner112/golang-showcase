package devtools

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_SmokeTest(t *testing.T) {
	t.Run(`smoke test`, func(t *testing.T) {
		assert.True(t, true)
	})
}
