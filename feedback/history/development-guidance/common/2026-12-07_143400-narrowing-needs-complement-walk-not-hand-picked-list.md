> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的 commit 與 plans 證據文件。

### 2026-12-07 - 收窄依賴閉包後，要機械地走完被排除的補集，而不是只檢查手挑的清單

Status: candidate

#### Reuse Evidence

單一專案、一次實作。作者用手挑的允許清單與禁止清單驗證，通過後仍有一個漏洞；獨立唯讀審查者逐一檢查被排除的補集後才找到。一處斷言還因為條件寫成空轉（過濾掉的項目本來就不在清單中）而沒有實際覆蓋。尚無第二個專案的獨立重用證據，維持 candidate。

#### One-line Summary

收窄依賴閉包後，驗證的對象是「被移除的那一半」；要用程式算出補集，逐項確認，並讓不寫作者的人審查，而不是只檢查自己想到的清單。

#### Human Explanation

人在收窄時，會自然地列出「應該保留的」與「應該移除的」。這份清單只反映作者已經想到的情況。風險藏在補集裡：那些作者沒有想到、卻在執行期被讀取的檔案。機械地算出補集（收窄前有、收窄後沒有的全部檔案），再逐一判斷，比對手寫清單可靠得多。

另一個常見問題：斷言寫成「不應包含 X」，但 X 本來就不在集合中，斷言永遠通過，看起來有覆蓋，實際上什麼也沒測。

#### Trigger

- 收窄某個集合（閉包、快取鍵的輸入、影響範圍、允許清單）。
- 測試只有「應該包含哪些、不應包含哪些」的手寫名單。

#### Evidence

- Tool: 比對收窄前後集合差的一次性腳本（只印出名稱，不寫入）、唯讀審查子代理。
- Sanitized excerpt: 第一版收窄通過了作者自己的所有斷言；審查者算出補集（約 55 個項目），發現其中一個 manifest 被執行期的橋接腳本讀取，因此移除它會讓快取在該腳本的輸入改變時仍判定命中。另一處斷言的過濾條件本來就不會命中任何項目，屬於空轉。
- Evidence path: `<PROJECT_ROOT>/plans/active/<plan>/evidence/` 下的收窄證據文件（專案內，不在本庫）。

#### Generalized Lesson

收窄任何集合時：

1. 用程式算出補集：收窄前有、收窄後沒有的全部項目，逐一列出。
2. 對補集的每一項，寫明「為什麼不影響結果」；寫不出理由的，恢復它。
3. 對每一類被移除的項目，至少做一個突變：改它之後，結果必須改變。突變沒有被抓到，表示斷言不足或閉包有缺口。
4. 由不參與收窄的人或代理審查補集，並明確要求其嘗試推翻結論。
5. 每個斷言都要能在壞掉的情況下失敗；過濾條件若不可能命中，必須移除或改寫。

#### Agent Action

- 收窄後不要只看「測試全綠」。先產生補集，再逐項處理。
- 寫「不應包含」的斷言前，確認該項確實在收窄前的集合中，否則斷言沒有意義。
- 審查請求只給檔案路徑與要推翻的主張，不給作者的結論摘要，以免審查者被引導。

#### Goal / Action / Validation

- Goal: 收窄後的集合在結果上等價於收窄前的集合（對於應該保留的部分）。
- Action: 算補集、逐項判斷、突變、獨立審查。
- Validation or reference source: 每個被移除的類別至少有一個能讓測試變紅的突變；審查結論列出已驗證的項目。

#### Applies When

- 收窄依賴閉包、快取鍵、允許清單、影響範圍或任何「只保留子集」的決定。
- 測試以手寫名單描述預期。

#### Does Not Apply When

- 收窄的理由與集合中的每一項都已由規格或執行器逐項證明（例如執行器自己的動態追蹤紀錄）。
- 集合很小且每個項目都能人工逐一核對，補集本身不大。

#### Validation

- 補集的每一項都有理由或被恢復。
- 突變：每一類被移除的項目至少讓一個測試失敗。
- 審查者的結論列出它實際驗證過的項目（不只是「看起來沒問題」）。

#### Promotion Target

- `workflow/cross-cutting/review/checklist.md`（method-only，候選；已在 Test Strategy 段落加入回連）

#### Promotion Record

尚未 promotion；保留為 candidate。

#### Required Linked Updates

- 本分類 `feedback/history/development-guidance/common/README.md` 已新增索引列。
- Promotion target 已加一條回連（checklist 的 Test Strategy 段落）；不提升成熟度：候選尚缺獨立重用證據。

#### Transfer Contract

- Inputs: 一個集合被收窄，並且有一組手寫斷言描述預期。
- Mechanism: 作者的清單只涵蓋作者想到的情況；補集中未想到的項目不會被斷言涵蓋，而空轉的斷言會給出虛假的覆蓋感。
- Decision: 收窄後先算補集，逐項給理由，對每一類做突變，再由獨立審查者推翻。
- Verification: 每一類被移除的項目都有能讓測試變紅的突變；空轉斷言被移除或改寫。
- Counterexample: 集合由形式化規格或完整的逐項證明產生時，補集的人工檢查可以省略。
- Transfer case: 任何「只保留子集」的決定（允許清單、權限範圍、快取輸入）都可以套用同一流程。

#### Intelligence Review

- Decision: method-only
- Reason: 這是審查收窄決定的方法，承接點是審查清單；沒有需要新增到 intelligence 的獨立概念。
- Target: workflow/cross-cutting/review/checklist.md
- Revisit: 第二個獨立專案出現同類漏洞時，重新評估是否提升為 validated。
- Discovery: not applicable (method-only)

#### Abstraction Check

- Swap-project test: PASS — 拿掉專案專名後，「收窄後要用程式算補集並逐項處理，手寫清單不足以證明等價」仍成立。
- Project evidence kept in: `<PROJECT_ROOT>/plans/active/<plan>/evidence/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
