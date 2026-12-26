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

## Retirada

Cuando el upstream publique una release sin CVEs `CRITICAL`/`HIGH` corregibles y con imagen
distroless conforme (`FORK-01`), se vuelve a la imagen oficial y se archiva este fork.
