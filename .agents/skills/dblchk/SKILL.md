---
name: dblchk
description: >-
  Iterative double-check audit (sporttrax-double-check / dblchk) for reviewing
  uncommitted changes, branch diffs, or completed code. Interviews the operator
  upfront if any requirements or constraints are unclear, then runs an
  autonomous audit-fix-verify loop until no meaningful improvements remain
  across performance, speed, reliability, simplicity (no bloat), and
  best-solution effectiveness. Use when the user invokes /dblchk,
  /sporttrax-double-check, or asks to double-check, audit, or tighten completed
  code or changes. Never stages, commits, or pushes.
---

# SportTrax Double-Check (`/dblchk`)

Iteratively review and refine a change or completed code until it is **fast,
performant, reliable, simple, bloat-free, and confirmed to be the cleanest
effective solution**.

> **Hard boundaries:**
> - **Never `git add`, `git commit`, or `git push`.**
> - **Never revert unrelated user changes.**
> - **Never invent speculative abstractions or churn on cosmetic nitpicks.**

Use `update_steps` to track progress through the workflow.

---

## Phase 1 — Scope & Context

1. **Determine the review target:**
   - If the user named specific files, directories, commits, or a PR/branch,
     scope to those.
   - Otherwise, check uncommitted and untracked changes first
     (`git status --short`, `git diff --name-only HEAD`,
     `git ls-files --others --exclude-standard`).
   - If the working tree is clean, check commits ahead of the default branch
     (`git diff --name-only main...HEAD` or `master...HEAD`).
   - If there is still no clear target, ask the operator what to double-check
     and stop until they answer.
2. **Read `./references/repo-profile.md`** for this repository's stack
   invariants, pitfalls, and exact verification commands.
3. **Read the code in full context:** inspect the diff, the modified/target
   files, and their immediate callers, types, and tests so you understand the
   actual problem being solved — not just isolated lines.

---

## Phase 2 — Operator Interview (Upfront Clarification)

Before auditing or editing, check whether anything material is ambiguous:

- Unclear product intent, edge-case expectations, or acceptance criteria
- Unstated performance, scale, or backwards-compatibility constraints
- Unusual workarounds or tradeoffs in the diff that may be intentional

If any genuine questions exist, **interview the operator now** using
`ask_question` (concise, concrete questions with recommended defaults) and wait
for their answers before entering the loop.

If intent and constraints are already clear from the conversation, repo docs,
and diff, skip the interview without ceremony.

---

## Phase 3 — Iterative Audit-Fix-Verify Loop (Max 4 Passes)

Run up to **4 passes** (`Pass 1` … `Pass 4`). Stop as soon as a pass produces
**zero meaningful findings** and all verification checks are green on the final
state of the code.

### 3a. Audit Against the 4 Pillars

Evaluate the scoped code critically against:

1. **Simplicity & No Bloat**
   - Is this the simplest, most direct way to solve the problem?
   - Cut dead code, unused imports/vars, premature abstractions, unnecessary
     indirection/wrappers, duplicated logic, redundant checks, and bloated
     diffs.
   - Prefer native language/framework primitives and existing repo helpers over
     custom code.
2. **Performance & Speed**
   - Catch N+1 queries or N+1 API calls, avoidable O(N²) scans, redundant work
     in hot paths, excessive allocations or reactive re-renders, blocking I/O,
     unbounded queries/buffers, bundle leaks, and missing cleanup of
     timers/listeners/subscriptions.
3. **Reliability & Correctness**
   - Check edge cases, null/empty/error states, race conditions, idempotency,
     lifecycle/resource cleanup, auth/security boundaries, data integrity, and
     test coverage for real failure modes.
4. **Effectiveness & Best Solution**
   - Confirm the code truly fixes the root cause (not a fragile symptom patch),
     conforms to repo conventions (`AGENTS.md` / `CLAUDE.md` and
     `./references/repo-profile.md`), and has no strictly better, simpler
     solution within scope.

**Audit execution strategy:**
- For **non-trivial diffs** (4+ files or cross-cutting logic) on Pass 1, fan out
  **3 parallel read-only `research` subagents** via `invoke_subagent` in one
  turn:
  1. `Role: "Simplicity & Design Auditor"` — Simplicity, no bloat,
     effectiveness, repo conventions, and dead code.
  2. `Role: "Performance & Speed Auditor"` — Speed, complexity, queries/network,
     rendering/memory, and bundle/runtime overhead.
  3. `Role: "Reliability & Security Auditor"` — Correctness, edge cases, race
     conditions, security boundaries, and test gaps.
  Pass each subagent the scoped file list, `./references/repo-profile.md`, and
  any operator interview answers. Wait for all 3 before triaging.
- For **small/focused diffs** (1–3 files) or follow-up passes (`Pass 2+`),
  audit directly with fresh eyes on the full current diff (including your own
  edits from the previous pass) so follow-up passes stay fast and catch any
  regressions or leftover bloat.

### 3b. Materiality Gate (Anti-Churn Filter)

Classify every finding strictly:

- **Meaningful** (acts as loop continuation):
  - `Blocker` / `High`: bugs, security holes, data loss, race conditions,
    broken invariants, failing checks, missing tests for non-trivial bug
    fixes/logic.
  - Concrete `Medium`: measurable performance win, meaningful simplification or
    bloat removal (cutting redundant code/abstractions), clear reliability
    hardening, or a cleaner idiomatic fix.
- **Non-Meaningful** (must **not** trigger edits or another pass):
  - Subjective naming/style preferences, formatting bikeshedding, speculative
    future-proofing, or unrelated refactoring outside the scoped work.

**Ambiguous tradeoff gate:** If a meaningful finding involves a product
decision, breaking contract change, or risky architectural rewrite, pause and
ask the operator via `ask_question` before changing it.

### 3c. Convergence Check

- If **0 Meaningful findings** remain:
  - If verification (3e) has not yet been run on the **current unmodified
    files**, run it now.
  - Once verification is green with 0 Meaningful findings → **exit the loop
    (converged)**.

### 3d. Apply Minimal, High-Impact Fixes

- Apply clean, minimal edits for all approved Meaningful findings.
- Delete bloat and unused code only after verifying no remaining references
  across the repo.
- Add or update focused tests when fixing a bug or tightening non-trivial
  behavior.

### 3e. Verify

Run the applicable checks from `./references/repo-profile.md` (formatter,
linter, typecheck, targeted/full tests, and build/theme checks when relevant to
touched files).

- If any check fails, fix the failure immediately and re-run until green before
  starting the next audit pass.
- Increment the pass counter and return to **3a** to confirm the updated code
  is clean.

### Pass Cap

If **Pass 4** still finds meaningful issues, stop cleanly rather than looping
indefinitely. Report what was fixed, what remains, and ask the operator how
they want to proceed.

---

## Phase 4 — Concise Final Report

Summarize clearly without padding:

- **Verdict:** Converged cleanly in N pass(es) — or stopped at Pass 4 / waiting
  on operator decision.
- **Pass Summary:** One line per pass (findings fixed/simplified, or clean).
- **Changes Made:** Grouped by *Simplicity & No Bloat*, *Performance & Speed*,
  *Reliability & Correctness*, and *Effectiveness* (or "None — code was already
  clean").
- **Verification:** Exact commands run and pass/fail results.
- **Residual Notes:** Any intentional tradeoffs or out-of-scope follow-ups left
  untouched (or "None").
