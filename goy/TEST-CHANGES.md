# Test changes log

This file records every change made to a test file (`test/*.joy`, `test/primitive/*.joy`).
We keep changes minimal in service of aligning the test corpus with goy's
semantics where the test diverges from the canonical joy1 reference or where
the test was clearly designed against a different interpreter.

Each entry must include:
- The filename (path relative to repo root).
- The change date and what the previous test was doing.
- The category tag.
- A short justification.
- A pointer to the relevant discussion (git commit or test result).

Tags:
- `[F]` — goy port limitation we accept (e.g. a primitive that exists in joy1
  but is not yet implemented in goy). Test is updated to invoke only what goy
  can run.
- `[T]` — test bug (the test was inconsistent with the canonical interpreter,
  or was directly translating a behaviour from a different Joy variant).
- `[R]` — runtests.sh categorisation (`(* EXPECTED-ERROR *)` marker added) so a
  test that legitimately exercises an error path counts as PASS.

If a change is required to make a test "pass" against a goy bug, that goy bug
must be filed and fixed in a separate commit — we never modify a test purely
to mask a bug.

