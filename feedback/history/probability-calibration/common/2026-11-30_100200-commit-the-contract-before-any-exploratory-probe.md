> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-11-30 - Commit the contract before any exploratory probe, not only before the final tuning

Status: candidate

#### Reuse Evidence

N=1：同一 consumer 的第三次完整校準（2026-11-30）；尚無獨立 consumer 重用證據。

#### One-line Summary

契約的凍結要以 commit 為證，且早於任何探測性調參；先探測再補提交契約，即使目標沒改，也無法分辨它是否被探測結果影響，凍結的證據變弱。

#### Human Explanation

這一輪的契約文字與目標都在調參前寫好，但提交是在四次條帶探測之後才做的；`frozen_before_any_parameter_change` 是自報欄位，沒有機制能證明。前一輪（先提交再調）可以用 commit 順序證明。弱化發生在「為了確認設計方向，先跑幾組」的時候：探測看起來不算調參，但已經看過候選與指標的關係。

#### Trigger

- 契約還沒有 commit 就要跑任何改變候選的探測
- 「只是先確認方向」的探測
- `frozen_before_any_parameter_change` 只靠自報

#### Evidence

- Tool: 比較契約檔的 commit 時間與候選參數第一次被改動的時間
- Sanitized excerpt: 契約 commit 在四次探測之後；目標與容差沒有編輯；紀錄以 `freeze_note` 誠實標出
- Evidence path: `<PROJECT_ROOT>/docs/` 的校準紀錄（`freeze_note`）

#### Generalized Lesson

1. 凍結 = 契約檔已 commit；探測（即使只是方向確認）在 commit 之後。
2. 探測若必須先做，先把探測本身記成基線或參照量測，不改候選。
3. 若順序已被打破，在紀錄寫明並降低對這次凍結的信任（`freeze_note`）。
4. 能機械檢查就檢查：契約 commit 時間早於候選 commit。

#### Agent Action

- 先做：先做：先 commit 契約，再開始任何會改變候選的探測。
- 不要做：不要做：把自報欄位當成凍結證據；事後補提交卻不標記。

#### Goal / Action / Validation

- Goal: 凍結的證據可被第三者核對。
- Action: 先 commit 契約，再探測；順序被打破時標註。
- Validation or reference source: 契約 commit 與候選第一次改動的時間比較。

#### Applies When

- 契約凍結要作為驗收依據的校準流程

#### Does Not Apply When

- 純探索、尚無驗收契約的研究

#### Validation

契約 commit 時間早於候選 commit；紀錄無 `freeze_note`。

#### Promotion Target

- `workflow/probability-calibration/validators`（契約 commit 時間早於候選 commit 的檢查，或 `freeze_note` 欄）

#### Promotion Record

尚未 promotion；交由 plan 擁有者評估。

#### Required Linked Updates

- [x] `feedback/history/probability-calibration/common/README.md`
- [x] `feedback/history/probability-calibration/README.md`（domain 已列）
- [ ] `workflow/probability-calibration/validators`（契約 commit 時間早於候選 commit 的檢查，或 `freeze_note` 欄）（待 plan 擁有者）

#### Transfer Contract

- Inputs: 契約與候選的 commit 順序
- Mechanism: 探測讓目標隱性受結果影響
- Decision: 先 commit 契約；順序打破時降級並標註
- Verification: 時間比較
- Counterexample: 沒有驗收契約的純探索
- Transfer case:  預先註冊（pre-registration）的實驗、模型評估集的凍結、基準測試的目標設定

#### Intelligence Review

- Decision: deferred
- Reason: 單一 consumer（N=1）；承接位置由 plan 擁有者決定
- Target: none
- Revisit: plan Phase 3 或第二個 consumer

#### Abstraction Check

- Swap-project test: PASS — 任何需要事後驗收的預先註冊式流程都適用：凍結以 commit 順序為證
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
