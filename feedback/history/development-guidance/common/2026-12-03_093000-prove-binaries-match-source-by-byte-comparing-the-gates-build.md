> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的 commit 與 session transcript。

### 2026-12-03 - 重用別處跑過的測試結果時，用「與 gate 自己的 build 逐位元組相同」證明 bin 對應原始碼

Status: candidate

#### Reuse Evidence

單一專案，一次實作（影子）：要讓開發者手動 `dotnet test` 的通過結果，在 pre-push 時可以重用。最大的風險是 `--no-build` 拿舊 bin 跑出的「通過」。先考慮 build 時蓋章（記下原始碼指紋）：解決方案平行 build 時，測試專案開始 build 前，它參考的專案可能已用舊內容編好，中途改檔蓋章看不出來；每個專案都蓋章又是 304 個專案、每次 build 600 次額外行程。改成比對輸出資料夾：Release build 是確定性的，候選執行時輸出資料夾每個檔的雜湊，必須等於 gate 這次要測的輸出資料夾。實機：改一個 `.cs` 後用 `--no-build` 跑，gate 的 build 一完成，候選就被擋下（`.dll`、`.pdb` 不同）。

#### One-line Summary

要證明「別人測的就是我要測的」，不要證明 bin 來自哪份原始碼；直接比對他測過的位元組與 gate 自己要測的位元組，前提是 build 為確定性。

#### Human Explanation

1. build 時蓋章要證明的是一段時間內的因果（這些位元組由這份原始碼產生），平行 build 與多人共用工作區時，時間窗很難守住。
2. 比對位元組只需要兩個時間點的快照：候選開始與結束時（確認測試中沒被換掉），以及 gate 準備要測的時候。
3. 這個證明只在 gate 有自己的 build 時成立。gate 若略過 build 直接測磁碟上的 bin，宣稱就退化成「等同 gate 自己的執行」，bin 本身是否新鮮是另一個問題，要另外處理。
4. 附帶發現：MSBuild 的 `AfterTargets="VSTest"` 只在測試通過時執行，可以當成「通過」的訊號，不必解析輸出。

#### Trigger

- 設計測試結果快取、遠端／手動執行結果重用、或 `--no-build` 類型的捷徑。
- 想在 build 流程中「蓋章」來證明產物新鮮。

#### Generalized Lesson

1. **證明等價，而不是證明來源。** 重用結果的條件寫成「輸入內容相同、跑法相同、被測的位元組相同」，三者都由 gate 在當下自己計算比對。
2. **位元組比對要取兩端快照。** 執行開始與結束各雜湊一次被測的輸出資料夾，不同就不採用（中途被別的 build 換掉）。
3. **確定性 build 是前提，要寫明。** 不同路徑、不同屬性、Debug 都會產生不同位元組，結果是保守地不重用，而不是誤用。
4. **便宜的檢查放前面。** 指紋、組態、filter、環境先比，通過的候選才去雜湊整個輸出資料夾。

#### Evidence

- Tool: 確定性 Release build；對輸出資料夾逐檔雜湊；改 `.cs` 後 `--no-build` 重跑。
- Sanitized excerpt: 候選起迄雜湊與 gate 即將測試的輸出比對；改檔後 `.dll`／`.pdb` 不同即拒用；`AfterTargets=VSTest` 只在通過時跑。
- Evidence path: `<PROJECT_ROOT>` 驗證閘影子實作與 session transcript。

#### Agent Action

- 先做：重用測試結果時比對「被測位元組」與 gate 自己的 build；起迄各快照一次。
- 不要做：不要用 build 時蓋章在平行／共用工作區證明來源。

#### Goal / Action / Validation

- Goal: 重用他處測試結果時，證明測到的就是 gate 要測的位元組。
- Action: 確定性 build＋輸出資料夾位元組比對；便宜檢查先行。
- Validation or reference source: 改原始碼後不重建的候選必須被拒。

#### Applies When

- 要重用手動／遠端／先前測試結果，且 gate 自己會 build。
- 擔心 `--no-build` 或共用輸出目錄測到舊 bin。

#### Does Not Apply When

- gate 不 build、直接測磁碟 bin（需另證新鮮度）。
- build 非確定性且無法收斂到可比較輸出。

#### Validation

改一個會進產出的原始碼檔，保留舊候選：gate build 後位元組比對必須失敗。

#### Promotion Target

- `analysis/ai-augmented-delivery/` 驗證結果重用／閘設計相關文件（候選）

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- [x] `feedback/history/development-guidance/common/README.md`
- 依 reusable-guidance-boundary：工具鏈細節留 Evidence；方法不綁單一 SDK。

#### Transfer Contract

- Inputs: 候選測試輸出資料夾、gate 自己的 build 輸出、確定性組態。
- Mechanism: 平行 build／共用工作區讓「蓋章證明來源」的時間窗不可靠；當下位元組相等才是可檢查的等價。
- Decision: 比等價不比來源；起迄快照；確定性是前提。
- Verification: 改碼不重建的候選被拒。
- Counterexample: gate 略過 build，或輸出本身非確定性。
- Transfer case: 重用 CI artifact、本機測試結果、或其他 agent 跑過的套件測試。

#### Intelligence Review

- Decision: deferred
- Reason: 單一影子實作；待第二個閘道採用同位元組前提。
- Target: none
- Revisit: 第二個驗證閘重用外部結果時

#### Abstraction Check

- Swap-project test: PASS — 任何「重用別人測過的產物」都可以改成比對當下要測的位元組。
- Project evidence kept in: `<PROJECT_ROOT>` 驗證閘實作
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
