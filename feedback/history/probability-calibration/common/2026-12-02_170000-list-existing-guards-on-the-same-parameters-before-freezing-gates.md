> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-02 - List the existing guards that touch the same parameters before freezing the contract gates

Status: candidate

#### Reuse Evidence

N=2（同一 consumer）：第六次完整校準（2026-12-02）漏列既有的結構比例守門；下一個校準（另一個櫃、自由旋轉系列的開局率與整場 payout，2026-12-04）又漏列「系列尚未對官方的債務清單」測試，採用時才發現（契約的守門清單是搜尋讀取 pack 的測試而得，沒有搜尋讀取「同一個系列鍵」的登記表）。仍無獨立 consumer 重用證據。

#### One-line Summary

契約的閘門若只從目標指標列出，會漏掉專案裡已經釘住同一組參數的測試與 pin；獨立驗證者依契約放行後，才在模組測試被擋下，預算與驗證都白花。

#### Human Explanation

調參的是一組條帶，專案裡早有一個測試限制「條帶上某種結構的比例」，並且官方資料也能算出同一個比例。契約只列了分位數、平均與組成，驗證者全過、建議採用；實際採用時模組測試失敗。比例量出來後才發現，讓目標指標進區間的槓桿，剛好把這個比例推到官方值之上十個百分點：這不是測試太嚴，而是兩個目標互相牽制，應該在調參前就看見，並且在預算內探測它。

#### Trigger

- 調的參數（條帶、權重）同時被專案裡其他測試或 pin 約束
- 目標指標的最有效槓桿是「改結構」（排列、連段、堆疊），而不是改數量
- 驗證者全過，但還沒有跑過動到該參數的所有既有測試

#### Evidence

- Tool: 模組測試；條帶結構比例的解析計算；官方結尾盤面的比例
- Sanitized excerpt: 比例 官方 33.0%（SE 0.6）、基準 35.6%、候選 43.1%、測試上限 40%；候選使目標分位數全進區間
- Evidence path: `<PROJECT_ROOT>/docs/` 的校準紀錄（record-fs-quantiles）與缺口登錄

#### Generalized Lesson

1. 凍結契約前，先搜尋專案中所有讀取或釘住同一組參數的測試與 pin，把它們的約束寫進閘門表（含容許範圍與官方對應值）。
2. 結構性槓桿（改排列、不改數量）要量它對每個結構比例的影響，並與官方比例比較；只用總值與分位數比對看不到它。
3. 驗證者的任務清單要包含「跑動到這組參數的既有測試」，且在放行前執行，不是採用時才跑。
4. 搜尋時除了讀取參數檔的測試，也要搜尋以「該指標的鍵」登記狀態的清單（債務清單、已校準清單）；校準完成的動作之一就是把該鍵從債務清單搬到已校準清單。
5. 目標指標與結構比例互相牽制時，不放寬守門；把兩個偏差並列成取捨交給決定者，並記錄可重現的候選與需要放寬的量。
6. 發現漏列的閘門後，修訂契約並如實記錄「在看到結果之後才補」，不要把該候選記成通過。

#### Agent Action

- 先做：契約草稿完成後，列出所有碰同一參數的既有測試，逐條對應到閘門。
- 不要做：不要做：只依目標指標列閘門，採用時才發現既有守門失敗。

#### Goal / Action / Validation

- Goal: 校準結果能直接進產品，不被既有守門擋下。
- Action: 搜尋既有守門、量結構比例、驗證前跑既有測試、取捨交決定者。
- Validation or reference source: 既有測試通過，或取捨紀錄已交決定者。

#### Transfer Contract

- Inputs: 專案內所有讀取或釘住同一組參數的測試與 pin、參照資料算出的同一結構比例
- Mechanism: 契約從目標指標導出閘門，與同一參數互相牽制的既有守門不在清單內，驗證者因此看不到衝突
- Decision: 凍結契約前先列出既有守門並對應到閘門，衝突時不放寬守門、把取捨交決定者
- Verification: 驗證者放行前跑過動到該參數的既有測試，且閘門表逐條對應
- Counterexample: 參數沒有其他守門，或槓桿只改數量、不改結構
- Transfer case: 調整推薦排序權重時有既有的分布單元測試、調整限流參數時有既有的容量 pin、調整編碼器參數時有既有的位元率上限檢查

#### Intelligence Review

- Decision: deferred
- Reason: 單一 consumer（N=1）；承接位置由 plan 擁有者決定
- Target: none
- Revisit: plan Phase 3 或第二個 consumer

#### Abstraction Check

- Swap-project test: PASS — 任何校準參數同時被專案內既有測試或 pin 約束的情境都適用
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS

#### Applies When

- 校準的參數與專案中既有的測試或 pin 重疊

#### Does Not Apply When

- 參數沒有其他守門，且槓桿只改數量不改結構

#### Validation

契約的閘門表可對應到每個既有守門；驗證者報告含既有測試的執行結果。

#### Promotion Target

- `workflow/probability-calibration/validators`（契約需列既有守門）

#### Promotion Record

尚未 promotion；交由 plan 擁有者評估。

#### Required Linked Updates

- [x] `feedback/history/probability-calibration/common/README.md`
- [x] `feedback/history/probability-calibration/README.md`（domain 已列）
- [ ] `workflow/probability-calibration/validators`（既有守門檢查）（待 plan 擁有者）
