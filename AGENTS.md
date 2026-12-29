# AGENTS.md (oauth2-proxy fork)

Fork mínimo de mantenimiento para el homelab (`dr-server`).

- **Upstream:** `upstream` → `https://github.com/oauth2-proxy/oauth2-proxy.git` (push **DISABLED**).
- **Nuestro remoto:** `origin` → `https://github.com/drzioner/oauth2-proxy.git`.
- **Rama propia:** `build/hardened-distroless` (partida desde el tag `v7.15.6`, commit `ea755ac`).

## Motivo del fork

La imagen oficial `quay.io/oauth2-proxy/oauth2-proxy:v7.15.6` presenta 4 CVEs `HIGH` corregibles
(Go `1.26.10` y `golang.org/x/net v0.62.0`), no incluye healthcheck (`RUN-09`) y no publica firma
ni attestation en Quay (`SUP-04`).

## Cambios mínimos (sin tocar lógica de auth)

1. Bump de Go a `1.27.5` y `golang.org/x/net` a `v0.65.0` en `go.mod` / `go.sum`.
2. Binario estático `cmd/healthcheck` (con test unitario) y `Dockerfile.homelab` sobre
   `gcr.io/distroless/static-debian13:nonroot` fijado por digest.
3. Workflow `.github/workflows/homelab-release.yml` (Actions por SHA, `permissions` mínimos,
   `trivy`, publicación en `ghcr.io/drzioner/oauth2-proxy` y attestation SLSA v1) + rebuild
   mensual automático y Dependabot.

4. `GOLANGCILINT_VERSION` a `v2.14.0` en el `Makefile`: con Go `1.27.5`, `golangci-lint` `v2.11.4`
   (y `v2.13.x`) fallan con `cannot decode export data ... greater than maximum supported version`.
   La `v2.14.0` es la primera que lo carga (probado; `v2.15.0` y `v2.16.0` igual). Sus `goconst` y
   `gosec` nuevos marcan 20 sitios heredados de upstream o del `healthcheck`, revisados uno a uno como
   falsos positivos: se excluyen en `.golangci.yml` por linter, regla y ruta, sin tocar código Go.

## Imagen y CI

- `Continuous Integration` (`ci.yml`, heredado de upstream) ejecuta `make verify-generate`, `lint`,
  `build` y `test`. Para reproducirlo en local, ejecuta esos mismos objetivos de `make`.
- `Homelab hardened image` (`homelab-release.yml`) publica en GHCR en cada push a esta rama. Una imagen
  nueva **no implica desplegar**: el homelab fija el digest en `~/homelab/identity/.env` y solo cambia
  cuando el propietario lo decide (ver `~/homelab/identity/README.md`).

## Retirada

Cuando el upstream publique una release sin CVEs `CRITICAL`/`HIGH` corregibles y con imagen
distroless conforme (`FORK-01`), se vuelve a la imagen oficial y se archiva este fork.
