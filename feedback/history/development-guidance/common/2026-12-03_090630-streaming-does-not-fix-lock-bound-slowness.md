> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的大資料處理規範與效能盤點文件。

### 2026-12-03 - 改成非同步或串流救不了卡在鎖上的慢；介面收串流不代表實作有串流

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。單一專案內一次正式環境卡死的處理討論，加上匯出模組的盤點。

#### One-line Summary

請求卡很久時，直覺是「改成串流」「改成事件匯流排／背景工作」；但如果慢是因為持鎖期間做了大量讀取或重複計算，換傳輸方式不會讓鎖變短，反而可能讓鎖持有更久。另外，介面簽章用非同步串流型別，實作卻先整份讀進記憶體再處理時，看起來是串流、實際不是。

#### Human Explanation

1. 「回應很慢」有三種不同的根因：傳得多（資料量）、算得多（重複計算）、等得久（鎖或外部系統）。串流只處理第一種的記憶體與首位元組延遲。
2. 持鎖期間做的事才是瓶頸時，把結果改成串流送出，等於在前端慢慢收的同時一直持鎖。
3. 事件匯流排或背景工作能讓 API 早點回應，但總工作量和鎖競爭不變；如果是使用者在等結果，問題只是換地方。它解決的是「請求逾時與重送」，不是「工作太慢」。
4. 串流要三段都成立：資料庫邊讀邊給、處理器邊收邊寫、直接寫到輸出。任一段先收集成清單或寫進記憶體緩衝，整條就退化成一次性載入。介面型別只保證第一段「可以」串流。

#### Trigger

- 有人提議用串流、非同步列舉、事件匯流排或背景工作來解決「請求很慢」。
- 審查一個宣稱串流的匯出、報表或匯入功能。

#### Evidence

- Tool: 正式環境盤點（慢的位置是持鎖期間的重複整單計算與 JOIN 放大）；匯出模組的程式碼審查（介面收串流型別、實作在記憶體建整本活頁簿、呼叫端先讀成清單）。
- Sanitized excerpt: 卡死的根因是鎖範圍、逐筆查詢與 JOIN 放大，三者都在原工具內修好；十多個匯出端點都是「介面串流、實作整份」，目前未造成正式問題，改寫待量測最大匯出筆數後再決定。
- Evidence path: `<PROJECT_ROOT>/docs/backend/large-data-handling.md` §4、§6、§7。

#### Generalized Lesson

1. **先分類慢的根因（傳得多／算得多／等得久），再選工具**：串流對應傳得多；去重計算對應算得多；縮小鎖範圍對應等得久。
2. **不要在持鎖或交易內串流給慢的消費者**；要串流就在交易外用唯讀查詢。
3. **背景工作／事件化是處理「逾時與重送」的架構決定**，要另外搭配冪等與進度查詢；不要當成效能修正。
4. **驗證串流要檢查三段**：讀取端不先收集、處理器支援增量寫、輸出不經完整記憶體緩衝；最直接的證據是記憶體峰值不隨筆數線性成長。

#### Agent Action

- 聽到「改串流／改事件就會快」時，先問慢在哪一段，並要求量測（查詢次數、鎖等待、傳輸量）。
- 審查串流功能時，追到最底層的寫入器，確認沒有任何一段把資料整份收集。
- 長命令先做冪等與「逾時後查狀態」，再考慮背景工作。

#### Goal / Action / Validation

- Goal: 用對應根因的工具修效能，不用傳輸方式掩蓋鎖或計算問題。
- Action: 先分類根因；串流功能逐段檢查；長命令先冪等。
- Validation or reference source: 修正後量測鎖持有時間與查詢次數下降；串流功能的記憶體峰值不隨筆數成長。

#### Applies When

- 討論請求慢、逾時或卡死的修正方向。
- 實作或審查匯出、報表、大量掃描。

#### Does Not Apply When

- 已確認瓶頸是傳輸量或記憶體（例如百萬列匯出），且讀取不在鎖或交易內；此時串流就是正確答案。
- 工作本質上是長時間的離線計算，使用者不需要同步結果；此時背景工作是正確的架構。

#### Validation

對串流功能用不同筆數各跑一次，比較記憶體峰值；對鎖相關的慢，量測鎖持有時間在修正前後的變化。

#### Promotion Target

- `analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md`

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- 已在 `analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md` 新增「資料存取放大」一節並反向連結本條。
- 已更新 `feedback/history/development-guidance/common/README.md` 索引列。
- 依 reusable-guidance-boundary 檢查：寫入器類別名稱與端點數量留在專案文件。

#### Transfer Contract

- Inputs: 請求慢或逾時，提議以串流、非同步或事件化修正；或宣稱串流的資料輸出功能。
- Mechanism: 傳輸方式只影響記憶體與首位元組延遲，不影響持鎖期間的工作量；任一段整份收集即失去串流性質。
- Decision: 根因是傳輸量且不在交易內 → 串流；根因是重複計算 → 去重；根因是鎖 → 縮小鎖範圍；使用者等不到同步結果 → 背景工作加冪等與進度查詢。
- Verification: 量測查詢次數、鎖持有時間與記憶體峰值隨資料量的變化。
- Counterexample: 不在交易內的大量唯讀匯出，串流就是正確修正。
- Transfer case: 任何以 async iterator／reactive stream／generator 宣稱「不佔記憶體」的匯出 API，都可用「記憶體峰值是否隨筆數成長」驗證。

#### Intelligence Review

- Decision: method-only
- Reason: 增量是效能修正的根因分類與串流驗證方法，補進既有效能缺陷解剖；不足以單獨成為 atom。
- Target: analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md

#### Abstraction Check

- Swap-project test: PASS — 任何討論以串流或事件化修效能的系統都適用。
- Project evidence kept in: `<PROJECT_ROOT>/docs/backend/large-data-handling.md`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
