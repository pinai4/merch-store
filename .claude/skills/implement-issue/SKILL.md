---
name: implement-issue
description: 'Implement one GitHub issue of this repository end to end, with two checkpoints: a plan before any change and a review before anything is committed or published. Takes an issue number or URL. Run after a merge with the same issue to clean up.'
argument-hint: '<issue number or URL>'
license: MIT
compatibility: 'Requires Git and the GitHub CLI (gh), authenticated with the repo and project scopes.'
disable-model-invocation: true
---

# Implement a GitHub Issue

Take one issue from the plan to an open pull request. The process, the conventions and the `gh` commands are defined in [`docs/process/issue-tracker.md`](../../../docs/process/issue-tracker.md), section "Working on a task". Read that document first; this skill adds the order of steps and two checkpoints where the user decides.

The argument is an issue number (`12`) or URL (`https://github.com/<owner>/<repo>/issues/12`). Take the number from it. If there is no argument, ask for one.

## Checkpoints

- **Checkpoint 0 — plan.** Before any file, branch, issue or board change.
- **Checkpoint 1 — review.** After the change is made and checked, before any commit, push or pull request.

At a checkpoint, show the content listed for it, then stop and wait. Continue only after the user approves. If the user asks for changes, make them and show the checkpoint again. Nothing leaves the working tree before checkpoint 1 is approved.

Between the two checkpoints, an optional review by a subagent with a fresh context checks the change (step 7). The user decides at checkpoint 0 whether it runs.

Keep the user's instructions from every checkpoint as the user wrote them: the answers and change requests at checkpoint 0, and each round of rework after checkpoint 1. The review gets them.

## Workflow

### 1. Load the issue

```bash
gh issue view <n> --json number,title,state,body,labels,milestone,assignees,url
gh api graphql -f query='{repository(owner:"<owner>",name:"<repo>"){issue(number:<n>){
  parent{number title body}
  blockedBy(first:20){nodes{number title state}}
  closedByPullRequestsReferences(first:5){nodes{number state merged}}}}}'
```

Decide the kind of issue:

- **Roadmap task:** has a milestone and a parent epic. Read the epic: its scope, requirements and open questions apply to the task.
- **Outside the roadmap:** no milestone and no parent (see "Work outside the roadmap" in the conventions).
- **Bug:** label `bug`, body from the Bug form (what happened, expected behaviour, steps to reproduce).

Read every README section, ADR and file listed in the issue's Context and References. For an issue outside the roadmap, find the relevant sections yourself when the change touches architecture, contracts, messaging or deployment.

### 2. Check the starting state

Stop and tell the user, without trying to fix it, if:

- The issue is closed. If a merged pull request closed it, offer the post-merge step instead.
- The issue is blocked: an issue in `blockedBy` is still open. Name the open blockers.
- `git status --porcelain` shows changes. Name the files.
- The current branch is not `main`, or `main` differs from `origin/main` after `git fetch origin main`.
- The issue is a task or a bug without acceptance criteria. In this case continue to checkpoint 0 and propose the criteria there.

### 3. Checkpoint 0: plan

Show:

- The kind of issue and the context that was read (epic, README sections, ADRs).
- The files to create and to change, with one line each on what changes.
- For each acceptance criterion: how it will be met and how it will be verified.
- For a bug: how the problem is reproduced first, and the test that fails before the fix and passes after it.
- Open questions of the parent epic that this task decides, with a proposed answer.
- Anything unclear in the issue, as questions with a recommended answer.
- Proposed acceptance criteria, if the issue has none. After approval, add them to the issue body.
- The branch name: `<type>/<n>-<slug>`. The type comes from the label: `type: feature` → `feat`, `type: chore` → `chore`, `type: docs` → `docs`, `bug` → `fix`.
- The line `Review: yes/no — <reason>`. Propose `yes` when the change touches code, contracts, configuration or process logic, and `no` for a small text-only change such as a typo or wording in docs. The user approves it with the plan.

If the work looks larger than one pull request of about two days (Size `L`), say so and propose a split instead of a plan: new sub-issues of the same epic, or separate issues outside the roadmap, with their dependencies. Create them only after approval.

### 4. Start the work

After approval:

1. Assign the issue to the user: `gh issue edit <n> --add-assignee @me`.
2. Set Status to **In progress** on the project board (commands in the conventions document).
3. Create the branch from `main`: `git switch -c <branch>`.

### 5. Implement

- Stay inside the approved plan. If the plan has to change, or the work grows beyond one pull request, stop and explain before going on.
- Follow `CLAUDE.md`. An architectural change updates `docs/architecture/README.md`; a significant decision adds an ADR.
- Add or update the tests that the acceptance criteria need.

### 6. Verify

- Run the checks that exist in the repository: `task lint` and `task test` when the Taskfile provides them, plus the checks of the touched modules. If a check does not exist yet, say so; do not invent results.
- Go through every acceptance criterion and record how it was verified, or why it can only be verified after the merge.

