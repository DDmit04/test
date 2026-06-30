IMAGE_NAME = ddmit04/test
DOCKERFILE = ./Dockerfile

tag = $(shell cat ./version.txt)

IMAGE = $(IMAGE_NAME):$(tag)

all: build

build:
	@docker build -f $(DOCKERFILE) -t $(IMAGE) ..

pull:
	@docker pull $(IMAGE)

push:
	@docker push $(IMAGE)
