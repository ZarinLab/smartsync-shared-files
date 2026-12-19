# How SmartSync Shared Files works

[Project](../README.md) · [Build](../BUILDING.md) · [Operations](operations.md)

SmartSync Shared Files stores open-appsec learning data on a private filesystem. Agents and [SmartSync](https://github.com/ZarinLab/smartsync) use its HTTP API to write, list and retrieve records.

## Storage model

`Agents and SmartSync → Shared Files HTTP API → dedicated volume`

The [HTTP handler](../internal/app/drivers/http/rest/sharedFilesHandler.go) passes relative keys to the [storage adapter](../internal/pkg/filesdb/filesystem/fileSystemDB.go). The adapter opens the configured directory once. Each write uses a temporary file and a same-directory rename. Readers see either the previous value or the complete replacement.

## HTTP interface

Send `X-Tenant-Id` on all API requests. Use synthetic data for testing. Keep the tenant segment in the key consistent with the caller.

| Request | Result |
| --- | --- |
| `PUT /api/{key}` | Replace the contents of one relative key. |
| `GET /api/{key}` | Read the original bytes. A missing key returns 404. |
| `GET /api/?prefix=sample/demo/` | List matching keys and modification times in XML. The prefix is literal. |

Keys use slash-separated relative paths. Empty segments, dot segments and filenames beginning with `.smartsync-write-` are reserved or invalid. Store only learning data in the volume.

## Retention

The [classification rule](../internal/models/files.go) keeps records whose paths contain `/remote/`, `/processed/`, `/tuning` or `attributes.data`. Other records are temporary. A replacement resets its expiry. Startup schedules a new full interval for existing temporary files, so the TTL is unsuitable as a guaranteed deletion deadline.
