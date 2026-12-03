# OpenCMMC release operations

Canonical repository: https://github.com/blocksifrdev/OpenCMMC

The canonical Go module is `github.com/blocksifrdev/OpenCMMC`, the executable source is `cmd/opencmmc`, and distributed binaries are named `opencmmc`. Previously published releases remain unchanged in GitHub history.

## Current status

[RC.13](https://github.com/blocksifrdev/OpenCMMC/releases/tag/v1.0.0-rc.13) is the published preview. RC.14 is the next candidate. Use the candidate build workflow with the exact version to run Chromium, native smoke checks on all four targets, and provenance generation. Review exact-source CI and CodeQL before any release publication. Release approval and independent methodology acceptance are separate gates.

## Validate fresh source

```bash
git clone https://github.com/blocksifrdev/OpenCMMC.git
cd OpenCMMC
go test ./...
go test -race ./internal/cmmc ./cmd/opencmmc
go vet ./...
python3 -m unittest discover -s scripts -p 'test_*.py' -v
go build -trimpath -o opencmmc ./cmd/opencmmc
./opencmmc version
python3 scripts/package_release.py --version v1.0.0-rc.14 --out dist
(cd dist && sha256sum -c SHA256SUMS)
```

Native Windows ARM64, Windows x64, Linux ARM64 and Linux x64 smoke tests must pass before the package can be described as verified on those architectures.

## Promotion

Never automatically promote to `v1.0.0`. Complete the independent CMMC, operational, security, upgrade, publishing and legal release gates documented in [the gate register](RELEASE_GATES_2026-11-11.md). Neither a readiness report nor a software release confers CMMC certification, official SPRS submission, C3PAO accreditation or government endorsement.
