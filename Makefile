## SPDX-FileCopyrightText: 2025 M. Shulhan <ms@kilabit.info>
## SPDX-License-Identifier: GPL-3.0-only

.PHONY: all
all: lint test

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
	go run ./cmd/lilin -dev
