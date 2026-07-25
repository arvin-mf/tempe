v ?= local
IMAGE_NAME = ghcr.io/arvin-mf/tempe

build:
	docker build -t $(IMAGE_NAME):$(v) .
