# VEYRA Telegram virtual-number bridge

Status: integration contract for the first VEYRA account-issuance implementation.

## Existing server behavior verified in this repository

- Phone login codes are generated, stored, expired, attempt-limited, verified and consumed by the server. A delivery adapter must deliver the already-issued code; it must never generate a replacement or decide authentication success.
- The existing OTP webhook v1 sends a signed JSON payload containing `delivery_id`, `purpose`, `channel`, `recipient`, `code` and expiry information.
- The webhook's current channel/recipient model is email or SMS. It does not include a Telegram user ID and therefore is not, by itself, a Telegram-bot account allocator.
- The checked-in OTP example is intentionally a no-op delivery adapter. Its in-memory idempotency registry is not production storage.
- `TELESRV_PHONE_CODE_DELIVERY_PROVIDER=development` accepts the fixed development code (default example: `12345`). This must never be enabled on a public production server.

## Required VEYRA flow

1. A person starts the official VEYRA Telegram bot and explicitly requests an account number.
2. The bot identifies the requester by immutable Telegram numeric user ID, not by username or display name.
3. In a database transaction, the service checks whether that Telegram ID already owns a VEYRA allocation. If yes, it returns the existing allocation; it must not issue a second one.
4. Otherwise it allocates one unused VEYRA virtual identifier from a configured pool and inserts a unique mapping. Database unique constraints must enforce one allocation per Telegram ID and one owner per virtual identifier, including concurrent requests.
5. The bot displays the allocated identifier. It is an internal VEYRA login identifier, not a telephone line; it cannot receive ordinary SMS or voice calls and must not be advertised as a real phone number.
6. When the VEYRA app requests a login code for that identifier, the delivery bridge resolves the identifier to its Telegram user ID and sends the server-generated, expiring code to that user's bot chat.
7. The server remains the sole authority for OTP verification, attempt limits, expiry and one-time consumption. The bot only delivers the code.
8. Repeated webhook delivery IDs must not send duplicate bot messages. Persist delivery receipts and provider/message IDs in durable shared storage before acknowledging delivery.
9. If the Telegram user has not started the bot or has blocked it, return a clear delivery failure. Do not log the code or silently fall back to a public fixed code.
10. A recovery/replacement policy must be explicitly approved before allowing a Telegram ID to change its assigned VEYRA identifier.

## Data and integrity requirements

- `telegram_accounts`: immutable Telegram user ID, bot-chat availability/status, created/updated timestamps.
- `veyra_number_allocations`: normalized VEYRA identifier, Telegram user ID, allocation status and timestamps. Unique constraints on Telegram user ID and normalized identifier.
- `otp_delivery_receipts`: delivery ID primary key, payload fingerprint, outcome, Telegram message ID, expiry and timestamps. Reuse of an ID with a different payload is rejected.
- Allocation and delivery operations must be auditable without storing plaintext OTP values in logs.
- Bot token, webhook signing secret and database credentials belong only in the host's secret manager/environment; never commit them.

## Important boundary

Telegram is only the number-issuance and one-time-code delivery channel. VEYRA accounts, sessions, chats, messages, contacts and media remain in VEYRA's own server/database. Do not use Telegram Login/OIDC as a substitute for this allocation flow, and do not make VEYRA chats depend on Telegram accounts.

## Production gate

Production startup must reject the development fixed-code provider. Before public launch, test duplicate allocation races, duplicate webhook delivery, blocked-bot delivery, expired codes, wrong-code attempt limits, one-time consumption and recovery policy.