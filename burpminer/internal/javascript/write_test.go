package javascript

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWrite(t *testing.T) {
	js := New(mockItems)
	err := js.Write("./testdata", false)
	require.NoError(t, err)
}
