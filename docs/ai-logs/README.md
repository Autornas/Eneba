# AI chat logs

Full Claude Code conversation history for this project (prompts, responses and tool calls),
required by the assignment deliverables.

## Updating

```powershell
node scripts/export-chat-logs.mjs
```

- Reads the raw transcripts from `~/.claude/projects/<project>/*.jsonl`.
- Writes one Markdown file per session here: `<date>_<session-id>.md`. Re-running overwrites them with the latest content.
- Strings listed in `scripts/redact.local.txt` (git-ignored, one per line) are replaced with `[REDACTED]`.
  Add your e-mail, real name or any secrets there before committing.
- Long tool outputs are truncated to keep the files readable; prompts and responses are never truncated.

## Sessions

- `2026-11-30_9db1d6fc.md`: the main session (all steps).
- `2026-11-30_36e04479.md`: a fork of `9db1d6fc`, created on 2026-12-01 when the step 9 live check
  (Render deploy, live homepage, logs, PR #14) was moved to its own session so step 10 could start.
  A fork starts with a copy of the parent's conversation, so everything before the fork repeats
  `9db1d6fc`; only the part after it (the live check) is new.
