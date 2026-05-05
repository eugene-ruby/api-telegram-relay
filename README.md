# alert-relay

`alert-relay` is a small self-hosted HTTP relay for forwarding infrastructure alerts to Telegram when source servers cannot access `api.telegram.org` directly.

The service is intentionally simple:

- single Go binary
- no Docker
- no database
- configuration only via environment variables
- HTTP API with token auth and optional IP allowlist

## Endpoints

- `GET /healthz`
- `POST /v1/alerts`

Example request body:

```json
{
  "source": "db1",
  "severity": "critical",
  "title": "PostgreSQL replication broken",
  "message": "Replica 127.122.240.120 is not streaming"
}
```

Supported `severity` values:

- `info`
- `warning`
- `critical`
- `recovered`

## Configuration

All configuration is read from environment variables:

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `ALERT_RELAY_ADDR` | no | `127.0.0.1:8099` | HTTP listen address |
| `ALERT_RELAY_TOKEN` | yes | none | Expected value for `X-Alert-Token` |
| `ALERT_RELAY_ALLOWED_IPS` | no | empty | Comma-separated allowlist, for example `127.127.240.44,127.127.240.120` |
| `ALERT_RELAY_MAX_BODY_BYTES` | no | `8192` | Max request body size in bytes |
| `ALERT_RELAY_TELEGRAM_TIMEOUT` | no | `10s` | Timeout for Telegram API requests |
| `TELEGRAM_BOT_TOKEN` | yes | none | Telegram bot token |
| `TELEGRAM_CHAT_ID` | yes | none | Telegram chat ID |

If `ALERT_RELAY_ALLOWED_IPS` is empty, IP filtering is disabled.

The service checks client IP in this order:

1. `X-Forwarded-For`
2. `X-Real-IP`
3. TCP peer address

If you run it behind nginx, ensure those headers are overwritten by the proxy and the relay is not exposed directly.

## Run

Build:

```bash
go build -o bin/alert-relay ./cmd/alert-relay
```

Start with env file:

```bash
set -a
. ./examples/alert-relay.env.example
set +a

TELEGRAM_BOT_TOKEN="123456:example" \
TELEGRAM_CHAT_ID="-1001234567890" \
ALERT_RELAY_TOKEN="change-me" \
./bin/alert-relay
```

## curl Example

```bash
curl -X POST "http://127.0.0.1:8099/v1/alerts" \
  -H "Content-Type: application/json" \
  -H "X-Alert-Token: change-me" \
  --data '{
    "source": "db1",
    "severity": "critical",
    "title": "PostgreSQL replication broken",
    "message": "Replica 127.127.240.120 is not streaming"
  }'
```

## Responses

- `200` if the message was delivered to Telegram
- `400` if JSON is invalid, unknown fields are present, or required fields are missing
- `401` if `X-Alert-Token` is invalid
- `403` if client IP is not allowed
- `413` if request body exceeds `ALERT_RELAY_MAX_BODY_BYTES`
- `502` if Telegram Bot API returns an error
- `500` for internal errors

## Telegram Message Format

For normal alerts:

```text
🚨 <b>DB ALERT</b>
source: <b>db1</b>
severity: <b>critical</b>
title: PostgreSQL replication broken

Replica 127.127.240.120 is not streaming
```

For recovered alerts:

```text
✅ <b>DB RECOVERED</b>
source: <b>db1</b>
severity: <b>recovered</b>
title: PostgreSQL replication restored

Replica 127.127.240.120 is streaming again
```

## License

This project is distributed under the MIT License. See [LICENSE](LICENSE).

## systemd Service Example

Example unit file: [examples/alert-relay.service](https://github.com/eugene-ruby/api-telegram-relay/examples/alert-relay.service)

```ini
[Unit]
Description=Alert Relay to Telegram
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=alert-relay
Group=alert-relay
WorkingDirectory=/opt/alert-relay
EnvironmentFile=/opt/alert-relay/alert-relay.env
ExecStart=/opt/alert-relay/alert-relay
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
```

## nginx Reverse Proxy Example

Example config: [examples/nginx.conf](https://github.com/eugene-ruby/api-telegram-relay/examples/nginx.conf)

```nginx
server {
    listen 80;
    server_name alerts.example.internal;

    location / {
        proxy_pass http://127.0.0.1:8099;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
}
```
