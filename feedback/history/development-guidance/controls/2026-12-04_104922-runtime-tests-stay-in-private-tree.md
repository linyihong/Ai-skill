> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-04 - Runtime Trees Must Not Host Or Advertise Private Tests

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。

#### One-line Summary

When a public runtime tree and a private validation tree are split, keep every test source, live command, and private module path out of the public tree—and make the mechanical gate cover the same module set the policy names.

#### Human Explanation

Teams often ship a public runtime repository (or publishable Maven modules) while keeping contract, unit, and live suites in a private maintainer tree. The split fails in two quiet ways: (1) tests stay under `src/test` in the runtime modules because a hook only blocks a subset of modules; (2) public README / CHANGELOG / flow docs still paste private module names and `mvn -pl …` commands, which re-exports the private tree through documentation. A third variant appears when one artifact later grows multiple surfaces (for example web + app): onboarding validators keyed to a single surface class keep looking at a deleted factory or the wrong downloads facade, so the private tree cannot even commit until the gate is updated.

#### Trigger

- Policy or release flow says runtime modules must not contain `src/test`, but staged or tree tests still land.
- Public docs mention private `*-test` modules, live profiles, or maintainer-only commands.
- A single Maven artifact splits into multiple `SdkSurface` / backend kinds and onboarding checks still assume one surface class / one downloads facade.
- A hook or verify script blocks only some modules while others keep grandfathered `src/test`.

#### Evidence

- Tool: pre-commit / verify script boundary scan + private-tree onboarding validator.
- Sanitized excerpt: runtime commit deleted `src/test` for cleaned modules; private test modules received the suites; public docs dropped private run commands; onboarding maps were updated for dual-surface layout.
- Evidence path: `<PROJECT_ROOT>/` private test module README and public runtime release-flow note (no private paths in the public note).

#### Generalized Lesson

1. **Placement:** Unit, contract, and live tests belong in the private validation tree (`*-test` / sibling test modules), never under public runtime `src/test`.
2. **Documentation boundary:** Public runtime docs describe product APIs and release gates only. Private module paths, live profiles, and maintainer `mvn` invocations stay in the private tree’s own README / scripts.
3. **Gate ↔ policy parity:** If the written rule names a module set (or “all `*-sdk`”), the mechanical check must use that same set. A narrower staged-path allowlist or “cleaned modules only” list is a silent exception, not compliance.
4. **Surface-aware validators:** When one artifact exposes multiple surfaces / backend kinds, validators must resolve each surface class, context, and downloads facade explicitly—not the first `*DownloadsFacade.java` on disk or a retired root factory class.

#### Agent Action

1. Before adding tests for a publishable SDK module, open or create the private `*-test` module and put sources there.
2. When editing public README / CHANGELOG / release-flow docs, strip private tree paths and commands; point readers only to high-level “tests live in the private validation tree” language if needed.
3. When tightening a no-`src/test` rule, update the hook / verify script to cover every runtime module the rule claims—not just the modules already cleaned.
4. After a multi-surface split, update onboarding maps (surface class, context class, backend kind, downloads facade preference) in the same change set as the split.
5. Do not treat “hook green” as proof if the hook’s module list is narrower than the policy paragraph.

#### Goal / Action / Validation

- Goal: Keep public runtime trees free of tests and private validation leakage.
- Action: Migrate tests, strip public docs, align mechanical gates and dual-surface onboarding checks.
- Validation: Runtime tree has no `src/test` for gated modules; public docs have no private module paths/commands; private onboarding validator passes against the dual-surface layout.

#### Applies When

- A repository or module set is published / synced as runtime-only.
- Tests, fixtures, or live smoke live in a separate private maintainer tree.
- Release hooks claim to forbid runtime tests.

#### Does Not Apply When

- The project intentionally ships a single open tree that includes tests (no public/private split).
- Documentation is itself private and never synced to the public surface.

#### Validation

- Search public runtime tree for `src/test` under gated modules → empty.
- Search public docs for private test-module names and live maintainer commands → none.
- Stage a forbidden `src/test` path under each gated module name and confirm the hook fails.
- For multi-surface artifacts, confirm onboarding resolves each surface + the intended downloads facade.

#### Promotion Target

- `enforcement/failure-patterns/policy-gate-narrower-than-stated-rule.md`
- development-guidance controls / SDK release checklists (when present)

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- Added sibling failure pattern `enforcement/failure-patterns/policy-gate-narrower-than-stated-rule.md`.
- Update `feedback/history/development-guidance/controls/README.md` index row.
- Update `enforcement/failure-patterns/README.md` index row.
- Project-specific run commands remain only under `<PROJECT_ROOT>/` private test docs.

#### Transfer Contract

- Inputs: public/runtime tree + private validation tree + a written “no tests in runtime” rule.
- Mechanism: agents follow hooks and docs as authority; if either is narrower or leakier than the rule, exceptions become the default.
- Decision: if policy forbids runtime tests, put sources and commands only in the private tree and make the gate enumerate the same modules the policy names; update surface maps when one artifact grows multiple surfaces.
- Verification: forbidden-path mutation fails the gate for every named module; public docs contain no private module paths; dual-surface onboarding green.
- Counterexample: intentionally unified open-source tree that ships tests with the library.
- Transfer case: any multi-module SDK monorepo that syncs a public subset while keeping Cucumber/live suites private.

#### Intelligence Review

- Decision: method-only
- Reason: Cross-skill prevention is captured as an enforcement failure pattern; no new intelligence atom this round.
- Target: enforcement/failure-patterns/policy-gate-narrower-than-stated-rule.md
- Revisit: none
- Discovery: none

#### Abstraction Check

- Swap-project test: PASS — any public/private validation split still needs gate↔policy parity and no private path leakage in public docs
- Project evidence kept in: `<PROJECT_ROOT>/` private test module docs
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
