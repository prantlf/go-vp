PCRE2_STATIC:=$(shell pkg-config --variable=libdir libpcre2-8)
BUILD_ENV:=CGO_ENABLED=1 CGO_LDFLAGS="-L$(PCRE2_STATIC)" CGO_CFLAGS="-DPCRE2_STATIC"
GOFLAGS=
ifeq (1,${RELEASE})
	GOFLAGS:=$(GOFLAGS) -buildvcs=false -trimpath
endif
OS_NAME:=$(shell uname -s)
LDFLAGS=
ifeq (Linux,$(OS_NAME))
	ifeq (1,${DYNAMIC})
	else
		LDFLAGS:=$(LDFLAGS) -extldflags=-static
	endif
endif
ifeq (1,${RELEASE})
	LDFLAGS:=$(LDFLAGS) -s -w
endif
EXE:=$(shell go env GOEXE)

all: check build test

check:
	gofmt -l -w .
	go vet ./...

build:
	$(BUILD_ENV) go build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o vp$(EXE) .

test-go:
	$(BUILD_ENV) go test ./...

test-vp:
	./test.sh

test: test-go test-vp

clean:
	go clean ./...
	rm -rf vp vp.exe

upgrade:
	go get -u
	go mod tidy

.PHONY: check build test-go test-vp test clean upgrade
