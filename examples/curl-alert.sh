#!/usr/bin/env sh
set -eu

curl -X POST "http://127.0.0.1:8099/v1/alerts" \
  -H "Content-Type: application/json" \
  -H "X-Alert-Token: change-me" \
  --data '{
    "source": "db1",
    "severity": "critical",
    "title": "PostgreSQL replication broken",
    "message": "Replica 127.127.240.120 is not streaming"
  }'
