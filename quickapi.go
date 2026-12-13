package quickapirpc

import (
	"errors"
	"fmt"

	"github.com/Meduzz/helper/block"
	"github.com/Meduzz/helper/fp/slice"
	"github.com/Meduzz/helper/nuts"
	"github.com/Meduzz/quickapi"
	"github.com/Meduzz/quickapi-rpc/storage"
	"github.com/Meduzz/quickapi/model"
	"github.com/Meduzz/rpc"
	"gorm.io/gorm"
)

func Run(db *gorm.DB, config *Config, entities ...model.Entity) error {
	if db == nil {
		return fmt.Errorf("missing db")
	}

	if config == nil {
		config = DefaultConfig()
	}

	if config.Conn == nil {
		conn, err := nuts.Connect()

		if err != nil {
			return err
		}

		WithConn(conn)(config)
	}

	err := quickapi.Migrate(db, entities...)

	if err != nil {
		return err
	}

	listOfMaybeErrors := slice.Map(entities, func(e model.Entity) error {
		return For(db, config, e)
	})

	err = slice.Fold(listOfMaybeErrors, nil, func(in, agg error) error {
		if in != nil {
			if agg != nil {
				return errors.Join(in, agg)
			}

			return in
		}

		return agg
	})

	if err != nil {
		return err
	}

	return block.Block(func() error {
		return config.Conn.Drain()
	})
}

func For(db *gorm.DB, config *Config, entity model.Entity) error {
	if db == nil {
		return fmt.Errorf("missing db")
	}

	if config == nil {
		return fmt.Errorf("missing config")
	}

	if config.Conn == nil {
		return fmt.Errorf("missing nats connection")
	}

	topicer := topic(config.Prefix, entity.Table())
	store := storage.NewStorage(db, entity)

	handler := NewHandler(config, store)

	bindings := map[string]rpc.RpcHandler{
		"create": handler.Create,
		"read":   handler.Read,
		"update": handler.Update,
		"delete": handler.Delete,
		"search": handler.Search,
		"patch":  handler.Patch,
	}

	for method, h := range bindings {
		topics := topicer(method)

		_, err := rpc.HandleRPC(config.Conn, config.Codec, topics, entity.Table(), config.RequestLogger(topics, h))

		if err != nil {
			return err
		}
	}

	return nil
}

func topic(prefix, name string) func(string) string {
	return func(method string) string {
		return fmt.Sprintf("%s.%s.%s", prefix, name, method)
	}
}
