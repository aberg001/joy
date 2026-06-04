# Makefile for Go port of joy2
# run: make  or make run

GO=go
BINARY=../bin/goy
SRC=joy.go

build:
	mkdir -p ../bin
	$(GO) build -o $(BINARY) .

run: build
	$(BINARY)

clean:
	rm -f $(BINARY)

test: build
	@echo "To test: ../bin/goy < ../test/test.joy  or similar"
	../bin/goy -h 2>&1 | cat || true
