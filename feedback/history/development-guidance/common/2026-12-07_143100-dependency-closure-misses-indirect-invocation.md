> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的 commit 與 plans 證據文件。

### 2026-12-07 - 依字面路徑建立的依賴閉包，會漏掉經由套件腳本間接啟動的檔案

Status: candidate

#### Reuse Evidence

單一專案、一次實作（影子模式）。作者自己寫的負面測試（手挑的允許清單與禁止清單）全部通過，但獨立的唯讀審查者（沒有作者的上下文）指出閉包漏掉一個在執行期被讀取、且會改變測試範圍的檔案。尚無第二個專案的獨立重用證據，維持 candidate。

#### One-line Summary

只追字面路徑與 import 的依賴閉包，會漏掉由套件管理器 script、shell 串接或 manifest 間接啟動的檔案；收窄閉包前要先列出所有間接啟動點，並當成種子。

#### Human Explanation

依賴閉包（用來決定快取鍵或影響範圍）通常由 import 圖與字面路徑推導。收窄它時，所有 import 都還在，看起來很安全。但實際執行鏈可能是：套件 `package.json` 的 `pretest` script 呼叫某個腳本，該腳本再讀一份 manifest 決定測試範圍。這兩個檔案在字面上沒有被任何已追蹤的入口引用，閉包永遠看不見它們。結果是改動它們之後，快取仍判定命中，而實際的測試範圍已經不同。

常見誤判：把「我想到的、測過的清單」當成「完整清單」。

#### Trigger

- 要收窄某個單元的快取指紋、依賴圖或影響分析範圍。
- 該單元的執行入口是由套件 script、CI 設定、manifest 或 shell 字串間接啟動，而不是直接的程式 import。

#### Evidence

- Tool: 自寫的指紋閉包工具、唯讀審查子代理、以 manifest 動態推導的斷言。
- Sanitized excerpt: 收窄後的閉包由 70 個腳本輸入降到 16 個。審查者比對被排除的補集，發現套件的 pre-test script 會呼叫一個橋接腳本，該腳本讀取一份 manifest 決定哪些應用的測試會被找到；兩者都不在閉包內。修正方式是把橋接腳本加入入口，並讓測試從套件 script 動態讀取所有以路徑呼叫的腳本。
- Evidence path: `<PROJECT_ROOT>/plans/active/<plan>/evidence/` 下的收窄證據文件（專案內，不在本庫）。

#### Generalized Lesson

建立或收窄依賴閉包之前，先列出執行鏈的所有間接啟動點，並把它們當成閉包的種子，而不是只依賴 import 圖：

1. 套件管理器 script（含 pre／post hook）內引用的路徑。
2. CI 設定與 shell 串接中引用的路徑。
3. manifest、設定檔、模板中的路徑字串。
4. 執行器會在啟動前或執行中呼叫的任何其他程式。

對每個被排除的檔案，寫明它為什麼不影響結果；寫不出理由的，就留在閉包內。測試應從上述來源動態推導，而不是只驗證手寫的清單。

#### Agent Action

- 收窄前先搜尋：執行入口的套件 script、CI 設定、manifest 中對路徑的引用，逐一確認在閉包內或有排除理由。
- 不要因為「import 圖看起來完整」就停止。
- 寫斷言時，從來源（例如套件 script）讀取，而不是寫死一份名單。

#### Goal / Action / Validation

- Goal: 收窄依賴閉包時，不漏掉實際影響執行結果的檔案。
- Action: 把間接啟動點納入種子；每個排除項附理由；從來源動態推導斷言。
- Validation or reference source: 對被排除的每個檔案做突變（修改後單元必須失效）；獨立審查者走完補集。

#### Applies When

- 快取鍵、指紋或影響分析以 import 圖或字面路徑推導。
- 執行入口由 script、設定或 manifest 間接啟動。

#### Does Not Apply When

- 執行器自己在執行時記錄實際讀取的檔案（動態追蹤），閉包由實際讀取決定。
- 執行入口只有直接的程式 import，且沒有任何間接啟動路徑。

#### Validation

- 對每個被排除的檔案做突變：修改它，單元的快取鍵必須改變；不改變的，表示閉包缺口。
- 比對「收窄前後的閉包差集」，逐一確認每個被移除的檔案都有排除理由。

#### Promotion Target

- `workflow/software-delivery/test-strategy.md`（method-only，候選；已在檔尾加入回連）

#### Promotion Record

尚未 promotion；保留為 candidate。

#### Required Linked Updates

- 本分類 `feedback/history/development-guidance/common/README.md` 已新增索引列。
- Promotion target 已加一條回連（檔尾「依賴閉包與間接啟動」段落）；不提升成熟度：候選尚缺獨立重用證據。

#### Transfer Contract

- Inputs: 一個由執行入口啟動的檢查或測試單元；其快取鍵由依賴閉包決定。
- Mechanism: 閉包由字面引用與 import 推導；間接啟動（套件 script、manifest、設定）產生的讀取看不見，改動它們卻不使鍵失效，因而錯誤命中。
- Decision: 收窄前把所有間接啟動點列為種子；每個排除項寫理由。
- Verification: 對每個排除檔做突變，鍵必須改變；做不到就加入閉包。
- Counterexample: 執行器對每次讀取做動態追蹤，閉包由實際讀取決定時，靜態漏掉的情形不成立。
- Transfer case: 任何「由 manifest 或建置腳本調起、再呼叫其他腳本」的檢查流程，收窄快取鍵時都會遇到同一種缺口（不綁定特定專案）。

#### Intelligence Review

- Decision: method-only
- Reason: 這是一個可套用的檢查方法，承接點是測試策略的入口；沒有獨立的概念需要新增到 intelligence。
- Target: workflow/software-delivery/test-strategy.md
- Revisit: 第二個獨立專案出現同類缺口時，重新評估是否提升為 validated。
- Discovery: not applicable (method-only)

#### Abstraction Check

- Swap-project test: PASS — 拿掉專案專名後，「間接啟動的讀取不會被字面閉包看見，收窄前要列出所有間接入口」仍成立。
- Project evidence kept in: `<PROJECT_ROOT>/plans/active/<plan>/evidence/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
