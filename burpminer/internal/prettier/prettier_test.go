package prettier

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrettier(t *testing.T) {
	minified := "<html><head><title>test</title></head><body>This was ugly before</body></html>"
	data, err := prettify([]byte(minified), "html")
	require.NoError(t, err)
	t.Log(string(data))
}
