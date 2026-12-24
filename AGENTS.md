# Agent Guidance

## go.mod: never commit the local `replace` directive

`go.mod` contains a local-only modification required to test the screen locally:

```
replace github.com/KyleMeasner/go-rpi-rgb-led-matrix => ../go-rpi-rgb-led-matrix
```

This line must **never** be included in a git commit.

When committing changes that touch `go.mod`:

1. Check `git diff go.mod` for the `replace` line above.
2. If it is present, exclude it from the commit. Options:
   - Stage selectively with `git add -p go.mod` and skip the `replace` hunk, or
   - Temporarily remove the line, commit, then restore it.
3. Never use `git add go.mod` / `git commit -a` while the `replace` line is present unless you have verified it is excluded from the staged diff.
4. After committing, verify with `git show --stat` / `git diff HEAD -- go.mod` that the `replace` line is not in the committed version.