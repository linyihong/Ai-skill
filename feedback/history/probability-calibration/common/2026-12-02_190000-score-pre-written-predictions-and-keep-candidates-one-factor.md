> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-02 - Write a prediction before each candidate run, score the failures, and keep each candidate to one factor

Status: candidate

#### Reuse Evidence

N=1：同一 consumer 的第七次完整校準（2026-12-04）；尚無獨立 consumer 重用證據。

#### One-line Summary

調參候選若同時改好幾件事，或事前沒寫下預期，結果就無法說明是哪個槓桿做的；先寫預測、每個候選盡量只動一個因子、被證偽的預測照實記錄，才能把「水位槓桿」和「形狀槓桿」分開，並在預算內找到可行解。

#### Human Explanation

一個分布要同時對上平均與多個分位數時，槓桿分兩類：移動整體水位的（數量、位置），與改變形狀的（同類元素連在一起的長度）。第一輪假設「某個元素密度決定尾端」，單獨測一個候選就被推翻；第二輪預期「增加數量讓各分位等比上升」，實際中位數漲得比尾端多；之後兩個預期（位置偏重會改形狀、連段拉長會再壓低中位數）也都落空，其中一個還在連段長到某個值後反向。因為事前寫下預測、每個候選只動一個因子，這些落空都能直接讀成「這個槓桿是水位／形狀／已飽和」，九個候選就收斂。唯一一次一次動了兩件事的候選（基底調整時順帶改了另一組元素的組成，因為隨機流被共用），之後就無法分辨是哪一件造成差異，只能在紀錄寫成混淆。

#### Trigger

- 目標是同時對上平均與多個分位數（水位加形狀）
- 候選數量有預算上限，每個候選都要能說明學到什麼
- 產生候選的腳本共用同一個隨機流，多個編輯之間會互相影響

#### Evidence

- Tool: 同種子多候選量測；每個候選的組成檢查（各符號數量與最長連段）；契約中的假說與預測
- Sanitized excerpt: 候選一加密度尾端不動（推翻）；候選二加數量中位數 +48%、尾端 +26%（推翻「等比」）；候選三同數量改成連段，p99 +10%、p50 下降；連段 6 反而抬高 p50（推翻）；九個候選收斂
- Evidence path: `<PROJECT_ROOT>/docs/` 的校準紀錄（experiment ledger 與 hypotheses_scored）

#### Generalized Lesson

1. 每個候選跑之前先寫下預測（哪個指標往哪個方向、約多少），寫進契約修訂或紀錄；預測與結果並列。
2. 被證偽的預測不刪、不改寫，標「證偽」並寫出由此得到的槓桿性質（水位、形狀、飽和點）。
3. 每個候選只改一個因子；必須同時改多個時，在紀錄寫明並標示混淆，而不是把差異歸給其中一個。
4. 產生候選的腳本對每個編輯使用獨立種子，並在量測前檢查組成（各類數量與最長連段），避免共用隨機流造成未預期的組成差異。
5. 對形狀槓桿找飽和點：連續增加強度，直到指標反向，再退回飽和點以內。

#### Agent Action

- 先做：跑候選前把預測寫下來；跑完先對照預測，再看是否通過閘門。
- 不要做：不要做：一次改多個因子又不標混淆、事後改寫預測讓它看起來成立。

#### Goal / Action / Validation

- Goal: 在預算內收斂，並讓每個候選都留下可轉移的槓桿知識。
- Action: 事前預測、單因子候選、組成檢查、證偽照記。
- Validation or reference source: 紀錄中每個候選有預測欄與結果欄；混淆候選有明確標示。

#### Transfer Contract

- Inputs: 契約假說、候選的組成報告、每個候選的量測結果
- Mechanism: 沒有事前預測就無法證偽；多因子候選與共用隨機流讓差異無法歸因
- Decision: 預測先寫、候選單因子、失敗預測保留並轉成槓桿性質
- Verification: 紀錄的候選表每列有 prediction 與 reading；混淆候選有 confound 說明
- Counterexample: 只有一個旋鈕、單調且量測便宜時，逐點掃描即可，不需要預測
- Transfer case: 調整排序模型的多個權重以對上點擊率與停留分布、調整快取過期策略的多個參數、調整影像壓縮的多個參數對上位元率與畫質分布

#### Intelligence Review

- Decision: deferred
- Reason: 單一 consumer（N=1）；承接位置由 plan 擁有者決定
- Target: none
- Revisit: plan Phase 3 或第二個 consumer

#### Abstraction Check

- Swap-project test: PASS — 任何多參數對多個分布指標的調參都適用
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS

#### Applies When

- 對多個分位數或形狀指標調參，且候選有預算

#### Does Not Apply When

- 單一旋鈕、單調、量測便宜

#### Validation

紀錄的候選表含預測與結果；混淆候選已標示。

#### Promotion Target

- `workflow/probability-calibration/validators`（候選表需含 prediction 欄）

#### Promotion Record

尚未 promotion；交由 plan 擁有者評估。

#### Required Linked Updates

- [x] `feedback/history/probability-calibration/common/README.md`
- [x] `feedback/history/probability-calibration/README.md`（domain 已列）
- [ ] `workflow/probability-calibration/validators`（候選表 prediction 欄）（待 plan 擁有者）
