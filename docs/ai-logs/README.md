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
