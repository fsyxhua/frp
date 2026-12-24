package server

import (
	"github.com/fatedier/frp/pkg/proto/wire"
)

// OnlineWireProtocolCounts 返回当前在线客户端按 Wire Protocol 版本的连接数。
func (svr *Service) OnlineWireProtocolCounts() (v1, v2 int) {
	for _, client := range svr.clientRegistry.List() {
		if !client.Online {
			continue
		}
		switch client.WireProtocol {
		case wire.ProtocolV1:
			v1++
		case wire.ProtocolV2:
			v2++
		}
	}
	return v1, v2
}
