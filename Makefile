## SPDX-License-Identifier: GPL-3.0-only
## SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>

VERSION=$(shell git describe --long | sed 's/\([^-]*-g\)/r\1/;s/-/./g')

.PHONY: all
all: lint test

.PHONY: build
build: LD_FLAGS+=-X 'git.sr.ht/~shulhan/lilin.Version=$(VERSION)'
build:
	go build \
		-ldflags="$(LD_FLAGS)" \
		./cmd/lilin/

.PHONY: lint
lint:
	go vet ./...
	go run ./internal/cmd/gocheck ./...
	-reuse lint

.PHONY: test
test: CGO_ENABLED=1
test: COVER_OUT=cover.out
test: COVER_HTML=cover.html
test:
	go test -failfast -timeout=1m -race  -coverprofile=$(COVER_OUT) ./...
	go tool cover -html=$(COVER_OUT) -o $(COVER_HTML)

.PHONY: dev.test
dev.test:
	truncate --size=0 testdata/var/log/lilin/service.d/http.log
	truncate --size=0 testdata/var/log/lilin/service.d/tcp.log
	truncate --size=0 testdata/var/log/lilin/service.d/udp.log
	go run ./cmd/lilin -dev -basedir=testdata/

.PHONY: serve.docs
serve.docs:
	ciigo serve _www/doc

.PHONY: deploy.kilabit
deploy.kilabit: build
	rsync lilin lilin.kilabit.internal:~/bin/lilin
	ssh lilin.kilabit.internal "sudo systemctl restart lilin.service"
