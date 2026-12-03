> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的 commit、測試與快取規範文件。

### 2026-12-03 - 以版本號作廢的快取，正確性取決於「每一個寫入者都會加版本號」

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。單一專案內一個跨交易快照快取；稽核時找到兩個不加版本號的寫入者。

#### One-line Summary

「快取上記錄版本號，讀時比對主表版本號，不同就重算」只有在**所有改到相關資料的寫入路徑都會加版本號**時才正確。版本號若是手動維護（不是資料庫自動遞增），任何一個忘記加的寫入者、或繞過 ORM 的手寫 SQL，都會讓快取靜默地回舊值。

#### Human Explanation

1. 版本號作廢看起來很安全：寫的人只看到「版本變了就重算」，沒看到「誰負責讓版本變」。
2. 手動版本號（例如樂觀鎖的 concurrency token）只在 ORM 追蹤實體並由程式碼主動遞增時才會變；手寫 SQL、批次更新、另一個服務直接寫表都不會。
3. 快取讀的資料常常比「主表這一列」更廣：還依賴子表、旗標表、外部系統資料。這些來源的變動完全不會反映在主表版本號上。
4. 所以需要兩道保險：逐一列出寫入者並確認它們會加版本號；對沒有版本號的外部輸入，用存活時間設定「最多晚多久」。

#### Trigger

- 新增或審查一個「比對版本號決定是否重用」的快取。
- 快取的值是從多個表或外部輸入算出來的，但只比對其中一個表的版本號。
- 專案中有繞過 ORM 的手寫 SQL 會改同一張表。

#### Evidence

- Tool: 對快取所依賴的欄位做全 repo 寫入點搜尋，逐一追呼叫端是否在同一交易內已加版本號；整合測試分別改版本號、改第二個修訂號、讓時間超過存活時間，斷言快取會重算。
- Sanitized excerpt: 找到兩個寫入大 JSON 欄位但本身不加版本號的路徑；追呼叫端後確認它們都在同一把鎖、同一交易內，且之前已有別的步驟加過版本號，所以不會讓快取看到中間狀態——結論寫進程式註解，並規定新的寫入者必須加版本號。
- Evidence path: `<PROJECT_ROOT>/docs/backend/query-caching.md` §2、快取實作的 remarks 註解。

#### Generalized Lesson

1. **版本號快取要附一份「寫入者清單」**：列出所有會改到快取來源的寫入路徑，以及每條路徑在哪裡加版本號；清單寫在快取旁的註解或規範文件。
2. **沒有版本號的來源一律設存活時間**，並明寫「最多晚多久」是可以接受的。
3. **手寫 SQL 改同一張表時必須自己加版本號**（見同日的 raw SQL 繞過攔截器 lesson）。
4. **測試要涵蓋每一種作廢觸發**：版本號變、每個額外修訂號變、時間到期；只測「第二次命中」等於沒測正確性。
5. 程序內共用的快取（static 字典）要有清除機制，否則不再被讀到的鍵永遠留在記憶體。

#### Agent Action

- 寫或審版本號快取時，先 grep 所有寫入快取來源欄位的地方，逐一回答「它會加版本號嗎」。
- 發現不加版本號的寫入者：先追呼叫端是否已由同交易的其他步驟覆蓋；沒有就補版本號，不要只在快取端加更多比對欄位。
- 不要把「測試通過」當成快取正確的證據，除非測試會改變每一種來源並看到重算。

#### Goal / Action / Validation

- Goal: 快取永遠不會在來源變動後無限期回舊值。
- Action: 列出寫入者並補版本號；外部輸入設存活時間；static 快取加清除。
- Validation or reference source: 每種作廢觸發各一個測試，且在修改前的程式上至少一個會紅。

#### Applies When

- 用版本號、修訂號或 ETag 判斷是否重用快取或快照。
- 版本號由應用程式維護，而不是由資料庫在每次寫入時自動產生。

#### Does Not Apply When

- 版本號由資料庫自動產生（例如每次 UPDATE 都會變的系統欄位），且快取只依賴那一列。
- 快取只在單一交易內使用，而且交易持有阻止所有寫入者的鎖。

#### Validation

逐一改動每個快取來源（版本號、其他修訂號、時間），斷言下一次讀取會重算；再把其中一個寫入者的版本號遞增拿掉，確認測試會紅。

#### Promotion Target

- `analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md`

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- 已在 `analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md` 的「資料存取放大」一節反向連結本條。
- 已在 `intelligence/engineering/anti-patterns/stale-derived-state.md` 新增 `stale_version_stamped_cache` 變體並反向連結本條。
- 已更新 `feedback/history/development-guidance/common/README.md` 索引列。
- 依 reusable-guidance-boundary 檢查：表名、欄位名與模組留在專案文件。

#### Transfer Contract

- Inputs: 以應用程式維護的版本號決定是否重用的快取；快取值依賴多個來源。
- Mechanism: 作廢只在版本號變動時發生；任何不加版本號的寫入或未納入版本號的來源都會讓快取靜默回舊值。
- Decision: 每個寫入者都加版本號 → 可只靠版本號；有未版本化來源 → 必須加存活時間並寫明可接受的延遲；寫入者無法列舉 → 不要用版本號快取。
- Verification: 對每個來源各改一次並斷言重算；移除一個寫入者的版本號遞增時測試要紅。
- Counterexample: 資料庫自動產生的列版本、且快取只依賴該列時，不需要寫入者清單。
- Transfer case: HTTP ETag 快取、前端 query cache 以 updatedAt 作廢、搜尋索引以 version 欄位決定重建，都會遇到「有寫入者沒更新版本」的同一問題。

#### Intelligence Review

- Decision: method-only
- Reason: 增量是效能修正（快取）引入的正確性風險與其檢查方法，補進既有效能缺陷解剖的「資料存取放大」一節；機制上也是 stale derived state 的一個變體，已在該檔加上交叉連結。該 atom 尚未登記於 routing registry，單一專案證據也不足以為它調整路由，因此不選 existing。
- Target: analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md

#### Abstraction Check

- Swap-project test: PASS — 任何以應用程式版本號作廢的快取都適用。
- Project evidence kept in: `<PROJECT_ROOT>/docs/backend/query-caching.md`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
