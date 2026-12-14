# VEXGRAM Telegram OTP bot bridge

This command is a separate Telegram long-polling bot plus the VEXGRAM OTP Webhook v1 receiver. It is not the obsolete BlackGram webhook bot.

## Environment

- `TELESRV_POSTGRES_DSN`: same PostgreSQL database used by telesrv.
- `VEXGRAM_OTP_BOT_TOKEN`: token from BotFather.
- `VEXGRAM_OTP_WEBHOOK_SECRET`: long random secret; must exactly match telesrv's `TELESRV_OTP_WEBHOOK_SECRET`.
- `VEXGRAM_OTP_BOT_ADDR`: optional HTTP listen address, default `127.0.0.1:2800`.

Run with:

```sh
go run ./cmd/vexgram-otp-bot
```

The bot creates two dedicated tables on startup. Users send `/number`; the bot allocates a private app-only number and binds it to their Telegram user/chat ID. The number uses the North American +1 format and reserved fictional 555-0100..0199 ranges; it is not a routable phone/SIM number. In the app, select US (+1) and enter the ten-digit national number. Login codes are sent to the Telegram chat bound to that number.

Configure telesrv:

```dotenv
TELESRV_PHONE_CODE_DELIVERY_PROVIDER=webhook
TELESRV_OTP_WEBHOOK_URL=http://127.0.0.1:2800/v1/otp/deliveries
TELESRV_OTP_WEBHOOK_SECRET=<same-long-random-secret>
```

Restart telesrv after changing its environment. The bot bridge must be reachable from telesrv at the configured URL. For separate hosts, use a private service URL rather than exposing the receiver publicly.

## Important limitations

- This bridge allocates numbers for new accounts; existing accounts with other phone numbers cannot receive codes through it.
- It does not patch the Android client or make a server reachable from the public internet.
- A deployment must keep both the bot process and PostgreSQL running.
- The receipt table prevents ordinary webhook replays. If the process crashes in the narrow window after Telegram accepts a message but before the receipt is marked sent, a retry can still produce a duplicate message; the code remains the same.
- Do not log or share bot tokens, webhook secrets, or OTP codes.
