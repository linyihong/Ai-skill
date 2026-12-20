> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-18 - .NET `File.Move(overwrite: false)` 在 macOS／Linux 不是原子操作

Status: candidate

#### Reuse Evidence

單一 repo 一次案例；以 8 個寫入者重複 200 輪的測試穩定重現。

#### One-line Summary

用「先寫暫存檔，再 `File.Move` 且不覆蓋」當作唯一性保證時，Windows 成立；Unix 上 .NET 先檢查再改名，兩個寫入者都可能成功，後者蓋掉前者。

#### Human Explanation

API 名稱看起來有唯一性保證，實際上依平台而異。測試只跑一輪時多半會通過，容易被當成不穩定的測試而重跑了事。

#### Trigger

- 「剛好一個成功」的並行測試偶爾在 macOS／Linux 失敗，單獨重跑又通過。
- 只增不改的檔案封存、版本檔或認領檔。

#### Evidence

- 原測試 5 個寫入者只跑一輪，單跑 6 次都過，完整驗證並行時失敗一次。
- 改成 8 個寫入者、200 輪後，修正前失敗，加上同程序鎖後連跑 3 次通過。

#### Generalized Lesson

偶發的並行測試失敗先讀實作找競爭窗口，再放大測試重現；重跑通過不代表沒有缺陷。

#### Agent Action

1. 找出提供唯一性的那個系統呼叫，逐平台確認是否原子。
2. 放大寫入者數與輪數，先看到修正前失敗。
3. 單一程序寫入：用程序內鎖包住移動。多程序在 Unix 寫入：改用 `FileMode.CreateNew` 認領或資料庫唯一鍵。
4. 在註解寫明哪個平台受影響。

#### Goal / Action / Validation

- Goal：同一版本只有一個寫入者成功。
- Action：讓檢查與移動不可分割。
- Validation：放大後的並行測試在修正前失敗、修正後通過。

#### Applies When

- .NET 程式在 Unix 上靠 `File.Move` 不覆蓋來保證唯一。

#### Does Not Apply When

- 只在 Windows 執行，或唯一性由資料庫保證。

#### Validation

還原修正後，放大的並行測試應失敗；加回修正後應連續通過。

#### Promotion Target

- `workflow/software-delivery/test-strategy.md`

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- 已在 [`test-strategy.md`](../../../../workflow/software-delivery/test-strategy.md) 加來源連結，並更新本分類 [`README.md`](README.md)。
- 專案路徑與測試名稱留在專案文件，不搬入共用庫。

#### Transfer Contract

- Inputs: 偶發失敗的並行測試、負責唯一性的系統呼叫、目標平台清單
- Mechanism: 先檢查再動作之間有空檔，兩個寫入者都可能通過檢查
- Decision: 單一程序用鎖；多程序改用原子建立或資料庫唯一鍵
- Verification: 增加寫入者與輪數，修正前必須能重現失敗
- Counterexample: 唯一性已由資料庫保證，或平台呼叫本身就是原子操作
- Transfer case: 其他語言以「檔案不存在才改名」實作認領或鎖檔

#### Intelligence Review

- Decision: method-only
- Reason: 增量是重現競爭問題與逐平台確認的測試方法。
- Target: workflow/software-delivery/test-strategy.md

#### Abstraction Check

- Swap-project test: PASS — 換成其他語言或檔案 API，先檢查再動作的空檔仍然存在
- Project evidence kept in: `<PROJECT_ROOT>/` 的測試與 commit 紀錄
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
