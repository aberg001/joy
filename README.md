# Joy

C and Go implementations of Manfred von Thun's Joy language.

- `joy1/` is the C reference. `cd joy1 && make` produces `joy1/bin/joy`.
- `goy/` is the Go port. `cd goy/src && go build -o ../bin/goy .` produces `goy/bin/goy`.

Both are linked from `bin/`. Libraries live in `lib/` and load through `include` or `libload`. `usrlib.joy` is included at startup when it is on the library path.

```bash
echo '1 2 + .' | ./bin/goy
./bin/run-canonical.sh
```

Documentation is in [docs/README.md](docs/README.md): how to build, what currently matches joy1, the goy architecture, the debugger, and the test layout.
