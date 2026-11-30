#!/usr/bin/env node
// Exports Claude Code session transcripts for this project to Markdown in docs/ai-logs/.
//
// Usage:  node scripts/export-chat-logs.mjs
//
// Source:  ~/.claude/projects/<project-slug>/*.jsonl  (override with CLAUDE_LOG_DIR)
// Output:  docs/ai-logs/<date>_<session-id-prefix>.md  (one file per session, overwritten on re-run)
//
// Redaction: every non-empty line in scripts/redact.local.txt (git-ignored) is replaced
// with [REDACTED] in the output. Put e-mails, names, tokens etc. there.

import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const outDir = path.join(repoRoot, "docs", "ai-logs");
const slug = repoRoot.replace(/[:\\/]/g, "-");
const logDir = process.env.CLAUDE_LOG_DIR ?? path.join(os.homedir(), ".claude", "projects", slug);
const TOOL_RESULT_LIMIT = 4000;

const redactFile = path.join(repoRoot, "scripts", "redact.local.txt");
const redactions = fs.existsSync(redactFile)
  ? fs.readFileSync(redactFile, "utf8").split(/\r?\n/).map((s) => s.trim()).filter(Boolean)
  : [];

const redact = (text) =>
  redactions.reduce((acc, secret) => acc.split(secret).join("[REDACTED]"), text);

const truncate = (text, limit) =>
  text.length > limit ? `${text.slice(0, limit)}\n… [truncated ${text.length - limit} chars]` : text;

const fence = (text, lang = "") => {
  const ticks = text.includes("```") ? "````" : "```";
  return `${ticks}${lang}\n${text}\n${ticks}`;
};

function toolResultText(block) {
  if (typeof block.content === "string") return block.content;
  if (Array.isArray(block.content)) {
    return block.content.map((c) => (c.type === "text" ? c.text : `[${c.type}]`)).join("\n");
  }
  return "";
}

function renderSession(file) {
  const records = fs
    .readFileSync(file, "utf8")
    .split("\n")
    .filter(Boolean)
    .map((line) => {
      try {
        return JSON.parse(line);
      } catch {
        return null;
      }
    })
    .filter((r) => r && (r.type === "user" || r.type === "assistant") && !r.isSidechain);

  if (records.length === 0) return null;

  const sessionId = path.basename(file, ".jsonl");
  const started = records[0].timestamp ?? "";
  const out = [`# Claude Code session ${sessionId}`, "", `Started: ${started}`, ""];

  for (const r of records) {
    const content = r.message?.content;
    const time = r.timestamp ? ` _(${r.timestamp})_` : "";

    if (r.type === "user" && typeof content === "string") {
      out.push(`## 🧑 User${time}`, "", content, "");
      continue;
    }
    if (!Array.isArray(content)) continue;

    for (const block of content) {
      if (block.type === "text" && block.text?.trim()) {
        const who = r.type === "user" ? "🧑 User" : "🤖 Claude";
        out.push(`## ${who}${time}`, "", block.text, "");
      } else if (block.type === "tool_use") {
        out.push(
          `**Tool call: \`${block.name}\`**`,
          "",
          fence(JSON.stringify(block.input, null, 2), "json"),
          "",
        );
      } else if (block.type === "tool_result") {
        const text = truncate(toolResultText(block), TOOL_RESULT_LIMIT);
        out.push(
          `<details><summary>Tool result${block.is_error ? " (error)" : ""}</summary>`,
          "",
          fence(text),
          "",
          "</details>",
          "",
        );
      }
    }
  }

  const date = started.slice(0, 10) || "unknown-date";
  return { name: `${date}_${sessionId.slice(0, 8)}.md`, body: redact(out.join("\n")) };
}

if (!fs.existsSync(logDir)) {
  console.error(`No transcript directory found at ${logDir}`);
  process.exit(1);
}

fs.mkdirSync(outDir, { recursive: true });
const files = fs.readdirSync(logDir).filter((f) => f.endsWith(".jsonl"));
let written = 0;
for (const f of files) {
  const session = renderSession(path.join(logDir, f));
  if (!session) continue;
  fs.writeFileSync(path.join(outDir, session.name), session.body);
  console.log(`wrote docs/ai-logs/${session.name}`);
  written++;
}
console.log(`${written} session(s) exported, ${redactions.length} redaction rule(s) applied.`);
