> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的 commit 與 session transcript。

### 2026-12-03 - 快取優化的效益，不能用「改快取本身」的那幾次執行來量

Status: candidate

#### Reuse Evidence

單一專案，一次分析：驗證快取連續四項優化（縮小指紋、條件化閘、只重跑失敗測試）上線後，9 次 push 的命中率不升反降（e2e 單元 35% → 4%）。逐一看失效原因，全部是快取實作或測試執行器本身變動、一次性的紀錄遷移；這些 push 就是在改快取，依規則本來就該全部失效。另外，計畫指定的量測來源只保留最後一次的步驟耗時，事後無法重建歷史。

#### One-line Summary

快取／增量驗證的前後比較，要排除「改到快取機制本身」的執行，只拿一般變更的執行來比；而且量測紀錄要在優化開始前就逐次留存，不能事後從「只留最後一筆」的報告重建。

#### Human Explanation

1. 正確的快取會在自己的實作變動時讓所有紀錄失效。所以開發快取優化期間的每一次 push，命中率天生偏低，看起來像「優化沒效」。
2. 優化剛上線時，第一次比對舊紀錄會因為輸入集合縮小而出現大量 `removed` 失效，這是一次性的遷移，不代表之後也會失效。
3. 只有 "latest" 的報告檔看不出趨勢。要先有每次執行一列的歷史，才能做前後比較。

#### Trigger

- 宣告某項快取、增量建置、增量測試的優化「有效／無效」。
- 用命中率或耗時評估驗證流程的改動。

#### Generalized Lesson

1. **先開始逐次記錄，再開始優化。** 每次執行一列，記下步驟耗時、各類單元命中數、失效原因（含觸發的檔案區域），失敗的執行也記。
2. **比較時把執行分類。** 改到快取或執行器本身的執行，與一般變更的執行分開。前者的低命中率是正確行為，不能拿來否定或證明優化。
3. **把失效原因拆到檔案。** 「scripts 變了」太粗；要看是哪支檔案、是 `changed` 還是 `removed`，才分得出應失效、一次性遷移和真正過度耦合。

#### Evidence

- Tool: 連續 push 的命中率與失效原因分類。
- Sanitized excerpt: 四項快取優化後 9 次 push 命中率下降；逐筆看全是改快取／執行器或一次性 `removed` 遷移，不是一般變更。
- Evidence path: `<PROJECT_ROOT>` 驗證快取歷史與效能盤點。

#### Agent Action

- 先做：優化前先有逐次歷史；比較時分開「改快取本身」與「一般變更」。
- 不要做：不要用優化開發期間的低命中率否定或證明效益。

#### Goal / Action / Validation

- Goal: 快取效益比較不被「正確的自我失效」污染。
- Action: 逐次記錄；分類執行；失效拆到檔案與 changed／removed。
- Validation or reference source: 報告能列出每類執行的命中率；改快取的執行可單獨剔除。

#### Applies When

- 宣告增量／快取優化有效無效。
- 量測來源只留 latest 或混進機制自身變更。

#### Does Not Apply When

- 快取鍵不含實作指紋、改快取不必失效（此時要先修正確性，不是量測）。
- 只有一筆執行、無歷史可比。

#### Validation

同一份歷史重算：剔除「改快取／執行器」後的命中率趨勢應與含這些執行時不同；`removed` 遷移應可標成一次性。

#### Promotion Target

- `analysis/ai-augmented-delivery/` 增量驗證／快取評估相關文件（候選）

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- [x] `feedback/history/development-guidance/common/README.md`
- 依 reusable-guidance-boundary：命中率數字留專案；本條只留比較方法。

#### Transfer Contract

- Inputs: 逐次命中／失效紀錄、是否改到快取實作的標記。
- Mechanism: 正確快取在自身變更時全失效；用這些執行量「優化後命中率」會系統性偏低。
- Decision: 先有歷史再優化；比較時分類；失效拆檔。
- Verification: 能重算「含／不含機制變更」兩條曲線。
- Counterexample: 單一執行或快取本就不因自身變更失效。
- Transfer case: CI 測試快取、建置快取、遠端快取命中率前後比較。

#### Intelligence Review

- Decision: deferred
- Reason: 單次專案分析；需更多 consumer 才升 analysis。
- Target: none
- Revisit: 第二次用同一比較法評估快取優化時

#### Abstraction Check

- Swap-project test: PASS — 任何會因自身變更而失效的快取，效益都要用「未改快取」的執行來量。
- Project evidence kept in: `<PROJECT_ROOT>` 驗證快取歷史
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
