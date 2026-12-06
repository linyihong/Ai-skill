> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的 commit 與 session transcript。

### 2026-12-02 - 只重跑失敗測試時，filter 一個都沒選到也會 exit 0

Status: candidate

#### Reuse Evidence

單一專案，實測一次：`dotnet test`（VSTest＋xUnit）。filter 一個測試都沒選到、或 filter 字串被 adapter 拒絕時，都印出 "No test matches…" 並回傳 exit 0。其他測試框架的 CLI 未驗證，但「沒選到測試」不算失敗的設計很常見。

#### One-line Summary

用「上次失敗的測試名稱」組 filter 做窄重跑，exit 0 不能當成「那些測試通過了」。要開啟逐測試輸出，逐一確認每個記下的名稱都以通過出現；做不到就改跑整個集合。

#### Human Explanation

1. 窄重跑的前提是：上一輪其他測試已經在完全相同的輸入下通過，只差失敗的那幾個。若窄重跑其實什麼都沒跑，exit 0 就把一次失敗變成通過紀錄。
2. 沒選到測試的原因很平常：名稱來自顯示名稱而不是完整名稱（自訂 DisplayName、參數化測試帶參數）、跳脫寫錯（xUnit 把 `\+` 判為無法辨識的跳脫，整個 filter 作廢）、測試改名。
3. 預設的 console 輸出只列失敗、不列通過，所以光看輸出也證明不了；要把 verbosity 調到會列出通過的測試。

#### Trigger

- 設計「只重跑上次失敗的測試」「從中斷處接續」這類部分重用。
- 用測試名稱或 filter 縮小範圍後，以 exit code 判定通過。

#### Generalized Lesson

1. **窄重跑要逐名證明。** 每個記下的名稱都必須以通過出現在輸出裡（參數化測試以方法名稱比對），而且沒有任何失敗；否則在同一輪改跑整個集合。不確定就執行。
2. **失敗清單讀不準就不記。** 列出的失敗數必須等於摘要數字（測試主機當掉時兩者不符），名稱必須能被 filter 精確表達；任何一項不成立，下次就跑整個集合。這樣解析失誤只會讓效率變差，不會略過該跑的測試。
3. **重用綁定輸入指紋，而且一份紀錄只用一次。** 失敗時重算指紋，執行期間輸入變了就不記；窄重跑開始前就清掉紀錄，避免順序相依的測試永遠以「單獨跑」的方式通過。順序相依要靠定期關閉快取、跑完整集合來兜底。
4. **和同一輪自動重試劃清界線。** 失敗的那一輪仍然要失敗、擋下 push；窄重跑只在人決定再跑一次時使用。它省的是重跑的時間，不能把 flaky 測試的失敗吸收掉。

#### Evidence

- Tool: `dotnet test`（VSTest＋xUnit）手動組 filter；對照 verbose 通過清單。
- Sanitized excerpt: filter 選不到或字串被拒時印 "No test matches…" 且 exit 0；顯示名稱／跳脫錯誤都會造成空跑。
- Evidence path: `<PROJECT_ROOT>` 驗證腳本與 session transcript。

#### Agent Action

- 先做：窄重跑必須逐名看到通過輸出；做不到就跑整集合；失敗清單讀不準就不記。
- 不要做：不要把窄重跑的 exit 0 當成「記下的失敗已通過」，也不要在同一輪把失敗吸收成通過。

#### Goal / Action / Validation

- Goal: 部分重跑不能把「什麼都沒跑」誤判成通過。
- Action: 逐名證明通過，否則全跑；紀錄綁定輸入指紋且只用一次。
- Validation or reference source: 刻意給不存在的名稱跑窄重跑，必須被判失敗或改全跑，不能綠燈。

#### Applies When

- 用上次失敗名稱組 filter 做窄重跑，並以 exit code 判定。
- 失敗清單來自顯示名稱或需跳脫的字元。

#### Does Not Apply When

- 每次都跑完整集合。
- 測試宿主把「選不到測試」定義成非零 exit，且已有機械斷言覆蓋。

#### Validation

注入空 filter／錯誤名稱的對照：若系統仍回報通過即為缺陷；修正後必須失敗或升級為全跑。

#### Promotion Target

- `analysis/ai-augmented-delivery/` 驗證閘設計相關文件（候選）

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- [x] `feedback/history/development-guidance/common/README.md`
- 依 reusable-guidance-boundary：框架專名只作 Evidence；Generalized Lesson 不依賴單一宿主。

#### Transfer Contract

- Inputs: 上次失敗名稱清單、filter API、verbose 通過輸出。
- Mechanism: 空選取常被定義成成功；預設輸出又不列通過項，exit 0 無法證明目標測過。
- Decision: 逐名證明或全跑；清單不可靠就不快取；指紋綁定且一用即清。
- Verification: 空／錯名稱窄重跑不得綠燈。
- Counterexample: 宿主已對空選取回非零，且有通過清單斷言。
- Transfer case: Jest／pytest／Go test 等以名字 filter 重跑失敗項的閘道。

#### Intelligence Review

- Decision: deferred
- Reason: 單一專案實測；方法通用但尚未接到共用 analysis。
- Target: none
- Revisit: 第二個測試宿主驗證空選取行為後再抽

#### Abstraction Check

- Swap-project test: PASS — 「沒選到測試仍 exit 0」在多數測試 CLI 成立。
- Project evidence kept in: `<PROJECT_ROOT>` 驗證腳本
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
