# Feedback Lesson: Source-pin tests that read literals break when SQL moves to a catalog

> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的封存計畫與 pre-push 紀錄。

### 2026-12-09 - 釘住原始碼字面值的測試會在 SQL 集中化時失效；臨時改回內嵌會製造重複定義

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。單一專案內將 SQL 字面值集中到目錄時，3 個讀取原始碼文字的安全釘住測試（共 4 項失敗）只在 pre-push 整體後端測試才被發現；修補時的臨時做法把字面值複製回呼叫端，產生重複定義。

#### One-line Summary

測試若以字串掃描原始碼來證明「某個 SQL 會被送出」，把字面值搬進目錄就會讓測試紅燈；應讓測試解析目錄常數的實際文字，而不是把字面值搬回呼叫端。

#### Human Explanation

1. 安全性釘住測試常用「讀原始碼、去掉註解與字串以外的雜訊、再斷言某段文字存在」的方式證明行為，例如「唯讀交易宣告一定會送出」或「每個送往冷庫的語句都以 SELECT 開頭」。
2. 把 SQL 字面值搬進集中目錄後，原始碼裡只剩常數名稱，掃描器看不到字面值，測試會以「集合為空」或「字串找不到」失敗。
3. 當下的臨時修補是把字面值複製回呼叫端並加上豁免註解，測試會綠，但同一條 SQL 現在在目錄與呼叫端各定義一次，直接違反「同一標準化 SQL 只定義一處」的目標；而且目前的重複規則是 deferred，機械閘抓不到。
4. 正確做法是讓測試讀目錄常數的實際字面值（以目錄檔為準，找不到名稱就失敗），如此釘住的仍是實際執行的文字，目錄仍是唯一定義處。

#### Trigger

- 要把字面 SQL、常數字串或命令文字從呼叫端搬進集中目錄，而專案內有以字串掃描原始碼的測試。
- 測試失敗訊息是「Collection was empty」、「Sub-string not found」或「Collections differ」，且失敗點指向被搬走的字面值。
- 想用豁免註解或複製字面值讓測試變綠。

#### Evidence

- Tool: 在封存計畫的 pre-push 後端 lane 發現 3 個測試類別的 4 項失敗；修補後以 `dotnet test --filter` 驗證釘住測試 64／64、預設單元 lane 797／797 通過。
- Sanitized excerpt: 測試原本以正規表示式掃描 `new NpgsqlCommand("...")` 字面值；搬入目錄後掃描結果為空，斷言 `NotEmpty` 失敗。
- Evidence path: `<PROJECT_ROOT>/tests/<archiving-test-project>/SourceText.cs`（`ExpandCatalog` 解析目錄常數）與 `<PROJECT_ROOT>/plans/archived/2026-12-08-0850-sql-catalog-and-gate/_plan.md`。

#### Generalized Lesson

1. **搬移前先找釘住測試**：搬字面值前，以字面文字在 `tests/` 搜尋；有命中就把該測試列入同一個 slice。
2. **讓測試解析目錄，不要把字面值搬回去**：提供一個共用的展開函式，把被釘住程式碼中的「目錄常數引用」替換為目錄檔內的實際字面值；引用不存在時測試直接失敗，避免靜默通過。
3. **豁免只給真正的動態 SQL**：`// sql-inline:` 的理由必須是插值或動態識別字，不能用「測試要看到字面值」這種理由。
4. **臨時修補要回到正確位置**：若為了快速變綠而複製字面值，必須在同一 slice 內改回目錄引用並補上解析測試，不能留到後面。

#### Agent Action

- 搬移 SQL 前先搜尋 `tests/` 內對同一字面值的字串掃描。
- 測試失敗時，先判斷它是「行為失效」還是「只釘文字位置」；後者改為解析目錄常數，不要改用豁免或複製。
- 完成後以搜尋確認同一字面值在全倉只有一處定義。

#### Goal / Action / Validation

- Goal: 集中化後，釘住測試仍能證明實際執行的 SQL，且同一字面值只定義一處。
- Action: 讓釘住測試解析目錄常數，並把呼叫端改回目錄引用。
- Validation or reference source: 釘住測試在目錄常數存在時通過、在引用指向不存在名稱時失敗；全倉搜尋該字面值只命中目錄檔。

#### Applies When

- 專案以字串掃描原始碼作為安全或架構釘住測試，並且要把字面值集中到目錄、常數或資源檔。

#### Does Not Apply When

- 測試以執行期行為（真實資料庫、攔截器、錄製的語句）證明行為，不依賴原始碼文字。
- 字面值是動態組裝、無法以單一常數表示的語句。

#### Validation

搬移後，釘住測試在解析後的文字上通過；把目錄常數名稱改為不存在時測試失敗；全倉搜尋該字面值只命中目錄檔。

#### Promotion Target

- `analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md`（與批次上鎖候選條目合併評估）或測試設計類 `common` 條目；尚未決定。

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- 已更新 `feedback/history/development-guidance/common/README.md` 索引列。
- 依 reusable-guidance-boundary 檢查：具體測試類別名、表名與 SQL 文字留在專案 repo。

#### Transfer Contract

- Inputs: 專案以字串掃描原始碼做安全釘住測試，且要把字面值集中到目錄。
- Mechanism: 掃描器只看得到字面值；搬走字面值後測試失效，臨時複製字面值又製造重複定義。
- Decision: 釘住測試改為解析目錄常數的實際文字；僅動態 SQL 可用豁免註解，且理由不得是「測試需要字面值」。
- Verification: 釘住測試通過；引用不存在的常數時測試失敗；全倉搜尋同一字面值只命中目錄。
- Counterexample: 若測試只釘「有沒有某段註解」或格式，解析常數不會改變其意義，不需要此做法。
- Transfer case: 任何以正規表示式或字串掃描檢查原始碼、同時又要把字串常數集中管理的 .NET 或其他語言專案。

#### Intelligence Review

- Decision: deferred
- Reason: 先記為 candidate；待第二個專案出現同類「原始碼釘住測試 vs 集中化」衝突，或與批次上鎖候選條目合併時再評估是否 promotion。
- Target: none
- Revisit: When a second project hits a source-scanning test while centralizing literals, or when the batch-lock candidate is promoted; re-evaluate the promotion target at that point.

#### Abstraction Check

- Swap-project test: PASS — 任何以字串掃描原始碼並同時集中字串常數的專案皆適用。
- Project evidence kept in: `<PROJECT_ROOT>/plans/archived/2026-12-08-0850-sql-catalog-and-gate/_plan.md`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
