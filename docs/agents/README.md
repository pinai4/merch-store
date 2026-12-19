# Working with AI agents

How the AI coding agent (Claude Code) is configured in this repository. This page is an overview for people; the files it links to are the source of truth.

## Principles

- **Small default context.** Only `CLAUDE.md` loads in every session. Everything else loads when it is needed: rules by file path, skills when they are invoked.
- **Tools before text.** What a linter, formatter or the compiler can check is enforced by the tool, not written as an instruction.
- **Same process as people.** The agent follows the same conventions as a developer; there are no agent-only process rules.

## Where things live

| Path | What it is | When it loads |
|---|---|---|
| [`CLAUDE.md`](../../CLAUDE.md) | Project rules and pointers | Every session |
| [`.claude/settings.json`](../../.claude/settings.json) | Permissions, enabled plugins, disabled built-in features | Every session (settings, not context) |
| [`.claude/rules/`](../../.claude/rules/) | Rules scoped to files with a `paths:` frontmatter, [`go.md`](../../.claude/rules/go.md) for Go files, [`web.md`](../../.claude/rules/web.md) for the web workspace | When the agent reads a matching file |
| [`.claude/skills/`](../../.claude/skills/) | Skills: step-by-step workflows such as `/implement-issue` | When invoked |
| [`docs/process/issue-tracker.md`](../process/issue-tracker.md) | Team process for issues, the board and pull requests; the agent follows it like a developer | When a skill or `CLAUDE.md` points to it |

Rules for a new language or area are added the same way: a file in `.claude/rules/` with `paths:` for its files, plus a linter for whatever can be checked automatically.

## Plugins

- `gopls-lsp` (official marketplace) connects the agent to the Go language server: compiler and type diagnostics after each edit, and code navigation. It runs `gopls` from `PATH`, so install it once:

  ```sh
  go install golang.org/x/tools/gopls@latest
  ```

  The plugin is enabled in `.claude/settings.json`. If `/plugin` does not list it as installed, run `/plugin install gopls-lsp@claude-plugins-official`.

- `typescript-lsp` (official marketplace) connects the agent to the TypeScript language server for the JavaScript of the web workspace (`.js`, `.jsx`, `.mjs`): diagnostics after each edit, with the `checkJs` settings of the app's `jsconfig.json`, and code navigation. These are the type errors the editor reports; no CI check runs them. The plugin runs `typescript-language-server` from `PATH`, which uses the global `typescript` package because the repository root has no `node_modules`. Install both once:

  ```sh
  npm install -g typescript-language-server typescript@6
  ```

  TypeScript stays on major 6: `typescript-language-server` runs `tsserver`, which TypeScript 7 does not ship, and 6 is the major that VS Code bundles. With a Node version manager, global packages belong to one Node version; install them again after switching versions.

  The plugin is enabled in `.claude/settings.json`. If `/plugin` does not list it as installed, run `/plugin install typescript-lsp@claude-plugins-official`.
