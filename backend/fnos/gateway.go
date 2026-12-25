package fnos

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Config struct {
	Enabled bool
	Socket  string
	Prefix  string
	// Host 为空时直连端口只绑本机回环 + 局域网 IPv4（不监听 IPv6 全地址）；
	// 显式 0.0.0.0 才放开全部地址（含 IPv6，公网可达）。
	Host string
}

type Listener struct {
	net.Listener
	TrustedGateway bool
}

type gatewayContextKey struct{}

func IsGatewayRequest(ctx context.Context) bool {
	return ctx.Value(gatewayContextKey{}) == true
}

func Listen(port string, cfg Config) ([]Listener, error) {
	tcpListeners, err := listenDirectTCP(cfg.Host, port)
	if err != nil {
		return nil, err
	}
	closeTCP := func() {
		for _, l := range tcpListeners {
			_ = l.Close()
		}
	}
	listeners := make([]Listener, 0, len(tcpListeners)+1)
	for _, l := range tcpListeners {
		listeners = append(listeners, Listener{Listener: l})
	}
	if !cfg.Enabled {
		return listeners, nil
	}
	if cfg.Socket == "" {
		closeTCP()
		return nil, fmt.Errorf("-fnos-app requires -gateway-socket")
	}
	if !strings.HasPrefix(cfg.Prefix, "/app/") {
		closeTCP()
		return nil, fmt.Errorf("-gateway-prefix must begin with /app/")
	}
	if err := os.MkdirAll(filepath.Dir(cfg.Socket), 0755); err != nil {
		closeTCP()
		return nil, err
	}
	if err := os.Remove(cfg.Socket); err != nil && !os.IsNotExist(err) {
		closeTCP()
		return nil, err
	}
	socketListener, err := net.Listen("unix", cfg.Socket)
	if err != nil {
		closeTCP()
		return nil, err
	}
	return append(listeners, Listener{Listener: socketListener, TrustedGateway: true}), nil
}

func NewHTTPServer(handler http.Handler, trustedGateway bool) *http.Server {
	server := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	if trustedGateway {
		server.ConnContext = func(ctx context.Context, _ net.Conn) context.Context {
			return context.WithValue(ctx, gatewayContextKey{}, true)
		}
	}
	return server
}
