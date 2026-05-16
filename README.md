# MixPay Exchange — Kraken

Go connector for **Kraken REST API** private endpoints.

## Upstream

| MixPay | Kraken | Docs |
|--------|--------|------|
| Withdraw | `POST /0/private/Withdraw` | https://docs.kraken.com/rest/ |
| Status | `POST /0/private/WithdrawStatus` | same |
| Balances | `POST /0/private/Balance` | same |
| Swap | `POST /0/private/AddOrder` | same |

**Auth:** `API-Key` + `API-Sign` (HMAC-SHA512 of nonce + post data).

TDD: TDD-018 · Port **5310**
