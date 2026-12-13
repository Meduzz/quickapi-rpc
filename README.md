# quickapi-rpc
RPC take on the quickapi stuff.

As with quickapi, there's 2 ways to get the thing going.

1. `Run` which you feed your config and entities. It connects to NATS (via
    nuts, unless you provide your own connection) and subscribes all entities.
2. `For` which takes one of your entities and binds it to topics
    `<prefix>.<entity.Table()>.<create|read|update|delete|search|patch>`.

Both are driven by a `Config`, in the same spirit as quickapi's http config:

## Differences

Obviously there are differencenes. Quickapi-rpc have it's own sub-api. Ie `Create` expects a `api.Create`-struct and so on. How that struct is created and sent, is your problem 🙃.