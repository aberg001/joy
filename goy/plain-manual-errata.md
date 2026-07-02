# plain-manual-errata

This file records places where the published Joy manual (under `../plain-manual.html`)
disagrees with the reference joy1 implementation (`../joy1/src/interp.c`).
We follow joy1 as the primary oracle for goy semantics; where it diverges from
the manual we note it here so the divergence is auditable.

Format per entry:
- Subject: the primitive or combinator
- Manual says: ...
- joy1 does:  ...
- goy does: ...
- Decision: ... (and a tag if we keep a manual-faithful or joy1-faithful choice)

(Empty initially; entries added as the work progresses.)
