# Veyra server integration

This document records the safe integration boundary for the Veyra deployment.

## Server base

Veyra uses this repository's Go server as its messaging engine. The server already
contains the MTProto account, chat, group, channel, media, call, bot, Stars and
Star Gifts subsystems. Keep Veyra-specific work isolated on the
`veyra/bootstrap` branch until it has passed build and integration checks.

## Database separation — important

The server is not compatible with the small Veyra account-provisioning schema
as its only database. At startup it runs the repository's complete PostgreSQL
migration chain before opening its stores. The repository currently contains a
large migration history and a consolidated initial schema.

Therefore:

- Do not point `TELESRV_POSTGRES_DSN` at a database containing only the
  Veyra provisioning tables.
- Do not run the server's migrations against the existing `veyra` database
  until its current tables have been reviewed and a backup/isolated target is
  ready.
- Provision a dedicated PostgreSQL database/Neon project for the messaging
  server. Keep the Veyra provisioning tables separate until an explicit
  integration migration maps them to the server's native user/account model.
- Use PostgreSQL 17-compatible settings and the server's own migration runner;
  do not manually recreate the server schema.

## Initial server environment

Start from `.env.example` and configure secrets in the hosting provider,
never in Git:

```dotenv
TELESRV_POSTGRES_MODE=external
TELESRV_POSTGRES_DSN=<dedicated-postgres-connection-string>
TELESRV_LISTEN=0.0.0.0:2398
TELESRV_WEBSOCKET_ENABLE=true
TELESRV_WEB_CLIENT_ENABLE=true
TELESRV_DEFAULT_COUNTRY_CODE=AZ
TELESRV_PHONE_CODE_DELIVERY_PROVIDER=webhook
TELESRV_OTP_WEBHOOK_URL=<private-otp-webhook-url>
TELESRV_OTP_WEBHOOK_SECRET=<long-random-secret>
TELESRV_SMTP_FROM_NAME=VEYRA
```

The OTP webhook must be backed by a real SMS provider before phone-code
registration is enabled. The repository's example receiver intentionally does
not send SMS. Never enable the development fixed-code provider in production.

## Rollout order

1. Provision a dedicated PostgreSQL target and store its connection string as
   a secret in the runtime environment.
2. Build and run the server's migrations on that empty target.
3. Verify health, WebSocket transport, login-code delivery, and a test account.
4. Connect the Veyra Android client to the Veyra server identity and transport.
5. Add the provisioning bridge only after the server's native identity and
   authorization model has been mapped and tested.
6. Enable Stars, gifts, collectibles and marketplace UI only against the
   server's supported gift/Stars APIs; never fake balances or purchases.

## Deployment constraints

The server exposes both native MTProto TCP and MTProto-over-WebSocket. The
chosen host must explicitly support the transport the Android client will use.
An HTTP-only ingress can serve WebSocket clients but is not, by itself, a
replacement for a public native TCP listener.
