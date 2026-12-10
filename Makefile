GO ?= go
BIN := port/bin/jsoup-go

.PHONY: all build test corpus bench clean

all: build test

build:
	cd port && $(GO) build -trimpath -o bin/jsoup-go ./cmd/jsoup
	cd port && $(GO) build -trimpath -o bin/select ./cmd/select
	cd port && $(GO) build -trimpath -o bin/xml ./cmd/xml
	cd port && $(GO) build -trimpath -o bin/safety ./cmd/safety

test:
	cd port && $(GO) test ./...

corpus:
	cd port && $(GO) test -run TestCorpusParity -v

bench: build
	./bench/run.sh

clean:
	rm -f port/bin/jsoup-go port/bin/select port/bin/xml port/bin/safety
	rm -rf bench/classes bench/results.json

PY ?= python3
.PHONY: charts charts-check verify

charts:
	$(PY) scripts/charts.py

charts-check:
	$(PY) scripts/charts.py --check

verify: charts-check
	./verify.sh
