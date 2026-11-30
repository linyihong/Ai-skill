> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-11-30 - When the reference comes from a few clusters, the effective sample is the cluster count

Status: candidate

#### Reuse Evidence

N=1：同一 consumer 的第三次完整校準（2026-11-30）；尚無獨立 consumer 重用證據。

#### One-line Summary

參照樣本若來自少數個體（帳號、機台、使用者），手層級標準誤假設每筆獨立，會低估個體間的差異；個體少於 3 時個體間的不確定度根本估不出來，只能標「參考」。

#### Human Explanation

四個對象的穩態樣本只來自 1–4 個帳號。手層級標準誤（sd÷√n）用 2,583 到 16,089 筆算出 0.025–0.042；把各帳號均值拿出來看，其中一個對象的帳號間標準誤是 0.060（手層級的 2.4 倍），另一個對象的兩個帳號命中率差了 2.8 個百分點（約 2.8 倍手層級誤差），單一帳號的對象則無法估計。若照手層級 3×SE 判斷，真的在範圍內的差異會被誤標成偏差。

#### Trigger

- 參照樣本的個體數遠少於筆數（個體數 < 5）
- 同一個體的筆數占大宗
- 個體之間的均值或命中率差異明顯大於手層級誤差

#### Evidence

- Tool: 每個個體的筆數、均值、命中率，與個體間標準誤（個體均值的標準差÷√個體數；至少 3 個個體各 ≥ 500 筆才算）
- Sanitized excerpt: 個體數 1／2／2／3（有量的）；手層級 SE 0.025–0.042；個體間 SE 0.060（3 個個體）
- Evidence path: `<PROJECT_ROOT>/docs/` 的研究文件（四個櫃的標準誤說明一節）

#### Generalized Lesson

1. 標準誤欄註明單位：手層級還是個體層級。
2. 個體數 < 3：不給標準誤，只標「參考」，不當規範目標。
3. 個體數 ≥ 3：取 max(手層級 SE, 個體間 SE) 當門檻的 SE。
4. 門檻加絕對下限，因為個體間差異不隨筆數縮小。

#### Agent Action

- 先做：先做：回頭給既有的比較加註標準誤的層級與個體數。
- 不要做：不要做：用幾萬筆當獨立樣本算標準誤，再據此宣稱「差異顯著」或「已對上」。

#### Goal / Action / Validation

- Goal: 比較的不確定度反映真正獨立的單位。
- Action: 每個參照值附個體數與標準誤層級。
- Validation or reference source: 個體間 SE 與手層級 SE 並列。

#### Applies When

- 參照來自少數個體且個體之間有已知差異

#### Does Not Apply When

- 個體彼此可交換且數量很大

#### Validation

增加個體後，個體間 SE 收斂到可估計的範圍。

#### Promotion Target

- `workflow/probability-calibration/contracts/calibration-contract.yaml`（estimator `mean_standard_error` 加 `cluster_unit`；個體少於 3 時 `se: unavailable`）

#### Promotion Record

尚未 promotion；交由 plan 擁有者評估。

#### Required Linked Updates

- [x] `feedback/history/probability-calibration/common/README.md`
- [x] `feedback/history/probability-calibration/README.md`（domain 已列）
- [ ] `workflow/probability-calibration/contracts/calibration-contract.yaml`（estimator `mean_standard_error` 加 `cluster_unit`；個體少於 3 時 `se: unavailable`）（待 plan 擁有者）

#### Transfer Contract

- Inputs: 每個個體的筆數與統計量
- Mechanism: 個體效應使筆與筆相依
- Decision: 不給 SE 或改用個體層級 SE
- Verification: 增加個體後重算
- Counterexample: 每筆來自不同個體（無重複量測）
- Transfer case:  多病患重複量測、多使用者行為日誌、少數機台的長期監測

#### Intelligence Review

- Decision: deferred
- Reason: 單一 consumer（N=1）；承接位置由 plan 擁有者決定
- Target: none
- Revisit: plan Phase 3 或第二個 consumer

#### Abstraction Check

- Swap-project test: PASS — 任何重複量測或少數個體貢獻大量筆數的樣本都適用：有效樣本是個體數
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
