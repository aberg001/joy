SHELL = /bin/sh
GOY   = bin/goy

.DEFAULT: help

build: $(GOY)

$(GOY):
	go build -o $@ ./src

help:
	@echo 'Targets:'
	@echo '  build          - build $(GOY)'
	@echo '  test           - run all tests (joy1 + primitive)'
	@echo '  test-joy1      - run only joy1 tests (test/*.joy)'
	@echo '  test-primitive - run only primitive tests (test/primitive/*.joy)'
	@echo '  clean          - remove binary'
	@echo ''
	@echo 'Flags:'
	@echo '  GOY=path       joy binary (default: $(GOY))'
	@echo '  VERBOSE=1      show test output on failure'

test: build
	./runtests.sh test test/primitive

test-joy1: build
	./runtests.sh test

test-primitive: build
	./runtests.sh test/primitive

clean:
	rm -f $(GOY)
