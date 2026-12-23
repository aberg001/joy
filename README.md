# Joy

goy is the Go implementation of Manfred von Thun's Joy language. The repository root is the goy tree: `usrlib.joy`, `lib/`, `docs/`, and the test runners. The C reference lives in `joy1/`.

- Build goy: `cd goy/src && go build -o ../bin/goy .` produces `goy/bin/goy`, linked as `bin/goy`.
- Build joy1: `cd joy1 && make` produces `joy1/bin/joy`. Run it from `joy1/lib`.

Libraries live in `lib/` and load through `include` or `libload`. `usrlib.joy` is included at startup when it is on the library path.

```bash
echo '1 2 + .' | ./bin/goy
./bin/run-canonical.sh
```

Documentation is in [docs/README.md](docs/README.md): how to build, how to run, the libraries, what currently matches joy1, and the test layout.
