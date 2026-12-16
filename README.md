# codeWalk-backend

The codeWalk server, written in Go. It also owns the **API contract** (`api/openapi.yaml`), which the extension and admin dashboard install from GitHub tags.

## Needs

- Go (the version in `go.mod`; Go downloads it for you if yours is older)
- Bun 1.4.2 (only to generate the TypeScript types)
- `golangci-lint` for linting: `brew install golangci-lint`

## Commands

| Command | What it does |
|---|---|
| `bun install` | Installs the TypeScript type generator (once) |
| `make run` | Starts the server on `localhost:8080` |
| `make test` | Runs the tests |
| `make lint` | Runs the linters and format checks |
| `make generate` | Regenerates Go server code and TypeScript types from `api/openapi.yaml` |
| `make check-contract` | Checks the contract version (see below) |

Try it:

```bash
make run
curl localhost:8080/health   # {"status":"ok"}
```

## How the code is organised (repository pattern)

Code is grouped by feature into **modules**. Each module has one file per layer:

```
modules/health/
├── health.controller.go   → HTTP only
├── health.service.go      → business rules
└── health.repository.go   → data access only
```

Each layer talks only to the one below it, through an interface (`Checker`, `Pinger`). All wiring happens in `cmd/server/main.go`. Tests swap in fakes, so they need no database.

Routes are not written by hand: they come from `api/openapi.yaml` and are generated into `api/api.gen.go` by `make generate`.

## Releasing a new contract version

1. Change `api/openapi.yaml`.
2. Raise the version in **both** `api/openapi.yaml` (`info.version`) and `package.json` (`version`):
   - **MAJOR** for a breaking change (a field removed or renamed)
   - **MINOR** for something new that breaks nothing
   - **PATCH** for descriptions and small fixes
3. Run `make generate` and commit the generated files.
4. Open a pull request. CI blocks it if the version is wrong (for example, a breaking change without a MAJOR bump).
5. Merge. CI creates the tag `api-v<version>`, and Renovate opens update pull requests in the extension and admin repos.

Frontends install the contract with:

```bash
bun add github:sudarshan233/codeWalk-backend#api-v1.0.0
```
