# [YOUR_APP_NAME_HERE]

[Describe in one sentence who uses the application and what they can do with it.]

<!-- Add links to the live app and its documentation when available. -->

## Getting started

<!-- Replace the prompts below with a short walkthrough. Use the language people see in the app. -->

1. [Where does a new user start?]
2. [What should they do first? Give one concrete example.]
3. [What result should they see?]

## Local development

<!-- The commands below work with the starter. Add any services, seed data, or environment variables your project introduces. -->

From the repository root, use mise to install the tools declared in `mise.toml`, then install the frontend dependencies.

```sh
mise trust
mise install
(cd front && mise exec -- bun install --frozen-lockfile)
```

### Configure email sign-in

<!-- Update this section if your project changes the sign-in method or limits who can register. -->

Create a Clerk application. Under **User & authentication**, require an email address and enable email verification codes for both sign-up and sign-in. Disable other sign-in methods for a code-only flow. Enable public sign-ups if users can register themselves.

Use keys from the same Clerk instance on both sides.

| Variable | Where to set it | Purpose |
| --- | --- | --- |
| `CLERK_SECRET_KEY` | API process environment | Secret key used by the Go API to authenticate requests with Clerk. |
| `PUBLIC_CLERK_PUBLISHABLE_KEY` | `front/.env.local` for development, frontend build environment for deployment | Public key used by the browser to initialize Clerk. |

### Run the application

Start the API in a shell with `CLERK_SECRET_KEY` exported.

```sh
cd back
mise exec -- go run ./cmd/api
```

In a second terminal, start the frontend from the repository root.

```sh
cd front
mise exec -- bun run dev
```

Open `http://localhost:4321`, enter your email, and submit the code Clerk sends you. After sign-in, the starter opens the back office at `/dashboard/`. The Profile page displays the primary email returned by `GET /v1/auth/me`. Open the account menu to sign out. The API listens on port 8080 by default.

### Customize the back office

The dashboard uses the shadcn/ui `sidebar-07` layout. Replace the overview placeholders in `front/src/components/Dashboard.tsx` with project widgets. To add a section, register its navigation entry in `nav-main.tsx`, add its path in `front/src/pages/dashboard/[...section].astro`, and render its content in the dashboard.

### Run checks

```sh
mise run format-check
mise run lint
mise run test
mise run build
```

Run `mise run hooks` once per clone to enable the pre-commit hook. It runs
`mise run format`, `mise run lint`, and `mise run test` in order. If formatting
changes tracked files, review and stage the changes before retrying the commit.

## Deployment

<!-- Fill in the hosting service, production URL, and release command or workflow. Link to a deployment runbook if you have one. -->

Set `FRONTEND_ORIGIN` on the API to the exact public frontend origin with no trailing slash. It controls both the allowed browser origin and the authorized party in Clerk session tokens. The local default is `http://localhost:4321`.

For a separately hosted API, set `PUBLIC_API_ORIGIN` when building the frontend. For a shared origin, route `/v1/auth/*` to the Go API. Keep `CLERK_SECRET_KEY` in the backend environment only.
