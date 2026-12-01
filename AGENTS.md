# Repository Guidelines

## Project structure

`main.go` starts the 3x-ui panel. In `internal/web/`, put HTTP handlers in `controller/` and business logic in `service/`. Database models and migrations live in `internal/database/`, and Xray integration lives in `internal/xray/`.

The React and TypeScript UI lives in `frontend/src/`. Put panel screens in `pages/`, reusable controls in `components/`, and static assets in `frontend/public/`. Vite builds the panel, login, and subscription pages into `internal/web/dist/` for Go to embed. Add new UI strings to every locale in `internal/web/translation/`.

## Build and run locally

Use the Go version in `go.mod`, Node.js from `.nvmrc`, npm 11+, and a C compiler for SQLite. From the repository root:

- Run `cp .env.example .env` on first setup. Create `x-ui/` and place the platform-specific Xray binary, `geoip.dat`, and `geosite.dat` there.
- Run `npm ci --prefix frontend` to install locked dependencies, then `make build` to build the UI and compile the Go packages.
- Run `go run .` to start the panel at `http://localhost:2053`. For UI hot reload, run `npm --prefix frontend run dev` in another terminal.
- Run `make verify` before submitting. It checks generated files, lint, formatting, types, tests, and builds.

## Coding style and naming

Format Go with `golangci-lint fmt` (gofumpt and goimports, tab indentation). Use strict TypeScript, PascalCase function components, and kebab-case page directories. In `frontend/`, run `npm run format` for oxfmt’s two-space indentation and single quotes, and `npm run lint` for oxlint.

## Testing

Place Go `TestXxx` functions in adjacent `*_test.go` files. Put Vitest cases in `frontend/src/test/` as `*.test.ts` or `*.test.tsx`. Install Chromium once from `frontend/` with `npx playwright install chromium` for Storybook tests. Run `make test-go` or `make test-fe` for the affected suite. Cover behavior changes and bug regressions. CI enforces no minimum coverage percentage.

## Commits and pull requests

Use short imperative subjects with a type and scope, such as `fix(clients): end a removed client's sessions`. Target `main` and follow the PR template. Explain the change and its purpose, link related issues, and give reproducible test steps. Include screenshots or recordings for UI changes and migration instructions for breaking changes.
