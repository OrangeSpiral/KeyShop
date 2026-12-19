// Exports this project's Claude Code sessions to docs/chat-log/, one markdown file each.
// Usage, from the repo root:  node scripts/export-chat-log.mjs
//
// Prompts and replies are written in full, tool calls as one line each, tool output not at all.
// Safe to re-run: it overwrites its own files.

import fs from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { parseEnv } from 'node:util'

const repoRoot = path.resolve(import.meta.dirname, '..')
const outDir = path.join(repoRoot, 'docs', 'chat-log')

// Claude Code names the folder after the project path, with every symbol turned into "-".
const transcriptDir = path.join(
  os.homedir(), '.claude', 'projects', repoRoot.replace(/[^a-zA-Z0-9]/g, '-'),
)

// --- Secrets -----------------------------------------------------------------

// The real secret values in .env, so they are caught wherever they appear.
function readEnvSecrets() {
  const envFile = path.join(repoRoot, '.env')
  if (!fs.existsSync(envFile)) {
    console.warn('Warning: no .env found, so secrets are only matched by pattern.')
    return []
  }
  const secrets = []
  for (const [name, value] of Object.entries(parseEnv(fs.readFileSync(envFile, 'utf8')))) {
    if (/KEY|SECRET|TOKEN|PASSWORD/i.test(name)) secrets.push(value)
    const password = value.match(/:\/\/[^:@/]*:([^@]+)@/)?.[1]
    if (password) secrets.push(password, decodeURIComponent(password))
  }
  return secrets.filter((secret) => secret !== '')
}

const envSecrets = readEnvSecrets()

