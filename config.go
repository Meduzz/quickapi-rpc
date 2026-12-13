package quickapirpc

import (
	"log/slog"
	"time"

	"github.com/Meduzz/rpc"
	"github.com/Meduzz/rpc/encoding"
	"github.com/nats-io/nats.go"
)

type (
	Configurer func(*Config)

	Config struct {
		Prefix string
		Codec  encoding.Codec
		Logger *slog.Logger
		Conn   *nats.Conn
	}
)

const (
	DefaultPrefix = "rpc"
)

func DefaultConfig() *Config {
	cfg := &Config{}

	WithPrefix(DefaultPrefix)(cfg)
	WithJsonCodec()(cfg)
	WithLogger(slog.Default())(cfg)

	return cfg
}

func WithPrefix(prefix string) Configurer {
	return func(c *Config) {
		if prefix == "" {
			prefix = DefaultPrefix
		}

		c.Prefix = prefix
	}
}

func WithCodec(codec encoding.Codec) Configurer {
	return func(c *Config) {
		if codec == nil {
			codec = encoding.Json()
		}

		c.Codec = codec
	}
}

func WithJsonCodec() Configurer {
	return func(c *Config) {
		c.Codec = encoding.Json()
	}
}

func WithConn(conn *nats.Conn) Configurer {
	return func(c *Config) {
		c.Conn = conn
	}
}

func WithLogger(logger *slog.Logger) Configurer {
	return func(c *Config) {
		if logger == nil {
			logger = slog.Default()
		}

		c.Logger = logger
	}
}

func (c *Config) RequestLogger(topic string, next rpc.RpcHandler) rpc.RpcHandler {
	return func(ctx *rpc.RpcContext) {
		start := time.Now()

		next(ctx)

		c.Logger.Info("request",
			"topic", topic,
			"subject", ctx.Msg().Subject,
			"reply", ctx.IsRPC(),
			"latency", time.Since(start),
		)
	}
}
