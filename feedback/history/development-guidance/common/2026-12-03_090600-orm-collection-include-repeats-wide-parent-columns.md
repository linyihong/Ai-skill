> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的 commit、測試與效能盤點文件。

### 2026-12-03 - ORM 一次 JOIN 載入集合時，主表的寬欄位會在每一列明細重複一次

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。單一專案內三個不同模組出現同一機制（同一張單頭表兩處、另一張單頭表六處）。

#### One-line Summary

ORM 的「預先載入集合」預設產生一條 JOIN 查詢：主表每一欄都會在每一列明細上重複。主表有大 JSON／長文字時，傳輸量是「寬欄位大小 × 明細數」，不是「寬欄位 ＋ 明細」；一張幾百行的單就能讓一次載入達到 GB 級。

#### Human Explanation

1. 寫的人通常只想「把明細一起帶出來」，看不到產生的 SQL；小資料測試時主表欄位很窄、明細很少，完全看不出問題。
2. 寬欄位常常是後來才加的（例如把外部系統快照、歷史紀錄塞進一個 JSON 欄），既有的載入程式碼沒改，風險卻默默變大。
3. 放大的不只是網路：資料庫要組出重複的列、應用程式要反序列化，而且這段常常發生在鎖或交易內，連帶拖住其他請求。
4. 修法通常不需要換工具：ORM 都有「分開查」（主表一次、每個集合各一次）或投影（只選需要的欄位）。

#### Trigger

- 某張單據越大、讀取越慢，且慢的倍數接近明細數。
- 主表有 JSON／長文字欄位，又在同一查詢預先載入集合。
- 資料庫顯示單次查詢傳回的位元組數遠大於主表＋明細的實際大小。

#### Evidence

- Tool: 正式環境唯讀統計（單次載入量與耗時）；整合測試以 ORM 指令事件記錄每條 SQL，斷言「沒有任何一條 SQL 同時帶寬欄位與明細表」。
- Sanitized excerpt: 一張數百行明細、寬欄位約數 MB 的單據，一次載入約 1 GB、數秒；改成分開查後寬欄位只傳一次。同一專案另外兩個載入點與另一張帶數百 KB 快照欄位的單頭表也是同一形狀。
- Evidence path: `<PROJECT_ROOT>/docs/backend/query-caching.md` §5、`<PROJECT_ROOT>/docs/ops/` 的效能盤點文件。

#### Generalized Lesson

1. **預先載入集合時，把「單一查詢或分開查」當成必須寫下的決定**，不要用預設值。主表有寬欄位或集合可能很大時用分開查；只要部分欄位時用投影。
2. **分開查配分頁／Take 時排序必須唯一**：明細查詢會重新套用排序與筆數限制，排序有平手時可能挑到另一批主表，造成某些主表沒有明細。
3. **用機械檢查擋住「沒寫決定」**：掃描每個預先載入集合的查詢，要求明寫分開或單一查詢；現有違規記成只能變少的 baseline。
4. **測試要斷言 SQL 形狀，而不是只看結果正確**：結果在小資料下永遠正確，形狀才會暴露放大。

#### Agent Action

- 看到「預先載入集合」就先問：主表有沒有寬欄位？集合最多多大？然後明寫分開查或單一查詢。
- 診斷「大單特別慢」時，先看實際產生的 SQL 與傳輸量，再考慮快取或改寫成手寫 SQL。
- 不要在沒有量測的情況下把它當成「資料庫太慢」而去調參數或加硬體。

#### Goal / Action / Validation

- Goal: 讓寬欄位只傳一次，載入量不再隨明細數線性放大。
- Action: 預先載入集合的查詢改為分開查（或投影），並加上只能變少的機械檢查。
- Validation or reference source: 修改前後各跑一次 SQL 形狀斷言：修改前「寬欄位與明細表出現在同一條 SQL」成立（紅），修改後不成立（綠）。

#### Applies When

- ORM 預先載入一對多集合，且主表有大欄位或集合可能很大。
- 讀取發生在交易或鎖內，延遲會擴散到其他請求。

#### Does Not Apply When

- 只預先載入多對一／一對一的參考，不會產生重複列。
- 主表很窄、集合很小且有上限；此時單一查詢的一次往返反而較省。
- 需要在沒有交易的情況下取得主表與明細的一致快照（分開查是多條 SQL，之間可能有其他寫入）；此時要包交易或改投影。

#### Validation

在測試中記錄 ORM 送出的每條 SQL，斷言寬欄位不與明細表同時出現；並在修改前的程式上跑一次確認會紅。

#### Promotion Target

- `analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md`

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- 已在 `analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md` 新增「資料存取放大」一節並反向連結本條。
- 已更新 `feedback/history/development-guidance/common/README.md` 索引列。
- 依 reusable-guidance-boundary 檢查：本條只保留機制與方法，具體數字、表名與模組留在專案文件。

#### Transfer Contract

- Inputs: ORM 預先載入一對多集合；主表含寬欄位或集合大小沒有上限。
- Mechanism: 單一 JOIN 查詢把主表每一欄複製到每一列明細，傳輸與反序列化量等於寬欄位大小乘以明細數。
- Decision: 主表有寬欄位或集合可能很大 → 分開查或投影；主表窄且集合小 → 單一查詢可接受，但仍明寫。
- Verification: 記錄實際 SQL，若寬欄位與明細表出現在同一條 SQL 即為放大；改寫後該斷言應不成立，且修改前的程式會讓斷言變紅。
- Counterexample: 只載入多對一參考、或需要無交易下的一致快照時，分開查不是正確答案。
- Transfer case: 任何 ORM（例如以 eager loading 載入訂單與訂單明細、文章與留言）且主表帶大型序列化欄位的系統，都可用同一斷言檢查。

#### Intelligence Review

- Decision: method-only
- Reason: 增量是效能缺陷的偵測與修法操作，最適合補進既有的效能缺陷解剖分析；單一專案證據不足以建立新的 intelligence atom。
- Target: analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md

#### Abstraction Check

- Swap-project test: PASS — 任何使用 ORM 預先載入集合、且主表有寬欄位的系統都會出現同一放大。
- Project evidence kept in: `<PROJECT_ROOT>/docs/backend/query-caching.md`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
