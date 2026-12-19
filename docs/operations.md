# Operate SmartSync Shared Files

[Service overview](README.md) · [Build and smoke test](../BUILDING.md) · [Security](../SECURITY.md)

## Configure a private instance

Review [bootstrapConfig.yaml](../configs/bootstrapConfig.yaml). Environment overrides use uppercase keys with underscores. Both HTTP ports serve the same routes. Restrict both to authorized workloads and protect traffic in transit. Limit request sizes and concurrency at the trusted boundary.

| Setting | Default | Guidance |
| --- | --- | --- |
| `SERVER_PORT` and `SERVER_ALTERNATIVE_PORT` | `80`, `8080` | Choose distinct ports in the range 1–65535. Use two high ports when low ports are unavailable. |
| `SERVER_TIMEOUT` | `15s` | Positive duration for request handling and reading headers. |
| `LOG_LEVEL` | `debug` | Use a lower verbosity outside a lab. Protect logs as learning data. |
| `FILESYSTEM_DB_ROOT` | `/db/` | Mount a dedicated, writable private volume for UID 1000. Keep other processes from editing it. |
| `FILESYSTEM_DB_TTL` | `2h` | Positive lifetime for [temporary records](README.md#retention). |

Use one writer per volume. Keep capacity for pending writes and monitor bytes, free inodes and storage errors. Confirm the filesystem supports atomic rename. A successful write alone gives no guarantee against loss of the underlying volume.

## Verify and monitor

1. From an authorized lab client, expect HTTP 200 on `/health/live` and `/health/ready` on each listener. A bind failure on either port stops startup.
2. Write a synthetic record to `/api/sample/demo/remote/state` with `X-Tenant-Id: sample`. Check the bytes and the XML prefix listing, restart with the same volume and check again.
3. Monitor failed requests, latency, available storage and the age of the latest merged output. Readiness alone cannot confirm a successful learning cycle. Keep raw records and logs private.

## Upgrade and rollback

Back up the volume and verify a restore on separate storage. Save the previous executable or image, configuration and permissions. Drain new work, wait for in-flight writes and stop the old process with SIGTERM. Never run competing versions against the same volume.

Test on a restored copy first. If probes fail or stored output differs unexpectedly, stop the new instance, preserve its state, restore the previous version and repeat verification. Restore data only from a verified backup after checking for newer writes.
