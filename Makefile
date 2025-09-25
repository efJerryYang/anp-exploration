.PHONY: build-website build-api run-website run-api

PLAT ?= linux/arm64
TAG  ?= dev

build-website:
	docker buildx build --platform $(PLAT) -t anp-website:$(TAG) ./apps/website --load

build-api:
	docker buildx build --platform $(PLAT) \
	  --build-arg GIT_COMMIT=$$(git rev-parse --short HEAD || echo dev) \
	  --build-arg BUILD_TIME=$$(date -u +%Y-%m-%dT%H:%M:%SZ) \
	  --build-arg VERSION=$(TAG) \
	  -t anp-api:$(TAG) ./apps/api --load

run-website:
	docker run --rm -p 8080:8080 anp-website:$(TAG)

run-api:
	docker run --rm -p 8081:8081 anp-api:$(TAG)
