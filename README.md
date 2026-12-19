# SmartSync Shared Files

SmartSync Shared Files stores open-appsec learning data on a private filesystem. Agents and [SmartSync](https://github.com/ZarinLab/smartsync) use its HTTP API to write, list and retrieve records.

Use this service for shared learning in a private hybrid deployment. [WAF Hop](https://github.com/ZarinLab/waf-hop) runs offline by default without either SmartSync service.

## Try the container

From a clean checkout, build the Linux amd64 image and test both HTTP listeners with no published ports. The smoke test removes the container on exit.

```sh
docker build --platform linux/amd64 -f build/package/Dockerfile -t smartsync-shared-files:check .
./scripts/smoke.sh smartsync-shared-files:check
```

[Latest release](https://github.com/ZarinLab/smartsync-shared-files/releases/latest) · [How it works](docs/README.md) · [Build](BUILDING.md) · [Operations](docs/operations.md) · [Contributing](CONTRIBUTING.md)

Maintained by ZarinLab as a fork of [openappsec/smartsync-shared-files](https://github.com/openappsec/smartsync-shared-files) under the [Apache License 2.0](LICENSE).
