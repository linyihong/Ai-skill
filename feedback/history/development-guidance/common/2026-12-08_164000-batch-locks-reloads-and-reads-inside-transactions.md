> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的查詢快取規範與資料存取 gate。

### 2026-12-08 - 持鎖交易內的逐筆上鎖、Reload 與查詢必須批次化並保持鎖序

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。單一專案內試點將持鎖交易的資料庫往返從 22／58／193 次（N=1／5／20）降為固定 20 次，並以 `DB_CALL_IN_LOOP` 靜態檢查收斂全倉 181 筆既有債。

#### One-line Summary

在持有資料庫鎖的交易裡用迴圈逐筆上鎖、逐筆 `ReloadAsync` 或逐筆查詢，會讓鎖持有時間隨筆數線性放大。保持固定鎖序不需要逐筆打資料庫：每類鎖用排序後的批次語句、上鎖後重讀改以 detach `Unchanged` 再一次查詢、逐筆查找改成整批查＋dictionary；刻意每筆一交易則明確標記。

#### Human Explanation

1. 為了防死結，持鎖交易常需要依固定順序鎖住多類資源；但把每一類寫成 `foreach` 逐筆 `FOR UPDATE` 或 `pg_advisory_xact_lock`，會把上鎖成本變成 O(N) 次往返。
2. ORM 的身分解析（identity resolution）會讓已經被追蹤的實體在重新查詢時回傳舊物件，作者因此常在查詢後加迴圈逐筆 `ReloadAsync`，又多出 O(N) 次往返。
3. 上述往返全部發生在持鎖期間，拖慢的不只是單一請求，而是所有等待同一把鎖的並行作業。
4. 單靠文件寫「禁止 N+1」很容易在緊急修 bug 時破防；需要用 ratchet 靜態檢查擋住新增的迴圈內資料庫呼叫，並給刻意每筆一交易的情況留有理由的出口。

#### Trigger

- 持鎖交易內出現 `foreach`／`for`／`while` 逐筆執行 `FOR UPDATE`、advisory lock、`ReloadAsync` 或單筆查詢。
- 為了「確保上鎖順序」或「上鎖後讀到最新值」而寫迴圈打資料庫。
- 程式碼審查或效能排查發現查詢次數隨筆數線性成長。

#### Evidence

- Tool: 以 EF `DbCommandInterceptor` 在真實 PostgreSQL 量測 N=1／5／20 的命令數（修改前 22／58／193 → 修改後固定 20）；以 `EXPLAIN` 確認 `LockRows` 在 `Sort` 之上；以 `DB_CALL_IN_LOOP` 靜態規則與 ratchet baseline 鎖住全倉。
- Sanitized excerpt: 試點方法修改前後錯誤碼、鎖順序、併發反序上鎖結果與既有測試零差異；拿掉 `ORDER BY` 或停用 detach 時測試即變紅。
- Evidence path: `<PROJECT_ROOT>/docs/backend/query-caching.md`、`<PROJECT_ROOT>/docs/backend/ef-vs-raw-sql.md`、`<PROJECT_ROOT>/scripts/lib/check_data_access.mjs`。

#### Generalized Lesson

1. **批次上鎖並保持鎖序**：
   - 列鎖用 `WHERE id = ANY(@ids) ORDER BY id FOR UPDATE`（多鍵配對用 `JOIN unnest(@a, @b) ... ORDER BY ... FOR UPDATE OF <alias>`），由資料庫依排序輸出順序上鎖。
   - 諮詢鎖批次用 `unnest(@keys) WITH ORDINALITY AS t(k, n) ORDER BY n`，依呼叫端排好的順序上鎖。
   - 排序鍵型別（例如應用程式 UUID 與資料庫 uuid）需確認排序語意一致。
2. **上鎖後安全重讀，不用逐筆 `ReloadAsync`**：
   - 上鎖後查詢前，只 detach 目標 ID 中狀態為 `Unchanged` 的已追蹤實體，再一次追蹤查詢取回最新值。
   - 狀態為 `Modified`／`Added`／`Deleted` 的實體不可靜默 detach，以免吃掉未存修改；應維持原 Reload 行為或明確處理。
   - 需有雙連線整合測試證明：本連線已追蹤舊值、另一連線更新後，仍以最新值做判定。
