# What went wrong in this Codex run?

I replayed synthetic Codex 0.177.3 events through Atel at `75e55cb` on macOS and Linux. All 14 events survived capture. I needed the raw events to spot two of the three items Codex marked `failed`.

## Can I spot failures and declines during triage?

Replay a shell command that exits 1, a failed MCP call and a failed file change. Only the command contributed to `summary.actions.explicit_errors`. The others showed `result_observed`. Can I see Codex’s final status alongside Atel’s lifecycle state?

Also compare a failed command without an exit code with a declined command. Codex distinguishes those two, but it can report a declined patch as `failed`.

## What did the MCP tool return?

Try `atel action --output` with these two results.

- A failed call with `result: null` and an error message showed `null`. Can I also see the captured error?
- A successful call with `content: []` and `structured_content: {"answer":42}` showed blank output. Can I see the structured result within the requested output limit?

## What do I need to restore a named scope?

After restoring SQLite alone, `atel report --scope frozen` exited 4. Restoring the scope manifest too reproduced the original report. Could `atel backup --help` mention keeping `.atel/scopes/` with the snapshot?

## If native Windows is in scope

Try `atel init --storage-only` in a drive-letter project, then ingest an event and run a backup. On Windows I hit an invalid SQLite URI authority during init. I only tested drive-letter paths.
