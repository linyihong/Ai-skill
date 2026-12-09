# Feedback Lesson: Scoped pre-commit verification must clear stale scope env vars before setting staged scope

> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的活躍計畫與驗證測試。

### 2026-12-09 - pre-commit 範圍化建置若未先清除殘留環境變數，回退全量時會被舊範圍污染

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。單一專案在 `pre-commit` 加入依 staged 變更範圍化建置（`ProjectReference` 閉包）時，原本只在有影響專案時覆寫 scope 環境變數，未先清除呼叫端可能殘留的 `SCOPE_ENV_KEYS`，且未對新分支補單元測試；檢視時發現若外層 shell 帶有過期的範圍變數，碰到全域設定檔（如 `.sln`、`Directory.Build.props`）回退全量時反而會沿用舊範圍而漏編。

#### One-line Summary

任何依變更計算範圍並透過環境變數傳遞給下游 runner 的 gate 模式（例如 `pre-commit`），在寫入新範圍前必須先清除整組 `SCOPE_ENV_KEYS`，並以單元測試覆蓋「範圍化、回退全量、清除殘留變數」三種路徑。

#### Human Explanation

1. 驗證編排器常用一組環境變數（例如 `SCOPE_ENV_KEYS`）把「只建置／只測哪些專案」傳給下層建置與測試腳本。
2. 當 `pre-commit` 新增「依 staged 檔案計算最小建置閉包」的最佳化，如果只在計算結果非空時寫入變數、結果為空（應退回全量）時什麼都不做，外層環境中殘留的舊變數就會被帶進下游。
3. 結果是：原本為了安全而退回全量建置的變更（例如改到 `.sln` 或共用 build props），在帶有殘留環境變數的 shell 裡會悄悄變成只建置舊專案，違反「不確定時保守全跑」原則。
4. 同時，範圍化建置絕不可寫入全量建置的快取紀錄鍵，否則會讓後續全量 gate 誤判命中。

#### Trigger

- 在 `pre-commit` 或其他局部驗證模式加入依變更縮小建置／測試範圍的邏輯。
- 透過環境變數把範圍傳給下層 runner，且「未設定該變數」代表退回全量。
- 檢視新加入的範圍化設定函式時，發現沒有先清除既有的 scope 環境變數，或缺乏直接測試該設定函式的單元測試。

#### Evidence

- Tool: 專案驗證編排器單元測試（`node <PROJECT_ROOT>/scripts/lib/test_verify_node_entry.mjs`）補上 `configure('pre-commit', ...)` 測試，驗證 staged 變更縮小範圍、殘留舊專案變數被清除、全域設定檔與文件變更退回全量（變數未設），並通過完整 pre-push 門禁。
- Sanitized excerpt: `for (const key of SCOPE_ENV_KEYS) delete env[key];` 置於 `pre-commit` 設定開頭，隨後僅在 staged 閉包非空時寫入建置範圍變數；全量快取記帳維持 `scopedBuild -> unit: null`。
- Evidence path: `<PROJECT_ROOT>/plans/active/2026-11-25-0843-incremental-verification-intelligence/_plan.md`（I3-10）、`<PROJECT_ROOT>/scripts/verify.mjs`、`<PROJECT_ROOT>/scripts/lib/test_verify_node_entry.mjs`。

#### Generalized Lesson

1. **先清後設**：凡是以「環境變數未設 = 退回全量」為約定的編排器，每個模式入口都要先清除整組 `SCOPE_ENV_KEYS`，再依本次快照寫入。
2. **可測的純設定函式**：把模式設定抽成接受 `env` 參數的匯出函式，讓單元測試能直接注入殘留環境變數，不必起整套子程序才能驗證。
3. **三路徑必測**：範圍化最佳化至少要有三個斷言——(a) 局部變更正確縮小範圍、(b) 全域設定檔變更退回全量、(c) 預先注入的殘留 scope 變數在兩種情況下都會被清除。
4. **局部建置不寫全量快取**：範圍化建置不可記帳到全量 build 單元，避免後續 gate 誤重用。

#### Agent Action

- 審查或實作任何 gate 範圍化改動時，檢查是否在寫入前清除所有 scope 環境變數。
- 確認「回退全量」不是靠「不賦值」假設環境乾淨，而是明確 `delete`。
- 補齊範圍化、回退全量與殘留清除三類單元測試後再提交。

#### Goal / Action / Validation

- Goal: `pre-commit` 範圍化建置在任何 shell 環境下都能精準縮小範圍，且在需要回退全量時不受殘留變數干擾。
- Action: 於 `configure('pre-commit')` 開頭清除 `SCOPE_ENV_KEYS`，並補齊三路徑單元測試。
- Validation or reference source: 注入殘留變數執行單元測試，確認局部變更覆寫為正確閉包、全域設定檔變更後變數為 `undefined`。

#### Applies When

- 驗證編排器以環境變數向下層 runner 傳遞建置或測試範圍，且變數缺席代表全量執行。

#### Does Not Apply When

- 範圍完全透過顯式 CLI 參數傳遞、下游完全不讀環境變數。

#### Validation

單元測試覆蓋局部範圍化、殘留變數清除與全域檔案退回全量皆通過，且完整 pre-push 門禁通過。

#### Promotion Target

- `workflow/cross-cutting/project-tooling/verification-architecture.md` 或驗證編排類 `common` 條目；尚未決定。

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- 已更新 `feedback/history/development-guidance/common/README.md` 索引列。
- 依 reusable-guidance-boundary 檢查：具體專案檔名與本地絕對路徑留在專案 repo。

#### Transfer Contract

- Inputs: 驗證編排器新增局部範圍化模式，並以環境變數傳遞範圍給下游建置／測試腳本。
- Mechanism: 若未先清除既有 scope 環境變數，回退全量分支（不寫入變數）會繼承外層 shell 的舊範圍而漏編。
- Decision: 在模式設定開頭一律清除整組 `SCOPE_ENV_KEYS`，再依本次變更快照條件寫入，並以單元測試鎖定三路徑。
- Verification: 注入殘留變數後，全域設定變更時該變數必須為 `undefined`，局部變更時必須等於新閉包。
- Counterexample: 若下游 runner 不讀任何 scope 環境變數、只吃當次命令列旗標，則不會發生環境變數污染。
- Transfer case: 任何以環境變數控制增量建置或測試範圍的多語言驗證編排器（Node、.NET、Python、Go）。

#### Intelligence Review

- Decision: deferred
- Reason: 先記為 candidate；待第二個專案或第二種 gate 模式出現同類「殘留環境變數破壞保守回退」問題時再評估 promotion。
- Target: none
- Revisit: When a second project or gate mode hits stale scope env leakage on fallback; re-evaluate promotion target at that point.

#### Abstraction Check

- Swap-project test: PASS — 任何以環境變數傳遞範圍且以未設代表全量的驗證編排器皆適用。
- Project evidence kept in: `<PROJECT_ROOT>/plans/active/2026-11-25-0843-incremental-verification-intelligence/_plan.md`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
