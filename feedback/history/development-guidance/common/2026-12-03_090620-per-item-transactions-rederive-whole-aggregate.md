> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的 commit、測試與效能盤點文件。

### 2026-12-03 - 逐筆短交易各自重算整張單時是 O(n²)；以交易為鍵的快取在這種流程永遠不會命中

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。單一專案內同一流程連續兩次修正（第一次修成同交易共用，第二次才發現實際是逐筆交易）。

#### One-line Summary

「每一筆明細都做一次整單判斷」在一筆交易內可以用交易範圍的快取解決；但當流程為了縮短鎖而改成「每筆一個短交易」時，以交易 ID 為鍵的快取每次都是新的，整單判斷仍會重算 n 次，總成本仍是 n × 整單大小。

#### Human Explanation

1. 第一次修正時看到的是「同一交易內重複算」，自然用交易範圍快取，單元測試也證明同交易內只算一次。
2. 但實際呼叫端為了不長時間持鎖，把每筆明細拆成自己的短交易（甚至每筆一個新的服務實例）。快取綁在交易或服務實例上，等於沒有快取。
3. 測試只測了「同一交易呼叫多次」，沒有模擬真實呼叫端的交易邊界，所以修正看起來成功、正式環境仍然慢。
4. 正確做法是讓快取的生命週期跨過交易，改用「來源版本號 + 存活時間」判斷是否可重用——這就把問題帶到版本號快取的正確性（見同日 lesson）。

#### Trigger

- 修了「重複計算」之後正式環境沒有變快。
- 呼叫端是逐筆短交易，或每筆都從 DI 解析新的 scope。
- 快取的鍵包含交易 ID、請求 ID 或服務實例本身。

#### Evidence

- Tool: 正式環境逐筆耗時（每筆約數秒，數百筆）；整合測試以 ORM 指令事件數「在同一個呼叫端交易內讀單頭幾次」，並另外測跨交易重用。
- Sanitized excerpt: 第一次修正後每筆仍約 3 秒；改成跨交易共用快照（版本號 + 修訂號 + 2 分鐘存活）後才解決。之後又發現同交易命中前仍多讀一次單頭，修正後同交易 6 次檢查由讀 6 次降為 0 次。
- Evidence path: `<PROJECT_ROOT>/docs/backend/large-data-handling.md` §3、`<PROJECT_ROOT>/plans/` 中本次計畫的 dogfood 紀錄。

#### Generalized Lesson

1. **先找出真實呼叫端的交易與 scope 邊界，再決定快取的生命週期**；不要從被呼叫的方法往外猜。
2. **整單判斷算一次、往下傳**是首選；做不到（例如呼叫端是逐筆排程）才用跨交易快取，而跨交易快取必須有版本號作廢與存活時間。
3. **測試要用和正式環境相同的交易邊界**：逐筆交易就在測試裡逐筆開交易，並數查詢次數。
4. 快取命中後要「記住」到更內層的範圍（例如同交易），否則命中路徑本身仍可能每次多一個查詢。

#### Agent Action

- 修效能問題前先問：呼叫端一筆一個交易嗎？一筆一個 scope 嗎？把答案寫進修正說明。
- 寫「每筆呼叫一次」的測試時，用和正式呼叫端相同的交易邊界。
- 修完用查詢次數斷言證明，而不是只看結果正確。

#### Goal / Action / Validation

- Goal: n 筆處理的整單判斷成本從 n × 整單降為接近 1 × 整單。
- Action: 依真實交易邊界選快取生命週期；跨交易時加版本號作廢與存活時間。
- Validation or reference source: 以真實交易邊界執行 n 筆，斷言整單讀取次數不隨 n 增加。

#### Applies When

- 對每筆明細都要先做一次整單層級的判斷。
- 呼叫端為了縮短鎖而逐筆開交易。

#### Does Not Apply When

- 整單判斷本身很便宜（固定小量查詢），重算不構成瓶頸。
- 每筆處理都可能改變整單判斷的結果，且無法用版本號偵測；此時只能每筆重算，應改縮小整單判斷的範圍。

#### Validation

模擬真實呼叫端（每筆一個交易、一個 scope）跑 n 筆，數整單讀取次數；修改前應約為 n，修改後應為 1（或每次來源變動 1 次）。

#### Promotion Target

- `analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md`

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- 已在 `analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md` 新增「資料存取放大」一節並反向連結本條。
- 已更新 `feedback/history/development-guidance/common/README.md` 索引列。
- 依 reusable-guidance-boundary 檢查：流程名稱與模組留在專案文件。

#### Transfer Contract

- Inputs: 逐筆處理、每筆需要整單判斷、呼叫端以短交易或新 scope 處理每筆。
- Mechanism: 快取生命週期短於呼叫端的重複週期時，每次都是冷快取，成本維持 n × 整單。
- Decision: 能把整單判斷算一次往下傳 → 傳；呼叫端無法改 → 跨交易快取加版本號與存活時間；整單判斷便宜 → 不快取。
- Verification: 以真實交易邊界數整單讀取次數，修改前約 n、修改後約 1。
- Counterexample: 每筆都可能改變整單結果且無法偵測時，快取是錯的。
- Transfer case: Web API 每個請求一個 DbContext、背景工作每則訊息一個 scope、批次每筆一個交易，都會讓「請求範圍快取」失效。

#### Intelligence Review

- Decision: method-only
- Reason: 增量是 N+1 的一個變形（每筆重算整單）與它的測試方法，補進既有效能缺陷解剖即可。
- Target: analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md

#### Abstraction Check

- Swap-project test: PASS — 任何逐筆交易且每筆依賴整單判斷的系統都適用。
- Project evidence kept in: `<PROJECT_ROOT>/docs/backend/large-data-handling.md`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
