package main

import (
	"context"
	"log"
	"os"
	"os/exec"

	proto "pp/api/plugin/msg/v1"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/go-plugin"
	"google.golang.org/grpc"
)

var handshakeConfig = plugin.HandshakeConfig{
	ProtocolVersion:  1,
	MagicCookieKey:   "BASIC_PLUGIN",
	MagicCookieValue: "hello",
}

var pluginMap = map[string]plugin.Plugin{
	"greeter": &GreeterGRPCPlugin{},
}

type GreeterGRPCPlugin struct {
	plugin.Plugin
	impl proto.GreeterClient
}

func (p *GreeterGRPCPlugin) GRPCClient(ctx context.Context, broker *plugin.GRPCBroker, c *grpc.ClientConn) (interface{}, error) {
	return proto.NewGreeterClient(c), nil
}

func (p *GreeterGRPCPlugin) GRPCServer(broker *plugin.GRPCBroker, s *grpc.Server) error {
	// Host 不需要实现 server 端
	return nil
}

func main() {
	logger := hclog.New(&hclog.LoggerOptions{
		Level:  hclog.Warn, // 只显示警告及以上
		Output: os.Stderr,
	})
	// 启动插件进程（假设插件可执行文件为 ./plugin/greeter-plugin）
	client := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig: handshakeConfig,
		Plugins:         pluginMap,
		Cmd:             exec.Command("./pp-plugin"),
		AllowedProtocols: []plugin.Protocol{
			plugin.ProtocolGRPC,
		},
		Logger: logger,
	})
	defer client.Kill()

	rpcClient, err := client.Client()
	if err != nil {
		log.Fatal(err)
	}

	raw, err := rpcClient.Dispense("greeter")
	if err != nil {
		log.Fatal(err)
	}

	greeter := raw.(proto.GreeterClient)

	resp, err := greeter.Greet(context.Background(), &proto.GreetRequest{Name: "World"})
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Received:", resp.Greeting)
}
