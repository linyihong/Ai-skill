> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-11-30 - Let the verifier draw the holdout seeds, bind each metric to one measurement path, and split independence by side

Status: candidate

#### Reuse Evidence

N=1；尚無獨立重用證據。

#### One-line Summary

補一份遲到的獨立驗證時，產品側 holdout 可以便宜做到：契約與候選先 commit，再讓 fresh-context 驗證者自己抽種子、自己跑。但這只讓「產品側的 data」獨立；參照側仍是舊樣本，要拆成另一個缺口，且契約要把每個指標綁在單一量測路徑上。

#### Human Explanation

執行者即使不用 holdout 調參，只要自己挑種子，就知道它們是什麼。讓驗證者用系統亂數自己抽、並對照「已用種子清單」排除，執行者就從頭到尾沒看過，成本只是一段指令。

這次驗證者也指出契約的漏洞：命中率在定義裡是「底局賠付大於零的比例」，指令卻叫它讀另一支探針的欄位，兩條路徑差約 0.0004。差距在採樣誤差內，但契約沒有規定用哪一條，下次可能剛好跨過門檻。

最後，產品側 holdout 通過很容易被讀成「已校準」。事實是參照值（官方樣本與它的信賴區間）仍然是 training 同源，所以通過只證明產品穩定落在區間內，不證明區間對沒見過的官方樣本成立。這兩件事要分成兩個缺口，不要塞在同一個狀態裡。

#### Trigger

- 校準已經調完，才被要求補獨立驗證與 holdout
- 契約的容差是由參照樣本自己的不確定區間導出的

#### Evidence

- Tool: 契約凍結 commit → fresh-context 子代理 → 六個自抽種子各 100 萬局
- Sanitized excerpt: 驗證者在跑任何 100 萬局之前記下種子產生時間；總 RTP、命中率、開局率、FS 整場均值與三個形狀指標都落在契約區間內；交叉核對用另一條路徑算出的命中率差 0.8 個二項標準誤；形狀指標的獨立重寫沒有完成
- Evidence path: `<PROJECT_ROOT>` 的校準紀錄（G2／G6 補齊段落）

#### Generalized Lesson

1. 契約與候選（含檔案雜湊）先 commit，再派驗證者；讓驗證者自己產生 holdout 種子並記錄時間與方法，執行者不挑、不看。
2. 契約裡每個指標寫明「由哪支程式或哪個欄位產生」。同一指標有兩條路徑時，契約必須指定一條，另一條只當交叉核對。
3. 獨立性分側記錄：產品側 data 獨立、參照側 data 獨立是兩件事；參照側缺少時另開缺口，狀態不要寫成 calibrated。
4. 量測獨立性要分指標說：哪些指標被獨立重寫、哪些只是用執行者的探針。沒完成就寫沒完成。
5. 由參照自身區間導出的容差仍屬 provisional，要標出是誰擬的、誰還沒確認；使用者之後改門檻就是契約變更。

#### Agent Action

- 先做：commit 契約與雜湊 → 派驗證者並要求它自抽種子 → 紀錄獨立性分側分指標 → 把未達成的獨立性開成缺口。
- 不要做：由執行者挑 holdout 種子；讓同一指標有兩條未綁定的量測路徑；把產品側通過寫成整體校準完成。

#### Goal / Action / Validation

- Goal: 以低成本取得可信的產品側獨立驗證，並如實呈現還缺什麼。
- Action: 凍結 → 獨立驗證 → 分側分指標記錄 → 開缺口。
- Validation or reference source: 驗證者的種子紀錄時間早於量測；紀錄裡獨立性表與缺口一致。

#### Applies When

- 校準已完成，之後才補獨立驗證
- 參照資料取得成本高，不能同步做新樣本

#### Does Not Apply When

- 契約與 holdout 在調參之前就已建立（這時照原流程即可）
- 驗證本身需要的是結構論證核對，而不是候選量測

#### Validation

驗證者記錄的種子產生時間早於任何 100 萬局量測；契約 commit 早於派驗證者；紀錄的獨立性表與缺口清單一致（產品側 resolved、參照側與形狀指標獨立量測各開一個 open 缺口）。

#### Promotion Target

- `workflow/probability-calibration/contracts/verification.yaml`（可選欄位：holdout 種子由驗證者產生；每個指標的 `measurement_path` 必填）

#### Promotion Record

尚未 promotion；交由 plan 擁有者評估。

#### Required Linked Updates

- [x] `feedback/history/probability-calibration/common/README.md`
- [x] `feedback/history/probability-calibration/README.md`（domain 已列）
- [ ] `workflow/probability-calibration/contracts/verification.yaml` 與 `calibration-contract.yaml`（`measurement_path` 欄；待 plan 擁有者）

#### Transfer Contract

- Inputs: 凍結的契約與候選、驗證者產生的種子、各指標的量測路徑
- Mechanism: 執行者知道種子或同一指標有多條路徑，會讓驗收隱性受執行者影響
- Decision: 驗證者自抽種子；指標綁單一路徑；獨立性分側分指標記錄
- Verification: 種子產生時間早於量測；契約每個指標有單一路徑
- Counterexample: 驗證者無法執行量測、或種子由外部抽籤服務提供時，不需要驗證者自抽
- Transfer case: 機器學習評估集的盲測、預先註冊的實驗、A/B 測試的隨機分組由第三方產生

#### Intelligence Review

- Decision: deferred
- Reason: 單一 consumer（N=1）；承接位置由 plan 擁有者決定
- Target: none
- Revisit: plan Phase 3 或第二個 consumer

#### Abstraction Check

- Swap-project test: PASS — 任何需要事後獨立驗收的量測型流程都適用：隨機種子由驗證者產生、指標綁單一路徑
- Project evidence kept in: `<PROJECT_ROOT>/analysis/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
