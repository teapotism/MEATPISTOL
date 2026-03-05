GO=go
DEP=dep
DOCKER=docker
COMPOSE=docker-compose
TARGETS=$(shell $(GO) list ./... | grep -v /vendor/)
DEP_EXISTS := $(shell command -v dep 2> /dev/null)

.PHONY: all serve db attach install test get vet list gen update deps godep clean

all: clean deps install

serve:
	$(COMPOSE) up mpfd 

db:
	$(COMPOSE) up -d db

attach:
	$(DOCKER) exec -it meatpistol_mpfd_1 /bin/bash

mpfd: 
	$(GO) build ./cmd/mpfd

mpfconsole:
	$(GO) build ./cmd/mpfconsole

install:
	$(GO) install ./cmd/...

test:
	$(GO) test -v -p 1 $(TARGETS)

get:
	$(GO) get -v $(TARGETS)

vet:
	$(GO) vet -v $(TARGETS)

list:
	@echo $(TARGETS) | tr " " "\n"

gen:
	$(GO) generate -v $(TARGETS)

update: godep
	$(DEP) ensure --update

deps: godep
	$(DEP) ensure

godep:
ifndef DEP_EXISTS
	$(GO) get -u github.com/golang/dep/cmd/dep 
endif

clean:
	rm -f mpfd
	rm -f mpfconsole
	$(GO) clean -v $(TARGETS)
