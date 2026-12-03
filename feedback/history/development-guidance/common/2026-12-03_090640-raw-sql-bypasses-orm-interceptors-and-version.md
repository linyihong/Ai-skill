> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的 ORM／raw SQL 判斷規範與資料存取 gate。

### 2026-12-03 - 手寫 SQL 會繞過 ORM 攔截器：稽核欄、版本號與快取作廢都要自己處理

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。單一專案內盤點約 330 處手寫 SQL，並建立判斷規範與機械檢查。

#### One-line Summary

「ORM 慢就改手寫 SQL」常被當成效能捷徑，但手寫 SQL 不經過 ORM 的儲存流程：自動填的稽核欄位不會填、手動維護的版本號不會加、依賴版本號的快取不會作廢、樂觀鎖也不會擋。多數效能問題（JOIN 放大、逐筆查詢、鎖範圍）在 ORM 內就能修好。

#### Human Explanation

1. 專案常把稽核欄、軟刪除、版本號等橫切關注點放在 ORM 的儲存攔截器裡；寫 ORM 的人感覺不到它們，所以改寫成手寫 SQL 時也想不到要補。
2. 缺稽核欄在功能測試裡看不出來；缺版本號會讓依賴它的快取與樂觀鎖靜默失效，要等並發才會出錯。
3. 手寫 SQL 的欄位名在編譯期不受檢查，schema 改名後執行期才失敗；多資料庫專案還要每個 provider 各寫一份。
4. 因此「要不要手寫 SQL」應該是一個有順序的判斷：先把 ORM 用對、再量測、確定 ORM 表達不了或產生的 SQL 不好，才手寫，並補上上述代價。

#### Trigger

- 有人提議以手寫 SQL 解決效能問題。
- 新增手寫 SQL 的 UPDATE／INSERT 到有攔截器或版本號的表。
- 審查時看到字串插值或串接進 SQL 文字。

#### Evidence

- Tool: 全 repo 盤點手寫 SQL 的種類與用途；以 ratchet baseline 的靜態檢查規範「動態 SQL 文字」與「就地 SQL 需寫理由」；本次三個效能修正逐一走判斷階梯，全部停在「把 ORM 用對」。
- Sanitized excerpt: 正式環境卡死的三個根因在 ORM 內都修好，沒有任何一項需要手寫 SQL；盤點中合理的手寫 SQL 集中在諮詢鎖、列鎖、upsert、遞迴 CTE 與大量匯入。
- Evidence path: `<PROJECT_ROOT>/docs/backend/ef-vs-raw-sql.md`、`<PROJECT_ROOT>/scripts/lib/check_data_access.mjs`。

#### Generalized Lesson

1. **判斷階梯**：① 把 ORM 用對（投影、不追蹤、分開查、整批查、集合式更新）→ ② 量測（看實際 SQL、查詢次數、執行計畫）→ ③ ORM 表達不了或量到不好才手寫 → ④ 多處共用或需多步原子性才做成資料庫 routine。前一步能解決就停。
2. **手寫 SQL 的代價清單要逐項處理**：稽核欄、版本號、快取作廢、整合測試、多 provider。
3. **值一律參數化**；只有經過驗證的識別字可以動態組字串，且要在旁邊寫理由。
4. **用只能變少的靜態檢查管理既有債**：新增的動態 SQL 文字或沒有理由的就地 SQL 會被擋，舊的修一處縮一處。

#### Agent Action

- 被要求「改 raw SQL 比較快」時，先指出慢的根因並在 ORM 內修；寫下停在階梯第幾步與量測數字。
- 寫手寫 UPDATE 時，檢查目標表是否有攔截器填的欄位或版本號，有就在 SQL 內自己處理。
- 不要把字串插值當成參數化；確認使用的 API 會把插值轉成參數。

#### Goal / Action / Validation

- Goal: 手寫 SQL 只出現在 ORM 真的做不到的地方，且不靜默破壞稽核與版本號。
- Action: 走判斷階梯；補代價清單；以靜態檢查擋新增債。
- Validation or reference source: 每個新的手寫 SQL 有理由註解且有連真實資料庫的整合測試；改寫型 SQL 的測試斷言版本號與稽核欄有變。

#### Applies When

- 使用有儲存攔截器、版本號或軟刪除的 ORM，並考慮手寫 SQL。

#### Does Not Apply When

- 專案本來就不用 ORM，所有寫入都走同一個資料存取層並在那裡處理稽核與版本號。
- 只讀的查詢（不影響稽核與版本號），只需處理參數化與測試。

#### Validation

對新增的手寫寫入 SQL，整合測試斷言執行後版本號遞增、稽核欄被填；靜態檢查在新增動態 SQL 文字時會失敗。

#### Promotion Target

- `analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md`

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- 已在 `analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md` 的「資料存取放大」一節反向連結本條。
- 已在 `intelligence/engineering/anti-patterns/stale-derived-state.md` 的 `stale_version_stamped_cache` 變體中連結本條（繞過攔截器的寫入是失效來源之一）。
- 已更新 `feedback/history/development-guidance/common/README.md` 索引列。
- 依 reusable-guidance-boundary 檢查：具體鎖編號、表名與計數留在專案文件。

#### Transfer Contract

- Inputs: ORM 搭配儲存攔截器或應用程式版本號；考慮以手寫 SQL 寫入或改善效能。
- Mechanism: 手寫 SQL 不經 ORM 儲存流程，攔截器不執行，版本號不變，依賴它們的稽核、樂觀鎖與快取作廢全部靜默失效。
- Decision: ORM 能修 → 留在 ORM；ORM 表達不了（鎖、upsert、遞迴、大量匯入）→ 手寫並補代價；多處共用或多步原子 → 資料庫 routine。
- Verification: 整合測試斷言手寫寫入後版本號與稽核欄有變；靜態檢查擋新增動態 SQL 文字。
- Counterexample: 無 ORM 攔截器、所有寫入都走同一資料層的專案，代價清單大多不適用。
- Transfer case: 任何 ORM（以 save hook 填 updated_at、以 version 欄位做樂觀鎖）的專案改用原生 SQL 或批次更新 API 時都會遇到。

#### Intelligence Review

- Decision: method-only
- Reason: 增量是「以手寫 SQL 修效能」的代價與判斷順序，補進既有效能缺陷解剖的「資料存取放大」一節；繞過攔截器造成的快取失效已在 stale derived state 的變體中交叉連結。該 atom 尚未登記於 routing registry，因此不選 existing。
- Target: analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md

#### Abstraction Check

- Swap-project test: PASS — 任何以 ORM 攔截器維護橫切欄位的專案都適用。
- Project evidence kept in: `<PROJECT_ROOT>/docs/backend/ef-vs-raw-sql.md`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