### 7. Review

Run this step when the plan says `Review: yes`. Otherwise go to checkpoint 1.

1. Record the state of the working tree:

   ```bash
   git rev-parse HEAD
   git status --porcelain
   git diff main | sha256sum
   git ls-files --others --exclude-standard -z | xargs -0 -r sha256sum
   ```

2. Run one `general-purpose` subagent with the Agent tool. Do not set `model`: the subagent uses the session model. The prompt has:
   - the instruction to read [`review.md`](review.md) in this skill folder and to follow it; the subagent reads it, not the main thread;
   - the issue number and the repository (`<owner>/<repo>`);
   - the approved plan, as approved;
   - the user's instructions, word for word, grouped by round: checkpoint 0, rework 1, rework 2, and so on;
   - on a review after rework: the previous findings and the decision on each one;
   - the commands for the change: `git diff main` and `git ls-files --others --exclude-standard`.

   The prompt does not contain the author's reasoning: why something was done one way and not another, what was tried, what the author is unsure about. The subagent gets the diff by running the commands, not as pasted text.
3. Run the commands of item 1 again. If any output differs, stop: show `git status --short`, tell the user that the review changed the working tree, and wait. Do not revert anything.
4. Check every finding against the code before acting on it. A subagent can be wrong.
   - **`must`, confirmed, fits the approved plan:** fix it, then run the checks of step 6 again.
   - **Disproved:** decline it, with the reason.
   - **Everything else**, including every `should` finding and a `must` finding whose fix goes beyond the plan: leave it for the user.

   Do not run the review again in the same pass.

### 8. Checkpoint 1: review

Show:

- `git status --short` and `git diff --stat`. The user reviews the full diff in the IDE.
- The checks that ran and their results, including failures.
- Each acceptance criterion: met / how verified, or not yet verifiable and why.
- The review findings, or `Review: skipped — <reason>`:

  | # | Severity | Location | Finding | Decision |
  |---|---|---|---|---|
  | 1 | must | `file:line` | one line | fixed |
  | 2 | should | `file:line` | one line | declined: reason |
  | 3 | should | `file:line` | one line | waiting for the user |

- The commit plan: for each commit, its files and its Conventional Commits message. One commit per logical change.
- The pull request draft: title, base and head branch, and the description filled from the repository template (`.github/pull_request_template.md`), including `Closes #<n>`. Follow the "Title Format" and "Description Format" sections of [`git-pr`](../git-pr/SKILL.md).

If the user asks for changes, this is a round of rework:

1. Make the changes and run the checks of step 6 again.
2. Decide on the review for this round with the rule of checkpoint 0. It does not run when the plan says `Review: no` and the user did not ask for it, or when the rework changed no files, for example only the commit plan or the pull request draft. Otherwise, propose `Review: yes/no — <reason>` for the round, judging by what the rework changed: `yes` for changes to code, contracts, configuration or process logic, `no` for a small or text-only change. Ask the user and wait for the answer.
3. If the answer is yes, run step 7 again. The review gets the user's instructions of every round so far, the previous findings and their decisions. Run one review pass per round.
4. Show checkpoint 1 again.

### 9. Commit, push and open the pull request

After approval:

1. Make the planned commits with the `git-commit` skill, one logical change at a time.
2. Open the pull request by following the workflow of [`git-pr`](../git-pr/SKILL.md), steps 1–8. The draft approval of its step 5 was given at checkpoint 1: do not ask again, unless the title or description changed after the approval.
3. Make sure Status is **In review** on the project board. The board workflow for linked pull requests usually sets it; set it if it did not.

### 10. Report

Give the pull request URL and list every change made in GitHub during the run: assignee, Status changes, issue body edits, created issues, the pull request. Remind the user that merging is theirs.

## After the merge

When the skill runs for an issue that a merged pull request closed:

1. `git switch main` and `git pull --ff-only`.
2. Delete the local branch with `git branch -d <branch>`. If Git refuses because the branch is not merged, stop and ask; do not use `-D`.
3. Offer to tick the acceptance criteria in the closed issue that were verified.
4. Roadmap task: if all sub-issues of the parent epic are closed, show the epic's acceptance criteria and offer to close it. If all issues of the milestone are closed, remind the user that the milestone closes when the phase's end-to-end check passes.

Close nothing without the user's approval.

## Safety rules

- Do not merge, approve or enable auto-merge on the pull request. Merging is the user's step.
- Do not push to `main`. Do not force push.
- Do not change issues other than the one being implemented, except issues the user approved at a checkpoint.
- Do not change the Git or `gh` configuration, repository settings, rulesets or the project's fields and views.
- Do not commit secrets, for example `.env` files, credentials or private keys. `CLAUDE.local.md` is personal and stays untracked.
