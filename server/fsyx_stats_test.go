package server

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fatedier/frp/pkg/proto/wire"
	"github.com/fatedier/frp/server/registry"
)

func TestFSYXOnlineWireProtocolCounts(t *testing.T) {
	service := &Service{clientRegistry: registry.NewClientRegistry()}
	service.clientRegistry.Register("test", "first", "run1", "", "", "", wire.ProtocolV1)
	service.clientRegistry.Register("test", "second", "run2", "", "", "", wire.ProtocolV2)
	service.clientRegistry.Register("test", "third", "run3", "", "", "", wire.ProtocolV2)
	v1, v2 := service.OnlineWireProtocolCounts()
	require.Equal(t, 1, v1)
	require.Equal(t, 2, v2)
	service.clientRegistry.MarkOfflineByRunID("run2")
	v1, v2 = service.OnlineWireProtocolCounts()
	require.Equal(t, 1, v1)
	require.Equal(t, 1, v2)
}
