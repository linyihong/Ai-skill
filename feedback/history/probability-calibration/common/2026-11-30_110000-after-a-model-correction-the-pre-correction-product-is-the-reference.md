> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-11-30 - After a model correction, re-fit to the pre-correction product with a paired baseline, and size the gate to the shift

Status: candidate

#### Reuse Evidence

N=1：同一 consumer 的第四次完整校準（2026-11-30）；尚無獨立 consumer 重用證據。

#### One-line Summary

模型被修正（引擎規則改對）而參數是在舊規則下配的時，不必重新量測參照：以修正前的產品為參照、用同種子成對量測確認位移，再在原範圍內重配；同時要檢查驗收閘門的雜訊是否小於這個位移。

#### Human Explanation

修正讓總報酬上升 1.84 點。原本的官方擬合仍然有效，因此目標是回到修正前的狀態，不是新的擬合。成對量測（同種子、兩個版本）把位移與雜訊分開。但回歸閘門只跑 2 萬手，標準誤 0.040，根本看不出 1 點的位移；若只靠閘門，這次回歸會被當成雜訊。另外，驗證者的種子清單在報告抵達時沒有被抄進紀錄，事後無法補。

#### Trigger

- 引擎或規則修正後，既有校準的指標移動
- 回歸閘門的標準誤大於要偵測的位移
- 驗證者回報裡有自選種子

#### Evidence

- Tool: 同種子成對量測修正前後；閘門 pin 的標準誤對比位移
- Sanitized excerpt: 位移 +1.84 點；閘門標準誤 0.040；以停點交換重配後回到修正前水準
- Evidence path: `<PROJECT_ROOT>/docs/` 的校準紀錄與缺口登錄

#### Generalized Lesson

1. 先確認修正本身正確（對外部資料核對），再把目標定為「回到已校準的狀態」。
2. 用同種子成對量測得到位移；參照是修正前的產品，不是新的外部樣本。
3. 重配只用小幅、粒度細的調整；粗調（整塊移除）先估單位影響再選。
4. 比較閘門標準誤與位移；閘門看不出的位移，用大樣本量測檢查，並在缺口登錄寫明。
5. 驗證者回報抵達時，立刻把它自選的種子抄進紀錄。

#### Agent Action

- 先做：先做成對基線量測，再決定調整粒度。
- 不要做：不要做：把低樣本閘門通過當成位移已修復的證據。

#### Goal / Action / Validation

- Goal: 修正後的指標回到先前已驗證的水準，且證據足以偵測該位移。
- Action: 成對基線、細粒度重配、大樣本驗證、種子即時入檔。
- Validation or reference source: 驗證者自選種子的量測對修正前參照。

#### Applies When

- 參數是在舊模型下擬合、模型之後被修正的校準流程

#### Does Not Apply When

- 修正本身尚未被外部資料證實
- 首次擬合

#### Validation

紀錄含成對基線、閘門標準誤與位移的比較，以及驗證者種子清單。

#### Promotion Target

- `workflow/probability-calibration/validators`（紀錄需含驗證者種子清單）

#### Promotion Record

尚未 promotion；交由 plan 擁有者評估。

#### Required Linked Updates

- [x] `feedback/history/probability-calibration/common/README.md`
- [x] `feedback/history/probability-calibration/README.md`（domain 已列）
- [ ] `workflow/probability-calibration/validators`（驗證者種子清單檢查）（待 plan 擁有者）

#### Transfer Contract

- Inputs: 修正前後同種子的量測、閘門標準誤
- Mechanism: 舊模型下的擬合在新模型下偏移；低樣本閘門吞掉位移
- Decision: 以修正前產品為參照，成對量測，細粒度重配
- Verification: 驗證者自選種子的大樣本量測
- Counterexample: 修正本身有疑義、或首次擬合
- Transfer case: 模擬器規則修正後的重新校準、特徵管線更新後的模型門檻重設、感測器韌體更新後的校正曲線重配

#### Intelligence Review

- Decision: deferred
- Reason: 單一 consumer（N=1）；承接位置由 plan 擁有者決定
- Target: none
- Revisit: plan Phase 3 或第二個 consumer

#### Abstraction Check

- Swap-project test: PASS — 任何在舊模型下擬合、之後模型被修正的校準都適用
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