// Things that look like secrets even if they were never in .env.
const secretPatterns = [
  [/(\w+:\/\/[^\s:/@]*:)[^\s@]+@/g, '$1[REDACTED]@'], // password inside a URL
  [/\b(npg_|sk-|sk_|rk_|whsec_|gh[pousr]_|github_pat_|rnd_|AKIA)[\w-]{8,}/g, '[REDACTED]'], // API keys
  [/\beyJ[\w-]{10,}\.[\w-]+\.[\w-]+/g, '[REDACTED]'], // JWTs
  [/\b(Bearer\s+)[\w.-]{12,}/gi, '$1[REDACTED]'],
  [/\b(\w*(?:password|secret|api_?key|token)\s*=\s*)[^\s"'`]+/gi, '$1[REDACTED]'], // PGPASSWORD=...
  [/-----BEGIN [A-Z ]*PRIVATE KEY-----[\s\S]*?-----END [A-Z ]*PRIVATE KEY-----/g, '[REDACTED]'],
]

function redact(text) {
  for (const secret of envSecrets) text = text.replaceAll(secret, '[REDACTED]')
  for (const [pattern, replacement] of secretPatterns) text = text.replace(pattern, replacement)
  return text
}

// --- Turning records into markdown ----------------------------------------------

// Message content is either a plain string or a list of blocks (text, image, tool_use...).
function toBlocks(content) {
  return typeof content === 'string' ? [{ type: 'text', text: content }] : content
}

// The user's words from a record, or '' if the record is not something the user wrote.
function promptText(record) {
  let content = []
  if (record.type === 'user' && !record.isMeta && !record.isCompactSummary) {
    content = record.message.content
  } else if (
    // A message sent while Claude was still working is stored as an attachment.
    record.type === 'attachment' &&
    record.attachment.type === 'queued_command' &&
    record.attachment.commandMode === 'prompt'
  ) {
    content = record.attachment.prompt
  }
  const parts = []
  for (const block of toBlocks(content)) {
    if (block.type === 'text') parts.push(block.text)
    if (block.type === 'image') parts.push('*[image attached]*')
  }
  // The app wraps pasted text in <pasted_content> tags. Keep the text, drop the tags.
  return parts.join('\n\n').replace(/<\/?pasted_content[^>]*>/g, '').trim()
}

// One line per tool call: its name plus the most telling input.
function toolLine(block) {
  const input = block.input
  const detail =
    input.description ?? input.file_path ?? input.recap ?? input.intro ?? input.pattern ??
    input.command ?? input.url ?? input.query ?? input.skill ?? input.name ?? ''
  // Redact before shortening: half a secret would no longer match the patterns.
  let line = redact(String(detail)).replace(/\s+/g, ' ').replaceAll('`', "'")
  if (line.length > 160) line = line.slice(0, 160) + '…'
  const name = block.name.replace(/^mcp__/, '').replaceAll('__', ': ')
  return line ? `- 🔧 **${name}** \`${line}\`` : `- 🔧 **${name}**`
}

function toMarkdown(session) {
  const lines = [
    `# ${session.title}`,
    '',
    `Session \`${session.id}\`, started ${formatTime(session.start)}. Times are UTC.`,
    'Exported by `scripts/export-chat-log.mjs`. Prompts and replies are in full, tool calls are one line each.',
  ]
  let speaker = ''
  let previousWasTool = false

  // Adds a heading whenever the conversation switches between the user and Claude.
  function startTurn(name, record) {
    if (speaker === name) return
    speaker = name
    previousWasTool = false
    lines.push('', '---', '', `## ${name} · ${formatTime(record.timestamp)}`)
  }

  for (const record of session.records) {
    const prompt = promptText(record)
    if (prompt) {
      startTurn('User', record)
      lines.push('', prompt.replace(/^/gm, '> '))
    }
    if (record.type !== 'assistant') continue
    for (const block of record.message.content) {
      if (block.type === 'text' && block.text.trim()) {
        startTurn('Claude', record)
        lines.push('', block.text.trim())
        previousWasTool = false
      }
      // Some short updates between tool calls are stored, condensed, as "thinking" text.
      // Claude's actual internal thinking is stored empty, so there is nothing to export.
      if (block.type === 'thinking' && block.thinking.trim()) {
        startTurn('Claude', record)
        lines.push('', `*Progress note:* ${block.thinking.trim()}`)
        previousWasTool = false
      }
      if (block.type === 'tool_use') {
        startTurn('Claude', record)
        if (!previousWasTool) lines.push('') // a blank line starts a new list
        lines.push(toolLine(block))
        previousWasTool = true
      }
    }
  }
  return redact(lines.join('\n') + '\n')
}

function formatTime(timestamp) {
  return timestamp.slice(0, 16).replace('T', ' ') // 2026-12-17T08:22:37.510Z -> 2026-12-17 08:22
}

// --- Reading transcripts --------------------------------------------------------

// A transcript is a .jsonl file: one JSON record per line.
function readSession(fileName) {
  const all = fs.readFileSync(path.join(transcriptDir, fileName), 'utf8')
    .split('\n')
    .filter((line) => line.trim() !== '')
    .map((line) => JSON.parse(line))
  const records = all.filter(
    (record) => ['user', 'assistant', 'attachment'].includes(record.type) && !record.isSidechain,
  )
  return {
    id: path.basename(fileName, '.jsonl'),
    title: all.findLast((record) => record.customTitle)?.customTitle ?? 'Untitled session',
    start: records[0]?.timestamp,
    records,
    uuids: new Set(records.map((record) => record.uuid)),
  }
}

// --- Main -----------------------------------------------------------------------

if (!fs.existsSync(transcriptDir)) {
  console.error(`No transcripts found at ${transcriptDir}`)
  process.exit(1)
}

const sessions = fs.readdirSync(transcriptDir)
  .filter((name) => name.endsWith('.jsonl'))
  .map(readSession)
  .filter((session) => session.records.length > 0)
  .sort((a, b) => a.start.localeCompare(b.start) || b.records.length - a.records.length)

fs.mkdirSync(outDir, { recursive: true })
const exported = []
for (const session of sessions) {
  // A side chat starts as a copy of its parent session. Skip it if it added nothing new.
  // Longer sessions sort first, so the parent is always in `exported` by now.
  const parent = exported.find((other) => session.uuids.isSubsetOf(other.uuids))
  if (parent) {
    console.log(`Skipped ${session.id}: everything in it is also in ${parent.id}`)
    continue
  }
  const day = session.start.slice(0, 10)
  const time = session.start.slice(11, 16).replace(':', '')
  const fileName = `${day}_${time}_${session.id.slice(0, 8)}.md`
  fs.writeFileSync(path.join(outDir, fileName), toMarkdown(session))
  exported.push(session)
  console.log(`Wrote docs/chat-log/${fileName} (${session.title})`)
}