3. **迴圈內查找改整批查＋dictionary**：
   - 用批次 `Contains` 查詢建 dictionary／lookup；若原程式用 `SingleOrDefault`（多筆應拋例外），lookup 端仍應以 `SingleOrDefault()` 保留相同例外語意。
4. **區分「刻意的每筆一交易」**：
   - 為了縮短單筆鎖時間、讓單筆失敗不影響其他筆而刻意在迴圈內開獨立交易者，屬合理例外，標註 `// loop-query: <理由>` 放行。
5. **用 ratchet 機械鎖擋住新增債**：
   - 以靜態檢查（`DB_CALL_IN_LOOP`）掃描迴圈內的 `await` 資料庫呼叫；舊債入 baseline 只能變少，新增即失敗。詞法掃描看不到透過 helper 間接呼叫的查詢，需搭配審查與往返次數測試。

#### Agent Action

- 看到持鎖交易內的 `foreach` 逐筆上鎖、逐筆 `ReloadAsync` 或逐筆單查時，改為排序批次上鎖、detach `Unchanged` 後單次查詢、整批查＋dictionary。
- 補上 N=1 與 N≥5 的往返次數測試（修改前先紅）與雙連線 stale-tracking 整合測試。
- 刻意每筆一交易時，保留結構並補 `// loop-query: <理由>`，不要盲目把獨立交易合併成大交易。

#### Goal / Action / Validation

- Goal: 持鎖交易的資料庫往返次數為常數 O(1)，不隨筆數成長，且不破壞鎖序與資料新鮮度。
- Action: 套用上述三種模式，並以 `DB_CALL_IN_LOOP` 靜態檢查防止回歸。
- Validation or reference source: N=1 與 N≥5 的命令計數相等；雙連線整合測試驗證上鎖後讀到最新值；靜態檢查在新增未標記迴圈查詢時失敗。

#### Applies When

- 使用具 change tracker 的 ORM（EF Core 等）搭配關聯式資料庫列鎖／諮詢鎖處理多筆批次作業。

#### Does Not Apply When

- 明確需要每筆獨立交易以隔離失敗或縮短鎖持有時間的背景掃描／清理作業（應標註理由放行）。
- 無資料庫鎖、單純記憶體內迴圈操作。

#### Validation

往返次數測試在修改前為紅、修改後 N=1 與 N≥5 相等；停用 detach 時 stale-tracking 測試變紅；靜態檢查對新增未標記迴圈查詢回報失敗。

#### Promotion Target

- `analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md`

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- 已更新 `feedback/history/development-guidance/common/README.md` 索引列。
- 依 reusable-guidance-boundary 檢查：具體表名、模組名、鎖常數值留在專案文件。

#### Transfer Contract

- Inputs: 持鎖交易內的多筆批次處理，需維持固定鎖序並在上鎖後讀取最新資料。
- Mechanism: 迴圈內逐筆上鎖／Reload／查詢把持鎖往返放大為 O(N)；ORM 身分解析又迫使作者補逐筆 Reload。
- Decision: 若持鎖交易處理多筆資料，必須改為排序批次上鎖、detach `Unchanged` 後一次查詢、整批查詢建 lookup；若需每筆失敗隔離，則保留每筆獨立交易並標註 `// loop-query:` 理由。
- Verification: 命令計數測試（N=1 vs N≥5 相等）、雙連線 stale-tracking 測試、`DB_CALL_IN_LOOP` 靜態 gate。
- Counterexample: 每筆獨立交易的過期清理作業若被硬合併成單一交易，反而放大鎖範圍並讓單筆失敗回滾整批。
- Transfer case: 任何以 ORM 搭配 PostgreSQL／關聯式資料庫列鎖實作批次狀態轉換的後端服務。

#### Intelligence Review

- Decision: deferred
- Reason: 本條為具體可重用的批次上鎖／安全重讀／迴圈查詢機械鎖實作模式，先記為 candidate history，待跨專案重用後再 promotion 至效能缺陷解剖。
- Target: none
- Revisit: When a second project adopts `DB_CALL_IN_LOOP` or batch lock-order patterns, promote to `analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md`.

#### Abstraction Check

- Swap-project test: PASS — 任何使用 ORM change tracker 與關聯式列鎖／諮詢鎖的專案皆適用。
- Project evidence kept in: `<PROJECT_ROOT>/docs/backend/query-caching.md`、`<PROJECT_ROOT>/docs/backend/ef-vs-raw-sql.md`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
