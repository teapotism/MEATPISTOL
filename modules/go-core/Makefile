# <meatpistol:cfg>
OS="darwin"
ARCH="amd64"
PACK="false"
DARKEN="false"
# </meatpistol:cfg>

GO=go
BIN=core.bin
LDFLAGS=-ldflags="-s -w"

.PHONY: all gen get vet test clean

all: build dark pack

build: 
	env GOOS=$(OS) GOARCH=$(ARCH) $(GO) build -v -o $(BIN) $(LDFLAGS)

dark:
ifeq ($(DARKEN),"true")
	godark -in $(BIN) -out $(BIN)
endif

pack:
ifeq ($(PACK),"true")
	upx $(BIN)
	godark -in $(BIN) -out $(BIN) -rules upx.drk
endif

gen:
	$(GO) generate ./...

get: 
	$(GO) get -v ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test -v ./...

clean:
	$(GO) clean
	rm -f $(BIN)
	rm -f $(DARKBIN)
	rm -f build.log
