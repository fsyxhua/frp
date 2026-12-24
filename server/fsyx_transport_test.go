package server

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/fatedier/frp/client"
	"github.com/fatedier/frp/pkg/config/source"
	v1 "github.com/fatedier/frp/pkg/config/v1"
)

// 用系统分配的端口启动独立实例，避免依赖外部服务。
func fsyxServer(t *testing.T, path string) (*Service, *net.TCPAddr) {
	t.Helper()
	cfg := &v1.ServerConfig{BindAddr: "127.0.0.1", WebsocketPath: path}
	require.NoError(t, cfg.Complete())
	cfg.BindPort = 0
	s, err := NewService(cfg)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.Run(ctx)
	}()
	t.Cleanup(func() { cancel(); <-done })
	return s, s.listener.Addr().(*net.TCPAddr)
}

func fsyxLogin(t *testing.T, port int, protocol, path, wire string) context.CancelFunc {
	t.Helper()
	cfg := &v1.ClientCommonConfig{ServerAddr: "127.0.0.1", ServerPort: port, User: wire}
	cfg.Transport.Protocol = protocol
	cfg.Transport.WireProtocol = wire
	cfg.Transport.WebsocketPath = path
	cfg.Transport.SetPoolCount(0)
	c, err := client.NewService(client.ServiceOptions{Common: cfg, ConfigSourceAggregator: source.NewAggregator(source.NewConfigSource())})
	require.NoError(t, err)
	require.Zero(t, cfg.Transport.PoolCount)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := c.Run(ctx); err != nil && ctx.Err() == nil {
			t.Errorf("客户端退出: %v", err)
		}
	}()
	t.Cleanup(func() { cancel(); <-done })
	return cancel
}

func TestFSYXWebsocketLogin(t *testing.T) {
	t.Setenv("http_proxy", "")
	a, addr := fsyxServer(t, "")
	b, other := fsyxServer(t, "/custom")
	check := func(s *Service, x, y int) {
		require.Eventually(t, func() bool {
			i, j := s.OnlineWireProtocolCounts()
			return i == x && j == y
		}, 8*time.Second, 25*time.Millisecond)
	}
	fsyxLogin(t, addr.Port, "websocket", "", "v1")
	fsyxLogin(t, other.Port, "websocket", "/custom", "v1")
	check(a, 1, 0)
	check(b, 1, 0)
	// 相同前缀的错误路径必须被拒绝。
	hc := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
	resp, err := hc.Get("http://" + other.String() + "/custom-other")
	require.NoError(t, err)
	resp.Body.Close()
	require.Equal(t, http.StatusNotFound, resp.StatusCode)
	// 使用本地反向代理终止 TLS，模拟实际 WSS 部署。
	proxy := httptest.NewTLSServer(httputil.NewSingleHostReverseProxy(&url.URL{Scheme: "http", Host: other.String()}))
	t.Cleanup(proxy.Close)
	port := proxy.Listener.Addr().(*net.TCPAddr).Port
	stop := fsyxLogin(t, port, "wss", "/custom", "v2")
	check(b, 1, 1)
	stop()
	check(b, 1, 0)
	fsyxLogin(t, port, "wss", "/custom", "v2")
	check(b, 1, 1)
}
