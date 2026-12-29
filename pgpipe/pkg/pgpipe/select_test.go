package pgpipe

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSelectAll(t *testing.T) {
	res, err := mockSchema.SelectAll(testDBConn)
	require.NoError(t, err)
	t.Log(res)
}
