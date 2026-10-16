# Go Tyk Example

A Go service behind the [Tyk](https://tyk.io) API gateway. The gateway reads the service's OpenAPI spec and checks each request against it, so the service never sees a request that breaks the contract.

## What it shows

Request validation can move out of the service and into the gateway. The OpenAPI spec in [api/openapi.json](api/openapi.json) does two jobs:

- It is the contract of the service: `POST /echo` takes a `message` of 3 to 32 characters.
- Its `x-tyk-api-gateway` block is a Tyk OAS API definition. It tells the gateway to listen on `/api/`, to proxy to the service, and to validate the `echo` operation.

So a call through the gateway with a 2-character message gets a `400` from the gateway. The same call to the service directly gets a `200`, because the service has no check of its own.

The templates in [configs/tyk/templates](configs/tyk/templates) give the gateway's error responses a fixed JSON shape: a `code` and a `message`.

## Run it

1. Install [mise](https://mise.jdx.dev/getting-started.html) and [Docker](https://docs.docker.com/get-docker/).
2. Install the tools, then start Redis, the gateway, and the service, and load the API definition:

   ```bash
   git clone git@github.com:tabmadi/go-tyk-example.git
   cd go-tyk-example
   mise install
   mise run setup
   mise run up
   ```

3. Call the service through the gateway, then directly:

   ```bash
   # Through the gateway: a valid message passes
   curl -s localhost:8888/api/echo -H 'Content-Type: application/json' -d '{"message":"hello"}'

   # Through the gateway: a 2-character message fails validation
   curl -s localhost:8888/api/echo -H 'Content-Type: application/json' -d '{"message":"hi"}'

   # Directly: the service accepts the same message
   curl -s localhost:8080/echo -H 'Content-Type: application/json' -d '{"message":"hi"}'
   ```

4. Stop everything with `mise run down`.

| Port | Serves |
| --- | --- |
| `8888` | The Tyk gateway |
| `9696` | The Tyk control API, which `mise run api:load` calls |
| `8080` | The Go service |

## How it works

| File | Holds |
| --- | --- |
| [`api/openapi.json`](api/openapi.json) | The contract and the Tyk API definition |
| [`compose.yaml`](compose.yaml) | Redis, the gateway, and the service on one network |
| [`configs/tyk/templates/`](configs/tyk/templates) | The JSON shape of the gateway's error responses |
| [`internal/server/server.go`](internal/server/server.go) | The Fiber server with the `/echo` handler |
| [`internal/config/config.go`](internal/config/config.go) | The listen address and the read timeout |
| [`Dockerfile`](Dockerfile) | The service image, built from `bin/api` |

`mise run up` builds a Linux binary, builds the `go-webservice` image, and starts the stack. It then posts `api/openapi.json` to the control API and reloads the gateway.

## What is deliberately missing

- **Auth**: the API definition accepts every caller. Tyk adds keys, JWT, or OAuth in the same block.
- **A real secret**: the gateway secret is a fixed value for the local stack, in `.mise.toml` and `compose.yaml`.
- **Persistent API definitions**: the gateway keeps the loaded definition in memory. After a restart, run `mise run api:load` again.
- **Tests and configuration from the environment**: the service has neither.

## Tasks

| Task | Does |
| --- | --- |
| `mise run setup` | Downloads the modules and installs the git hooks |
| `mise run up` | Builds the image, starts the stack, and loads the API definition |
| `mise run api:load` | Loads `api/openapi.json` into the gateway |
| `mise run down` | Stops every container |
| `mise run run` | Runs the service from source, without the gateway |
| `mise run build` | Builds a static Linux binary at `bin/api` |
| `mise run lint` | Runs `lint:go`, `lint:md`, and `lint:secrets` |
| `mise run format` | Applies every formatter |
| `mise run check` | Runs `lint` and `test`. Run it before you finish a change |
| `mise run ci` | Runs exactly what CI runs. The `pre-push` hook runs it too |

## License

Apache License 2.0. See [LICENSE](LICENSE).
