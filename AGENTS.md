# Agent instructions

Read [ADR 0001: How we write K6 tests](docs/adr/0001-how-we-write-k6-tests.md) before writing or changing a K6 test, and follow it. K6-specific rules are in [K6/AGENTS.md](K6/AGENTS.md).

Each JavaScript project has its own `package.json`. Before pushing, run its checks in the folder you changed:

- `K6/`: `npm run lint`, `npm run lint:k6-checks` and `npm run typecheck`.
- `helpers/testudo-web/`: `npm run lint`.
- `felles/`, `playwright/` and `cucumber/`: `npm run validate` in the root, which lints and typechecks all three. They are npm workspaces, so `npm install` also runs in the root.
