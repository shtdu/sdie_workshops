# Gitea - Docker

Dockerfile is found in root of repository.

## Local Go 1.22.12 build

This repository pins the Docker build toolchain to Go 1.22.12.

The default compose build uses China-friendly mirrors:

- Alpine packages: `https://mirrors.aliyun.com/alpine`
- Go modules: `https://goproxy.cn,direct`
- npm packages: `https://registry.npmmirror.com`

Build the local image:

```sh
docker compose build --no-cache
```

To use another mirror, override the build args:

```sh
ALPINE_MIRROR=https://mirrors.ustc.edu.cn/alpine \
GOPROXY=https://goproxy.cn,direct \
NPM_CONFIG_REGISTRY=https://registry.npmmirror.com \
docker compose build --no-cache
```

Run the container:

```sh
docker compose up -d
```

Verify that the web service is responding:

```sh
curl -fsS http://localhost:3000/api/healthz
```

Inspect the running service:

```sh
docker compose ps
docker compose logs gitea
```

Development commands run in one-off `dev` containers. Compose keeps the Go
build cache, Go module cache, `node_modules`, and Python virtual environment in
named volumes, so repeated commands do not download or rebuild unchanged
dependencies:

```sh
docker compose run --rm dev make test-backend
```

Stop the container:

```sh
docker compose down
```

The compose setup uses named volumes for `/data` and development caches, so
they are kept after `docker compose down`. Running `docker compose down -v`
deletes these volumes and their cached data.

Docker image can be found on [docker hub](https://hub.docker.com/r/gitea/gitea)

Documentation on using docker image can be found on [Gitea Docs site](https://docs.gitea.com/installation/install-with-docker-rootless)
