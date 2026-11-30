> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-11-30 - A reference record set filtered by its outcome is not a sample of that outcome

Status: candidate

#### Reuse Evidence

N=1：同一 consumer 的第三次完整校準（2026-11-30）；尚無獨立 consumer 重用證據。

#### One-line Summary

參照記錄若只收「滿足某結果條件」的事件（例如只收有派彩的步驟），它的比率、均值與長度都是被選過的；無偏的樣本要從沒有被該條件過濾的管道取（例如每個結算都附帶的最後一步）。

#### Human Explanation

前兩輪校準把逐步記錄當成步驟樣本：每一步都有派彩、剩餘步數連續但常常不到底，於是推出「每步 100% 有結果」「步數 1–9 可變」，並把產品調成可變步數、高命中。第三輪發現這份記錄是被過濾的：只收有派彩且連續的步驟。另一條管道（每個結算附帶的最後一步）沒有過濾，其中 44% 沒有派彩；全部 312 個結算的狀態欄也直接寫出固定步數。前兩輪的整場均值湊得上，但機制是錯的（步數少、命中高，用來補回整場）。

#### Trigger

- 參照記錄的 100% 命中、連續序列、或「每筆都有結果」這類過於整齊的比率
- 記錄數遠少於其對應的整體事件數
- 另一條管道（結算、日誌尾端）對同一事件有無過濾的版本

#### Evidence

- Tool: 檢查記錄的命中比率、序列連續性與記錄數相對整體事件數（唯讀聚合）
- Sanitized excerpt: 逐步記錄 165 步命中 100%；每結算附帶的最後一步 331 筆命中 55.9%；312 個結算的狀態欄一致顯示固定步數
- Evidence path: `<PROJECT_ROOT>/docs/` 的校準契約與紀錄；查詢腳本留在 consumer 並已刪除

#### Generalized Lesson

1. 參照記錄在使用前先問：它是依什麼條件被收進來的？條件與要量的結果有關嗎？
2. 比率恰好 100%（或 0%）時，先當作過濾證據，不當作機制事實。
3. 找另一條沒有該條件過濾的管道交叉檢查；兩者不一致時，以無偏管道為準並記錄原因。
4. 把已發表的舊結論標為更正，不只在新文件裡改寫。

#### Agent Action

- 先做：先做：列出每份參照記錄的收錄條件，交叉檢查無偏管道，並在契約參照欄寫 `selection_filter`。
- 不要做：不要做：因整場均值對得上，就接受機制（步數、命中）也對；整場是多個因素的乘積，可以由錯誤的組合湊出。

#### Goal / Action / Validation

- Goal: 參照代表要校準的那個機制，而不只是它的一個合計。
- Action: 列收錄條件、交叉檢查、更正舊結論。
- Validation or reference source: 無偏管道的比率與過濾記錄的比率並列表。

#### Applies When

- 參照記錄來自抓取、日誌、回報等有取捨的管道

#### Does Not Apply When

- 記錄由受控實驗完整產生

#### Validation

以另一批記錄重算無偏管道的比率，與原值一致；過濾記錄的比率仍明顯偏離。

#### Promotion Target

- `workflow/probability-calibration/contracts/calibration-contract.yaml`（診斷 b：增加記錄收錄條件檢查與 `selection_filter` 欄）

#### Promotion Record

尚未 promotion；交由 plan 擁有者評估。

#### Required Linked Updates

- [x] `feedback/history/probability-calibration/common/README.md`
- [x] `feedback/history/probability-calibration/README.md`（domain 已列）
- [ ] `workflow/probability-calibration/contracts/calibration-contract.yaml`（診斷 b：增加記錄收錄條件檢查與 `selection_filter` 欄）（待 plan 擁有者）

#### Transfer Contract

- Inputs: 參照記錄與其收錄條件
- Mechanism: 收錄條件與結果相關，使比率與長度偏移
- Decision: 改用無偏管道並更正舊結論
- Verification: 無偏管道比率與新契約目標對照
- Counterexample: 收錄條件與結果無關（隨機抽樣）
- Transfer case:  客服工單抽樣（只收被升級的）、故障日誌（只記錄失敗）、A/B 中被留存者的行為

#### Intelligence Review

- Decision: deferred
- Reason: 單一 consumer（N=1）；承接位置由 plan 擁有者決定
- Target: none
- Revisit: plan Phase 3 或第二個 consumer

#### Abstraction Check

- Swap-project test: PASS — 任何由取捨過的管道收來的記錄（日誌、回報、抽樣）都適用：先問收錄條件是否與結果有關
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
