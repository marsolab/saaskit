# saaskit
SaaS template to build ideas fast

## Development setup

Enable the git pre-commit hook once per clone (lints and formats staged files):

```bash
make hooks
```

## Email code sign-in

Create a Clerk application. Under **User & authentication**, enable email as the required identifier, email verification codes at sign-up, and email verification codes at sign-in. Turn off passwords, email links, and other sign-in methods for an email-code-only experience. Enable public sign-ups if new users should be able to register. Clerk sends and verifies the codes.

Use keys from that same Clerk instance for both processes. From the repository root, start the API in a shell with `CLERK_SECRET_KEY` exported:

```sh
cd back
go run ./cmd/api
```

Set `PUBLIC_CLERK_PUBLISHABLE_KEY` in `front/.env.local`, then run:

```sh
cd front
bun install --frozen-lockfile
bun run dev
```

Open `http://localhost:4321`. After verifying your email, the browser sends the Clerk session token as a bearer token to `GET /v1/auth/me` and displays the primary email returned by the API. Use **Sign out** to end the session.

For deployment, set `FRONTEND_ORIGIN` on the backend to the exact public frontend origin, with no trailing slash. It defaults to `http://localhost:4321` and controls both the allowed browser origin and the token's authorized party. The API listens on port 8080 by default. Set `PUBLIC_API_ORIGIN` at frontend build time for a separately hosted API. In production it defaults to the frontend origin, which requires routing `/v1/auth/*` to the Go API. Keep `CLERK_SECRET_KEY` in the backend environment only.
