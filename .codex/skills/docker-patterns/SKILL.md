---
name: docker-patterns
description: Use or review this workshop repository's existing Docker Compose development workflow, dev builder service, and gitea runtime service. Use when container setup blocks a Gitea task or when authorized changes specifically target existing Docker development files; do not use to redesign deployment architecture.
---

# Gitea Container Workflow

## Read First

- Read the root `AGENTS.md`, current `compose.yaml`, Dockerfiles, and
  `docker/README.md`.
- Inspect `docker compose config` before assuming service names, ports, volumes,
  build targets, or environment values.

## Constraints

- Use the existing `dev` service for build, test, lint, format, and generation.
- Use the existing `gitea` service to run the application.
- Preserve source mounts, cache volumes, working directory, build arguments,
  ports, and version pinning unless the task explicitly changes them.
- Do not add databases, queues, reverse proxies, or production orchestration as
  a generic improvement.
- Do not silently use host Go, Node, npm, or verification-oriented Make when a
  container command fails.
- Treat volume deletion, image pruning, and destructive cleanup as explicit
  approval boundaries.

## Verification

Use read-only Compose configuration inspection first. For authorized container
changes, use the smallest build or service check that exercises the changed
surface and then use `verification-loop` for product checks.

## Completion Output

Report services and targets inspected, commands and results, environment
blockers, and any destructive operation deliberately not performed.
