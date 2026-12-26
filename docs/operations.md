# Operate SmartSync Shared Files

[Service overview](README.md) · [Build and smoke test](../BUILDING.md) · [Security](../SECURITY.md)

## Configure a private instance

Review [bootstrapConfig.yaml](../configs/bootstrapConfig.yaml). Environment overrides use uppercase keys with underscores. Both HTTP ports serve the same routes. Restrict both to authorized workloads and protect traffic in transit. Limit request sizes and concurrency at the trusted boundary.

| Setting | Default | Guidance |
| --- | --- | --- |
| `SERVER_PORT` and `SERVER_ALTERNATIVE_PORT` | `8081`, `8080` | Choose distinct ports in the range 1–65535. Use two high ports when low ports are unavailable. |
| `SERVER_TIMEOUT` | `15s` | Positive duration for request handling and reading headers. |
| `LOG_LEVEL` | `info` | Reserve debug logging for isolated labs. Protect logs as learning data. |
| `FILESYSTEM_DB_ROOT` | `/db/` | Mount a dedicated, writable private volume for UID 10002. Keep other processes from editing it. |
| `FILESYSTEM_DB_TTL` | `2h` | Positive lifetime for [temporary records](README.md#retention). |

Use one writer per volume. Keep capacity for pending writes and monitor bytes, free inodes and storage errors. Confirm the filesystem supports atomic rename. A successful write alone gives no guarantee against loss of the underlying volume.

## Private Kubernetes deployment

Review the [manifest](../deploy/kubernetes.yaml) for a dedicated `inspection` namespace and Shieldwarden Helm release `edge` (chart `waf-hop`). Require an enforcing network plugin, restricted pod admission and trusted control of pod labels. Check for additive policies. Apply network restrictions before the workload. Only the ClusterIP Service exposes port 80, targeting 8081. The second listener on 8080 serves the same routes and stays outside the Service. Restrict configuration routes separately at the HTTP layer.

Use Linux amd64 nodes. A single replica uses Recreate to avoid competing writers. Allow downtime. Start with 100m CPU and 128 MiB requested, limited to one core and 512 MiB. Measure actual workload and adjust. The pod runs as UID/GID 10002 with no capabilities, a read-only root and runtime default seccomp.

Provision a dedicated, encrypted volume first. The [example claim](../deploy/storage.yaml) requests 10 GiB on the default StorageClass. Check its reclaim policy and backups. Keep the claim separate from the Deployment. The service needs no outbound connections. Only the merger and the selected WAF pods can reach its API.

Before upgrading from UID 1000, stop the old writer and test a restored copy. Give UID/GID 10002 access to existing directories and files. New directories use owner-only access and new files use mode 0600. Never recursively change a live volume.

For direct runs, update port mappings from container port 80 to 8081. Pre-create the configured writable directory with private permissions. Startup checks for a writable mount. Confirm allowed traffic and denied access from an unrelated pod before switching clients.

## Verify and monitor

1. From an authorized lab client, expect HTTP 200 on `/health/live` and `/health/ready` on each listener. A bind failure on either port stops startup.
2. Write a synthetic record to `/api/sample/demo/remote/state` with `X-Tenant-Id: sample`. Check the bytes and the XML prefix listing, restart with the same volume and check again.
3. Monitor failed requests, latency, available storage and the age of the latest merged output. Readiness alone cannot confirm a successful learning cycle. Keep raw records and logs private.

## Upgrade and rollback

Back up the volume and verify a restore on separate storage. Save the previous executable or image, configuration and permissions. Drain new work, wait for in-flight writes and stop the old process with SIGTERM. Never run competing versions against the same volume.

On SIGTERM, the primary and alternate HTTP listeners stop accepting new
connections concurrently. Both drain within the same 15-second service
shutdown deadline. Check the exit status and logs for failures on either
listener. Allow time for endpoint withdrawal before sending SIGTERM.

Test on a restored copy first. If probes fail or stored output differs unexpectedly, stop the new instance, preserve its state, restore the previous version and repeat verification. Restore data only from a verified backup after checking for newer writes.
