# Veyra server integration

This document records the verified integration boundary for the Veyra deployment.

## Server base

Veyra uses this repository's Go server as its messaging engine. The codebase
contains MTProto account/authentication, chats, groups, channels, media, calls,
bots, Stars, Star Gifts and related application modules. Keep Veyra-specific
work isolated on the `veyra/bootstrap` branch until it has passed build and
integration checks.

## Database separation — important

The server runs its own PostgreSQL migration chain at startup. The repository
contains a large migration history and a consolidated initial schema. The
small Veyra account-provisioning schema is not a substitute for the server
schema.

- Do not point `TELESRV_POSTGRES_DSN` at a database containing only the
  Veyra provisioning tables.
- Do not run the server migrations against the existing `veyra` database.
- Provision a dedicated, empty PostgreSQL 17 database for the messaging server.
  Keep the existing Veyra provisioning tables separate until a reviewed
  integration migration maps them to the server's native identity model.
- Let the server's migration runner create and evolve its own schema.

The repository's `deploy/docker-compose.yml` documents PostgreSQL 17 and
optional S3-compatible MinIO for self-hosted deployments. For a managed
deployment, use a dedicated managed PostgreSQL database and managed S3
compatible object storage if media must survive service restarts.

## Verified initial environment

The following variable names are present in `.env.example` and
`internal/config/config.go`. Store secrets in the hosting provider, never Git:

```dotenv
TELESRV_LISTEN=0.0.0.0:2398
TELESRV_WEBSOCKET_ENABLE=true
TELESRV_WEB_CLIENT_ENABLE=true
TELESRV_DEFAULT_COUNTRY_CODE=AZ
TELESRV_POSTGRES_MODE=external
TELESRV_POSTGRES_DSN=<dedicated-postgres-connection-string>
TELESRV_PHONE_CODE_DELIVERY_PROVIDER=webhook
TELESRV_OTP_WEBHOOK_URL=<private-otp-webhook-url>
TELESRV_OTP_WEBHOOK_SECRET=<long-random-secret>
TELESRV_OTP_WEBHOOK_TIMEOUT=5s
TELESRV_PUBLIC_APP_NAME=VEYRA
TELESRV_PUBLIC_APP_SCHEME=veyra
TELESRV_SMTP_FROM_NAME=VEYRA
```

The example configuration defaults phone-code delivery to `development`.
Production registration must explicitly use `webhook` and a real SMS delivery
provider. The repository's example webhook receiver is not itself an SMS
provider. Never enable fixed/development verification codes in production.

## Deployment constraints

The server listens on a native MTProto TCP port and can also expose
MTProto-over-WebSocket. An HTTP-only host ingress is not a replacement for
native TCP. The server's default MTProto listener is `0.0.0.0:2398`; the
WebSocket transport is multiplexed on that same listener when enabled. A
generic Render Web Service exposes HTTP ingress and must not be treated as
support for arbitrary inbound MTProto TCP on port 2398. Therefore do not deploy
the full Android-facing server there unless the chosen public transport and
proxy path have been proven end-to-end. Use a host/platform that supports the
required TCP ingress, or explicitly validate a WebSocket-only client path
through an HTTP reverse proxy before rollout. WebSocket support does not by
itself prove that every Android client build is configured to use it.

Public link, media, TURN and SFU addresses also need externally reachable
origins/ports if those features are enabled.

Do not publish a service until its secrets, database, public origins and
transport are configured. Do not reuse the existing BlackGram Render services
or database for Veyra.

## Rollout order

1. Provision a dedicated PostgreSQL target and store its connection string as
   a secret in the Veyra runtime environment.
2. Build the server from this repository's Go module and run its migrations
   only on that empty target.
3. Configure persistent media storage and public WebSocket/link origins.
4. Configure a real OTP webhook and test registration end-to-end.
5. Verify a test account, chat send/receive, media upload and reconnect.
6. Connect the Veyra Android client to the Veyra server identity and transport.
7. Integrate the existing provisioning tables only after the server's native
   identity and authorization model has been mapped and tested.
8. Enable Stars, gifts, collectibles and marketplace flows against supported
   server APIs; never fake balances or purchases.
