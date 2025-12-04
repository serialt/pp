package main

import (
	"context"
	"os"

	"google.golang.org/grpc"

	proto "pp/api/plugin/msg/v1"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/go-plugin"
)

// GreeterPlugin 是插件的具体实现
type GreeterPlugin struct{}

func (p *GreeterPlugin) Greet(ctx context.Context, req *proto.GreetRequest) (*proto.GreetResponse, error) {
	return &proto.GreetResponse{Greeting: "Hello, kkks, " + req.Name + "!"}, nil
}

// 这是 gRPC 服务端的实现
type greeterGRPCServer struct {
	proto.UnimplementedGreeterServer
	impl *GreeterPlugin
}

func (s *greeterGRPCServer) Greet(ctx context.Context, req *proto.GreetRequest) (*proto.GreetResponse, error) {
	return s.impl.Greet(ctx, req)
}

// Handshake 配置（必须与 host 一致）
var handshakeConfig = plugin.HandshakeConfig{
	ProtocolVersion:  1,
	MagicCookieKey:   "BASIC_PLUGIN",
	MagicCookieValue: "hello",
}

// PluginMap 是插件名称到实现的映射
var pluginMap = map[string]plugin.Plugin{
	"greeter": &GreeterGRPCPlugin{},
}

// GreeterGRPCPlugin 实现 plugin.GRPCPlugin 接口
type GreeterGRPCPlugin struct {
	*plugin.NetRPCUnsupportedPlugin
	Impl *GreeterPlugin
}

func (p *GreeterGRPCPlugin) GRPCServer(broker *plugin.GRPCBroker, s *grpc.Server) error {
	proto.RegisterGreeterServer(s, &greeterGRPCServer{impl: p.Impl})
	return nil
}

func (p *GreeterGRPCPlugin) GRPCClient(ctx context.Context, broker *plugin.GRPCBroker, c *grpc.ClientConn) (interface{}, error) {
	return proto.NewGreeterClient(c), nil
}

func main() {
	logger := hclog.New(&hclog.LoggerOptions{
		Level:  hclog.Warn, // 只显示警告及以上
		Output: os.Stderr,
	})
	plugin.Serve(&plugin.ServeConfig{
		HandshakeConfig: handshakeConfig,
		Plugins:         pluginMap,
		GRPCServer:      plugin.DefaultGRPCServer,
		Logger:          logger,
	})
}
