package v1

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFSYXClientTransportCompletePreservesExplicitZeroPoolCount(t *testing.T) {
	var defaults ClientTransportConfig
	defaults.Complete()
	require.Equal(t, 1, defaults.PoolCount)

	var configured ClientTransportConfig
	configured.SetPoolCount(0)
	configured.Complete()
	configured.Complete()
	require.Zero(t, configured.PoolCount)
	configured.SetPoolCount(5)
	configured.Complete()
	require.Equal(t, 5, configured.PoolCount)
	require.Equal(t, "/~!frp", defaults.WebsocketPath)
}
