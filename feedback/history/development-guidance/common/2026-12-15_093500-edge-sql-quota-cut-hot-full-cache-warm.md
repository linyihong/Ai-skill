> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-15 - Edge SQL 配額：先量測再砍；hot／full 分離；快取要對齊同步節拍

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。本次來自單一 Workers／serverless SQL 專案的觀測與改造，不構成第二個專案的實測。

#### One-line Summary

在有每日 rows-read／rows-written 上限的 edge SQL 上，先用分析 API 分清 cron 寫入與訪客讀取；事件進 append-only 分析流、定時彙總進 SQL；熱路徑只碰活躍 key、裝置元資料延到全日對帳；統計快取要「寫入預熱」而不是每次 sync 全清。

#### Human Explanation

Serverless SQL（例如 Cloudflare D1 Free）常以「每日 rows read／rows written」計費或硬限。儀表板上「每 15／30 分鐘穩定一階」看起來很平，並不代表用量剛好——那通常是定時任務把同一 lookback 窗重寫一次。常見誤判：

1. 以為「查詢下降＝寫入也下降」——讀掃與寫 upsert 是不同槓桿。
2. 以為「已有 Cache API」就夠——若每次彙總結束都 blanket evict，快取對配額幾乎無效。
3. 以為縮短 AE／分析 lookback 就能少寫——若仍用**部分視窗的合計覆寫全日列**，會把當日統計寫短。
4. 以為 `ON CONFLICT DO UPDATE` 很便宜——無變更仍可能計 rows written；N 次 `COUNT(*)` 無 index 更會爆 rows read。

實務上應把「訪客熱路徑」「定時彙總」「管理後台讀取」三條線分開設計與量測。

#### Trigger

- Edge／Workers 專案開始把計數、造訪、搜尋索引寫進 serverless SQL，Free／配額告警或日曲線陡升。
- Dashboard 上 rows written 呈固定步階（對齊 cron），或 rows read 遠高於業務 QPS。
- 已把讀路徑搬到物件儲存／CDN，但 SQL 寫入或管理 API 讀取仍在燒配額。
- 準備做「再砍流量／配額」卻不知道先動讀還是寫。

#### Evidence

- Tool: 平台 GraphQL／Analytics（按日／小時的 `rowsRead`、`rowsWritten`、`readQueries`、`writeQueries`）；Worker cron log；管理後台統計 Cache API。
- Sanitized excerpt: 全日重寫 lookback 可使每 tick 寫入達數千列、讀取達千萬級；拿掉 per-key 無 index `COUNT`、改 hot 只處理短窗活躍 key、sync 後預熱而非 evict 後，讀寫可掉一個數量級以上（具體數字留專案）。
- Evidence path: `<PROJECT_ROOT>/docs/` 中 worker／media／stats 同步說明與 ops 用量腳本輸出；不複製帳號、DB id、hostname 或原始帳單。

#### Generalized Lesson

1. **先量測再砍。** 分開看 rows read vs rows written、writeQueries vs rowsWritten、cron 尖峰 vs 訪客路徑。Flat step ≈ 定時重寫，不是「健康穩定」。
2. **事件與彙總分層。** 高頻訪客事件寫 append-only 分析資料集（或同等物）；SQL 只收定時彙總。禁止「每次 play／visit 直接 D1 upsert」當預設。
3. **讀路徑優先物件儲存／CDN。** 搜尋／目錄／地圖等公開讀若已有 JSON／snapshot，預設關閉 SQL dual-write；需要時再 opt-in。
4. **熱／全日兩檔同步。**
   - **hot**（例如每 30 分）：只發現近一個同步週期＋緩衝內活躍的 key；對這些 key 用**完整日／多日 AE 聚合**覆寫事實表（device-day、video-daily），避免部分視窗合計覆寫全日。
   - **full**（每日一次）：2 日（或專案 lookback）全集對帳、校正衍生欄位。
5. **回訪實體元資料可延後。** hot 對裝置／使用者主檔可「只 INSERT 新實體」；last_seen／UA 等回訪更新放到 full。若後台「今日上線」列表仍靠 last_seen，會失真——應改 join **當日事實表**（device-day）。
6. **禁止熱路徑 N×全表 COUNT／`substr` 日匹配。** 用 PK／index 查既有 key；日界用 ISO range；`visit_days` 等用增量 `+= 1`，full 再 COUNT 校正。
7. **快取對齊同步節拍。** 管理統計 Cache TTL ≈ sync 間隔；sync 成功後 **write 預熱**常用 key，不要 blanket evict。訪客播放數等短 TTL edge cache 可保留，但不要長過「剛計次」可接受的體感太多。**Cache API 是 per-Worker：** 店面 cron 寫入的 `caches.default` 餵不到管理 Worker 的 GET——預熱必須打在**服務該讀路徑的 Worker**（同進程 put，或 service binding／內部 warm API）。
8. **略過無變更寫入。** Upsert 加 `IS DISTINCT FROM`（或先讀再決定 batch）；無活躍 key 的 hot tick 應 early-return 0 write。
9. **產品文案跟節拍。** 後台「約 N 分更新」必須等於實際 cron；改頻率就要改 UI／文件／cache TTL。
10. **Bot／無指紋流量。** 缺 UA 或裝置 cookie 的爬蟲會放大無意義讀寫；edge 可對工具型 UA 硬拒、對缺裝置 id 的 HTML 用 JS challenge——但這是流量衛生，不能代替上述配額設計。

#### Agent Action

下次在 Workers／D1／R2（或同類 edge SQL＋物件儲存）專案喊「省流量／省配額」時：

1. 先拉近 2–3 日 rowsRead／rowsWritten 與小時曲線，標出 cron 對齊的步階。
2. 列 visitor／cron／admin 三條路徑誰還碰 SQL。
3. 預設提案順序：停無用 dual-write → 修 cache evict → 拆 hot／full → 砍 N×COUNT → 再考慮降頻。
4. 改 sync 語意時同步改後台延遲文案與「上線」查詢依據。
5. 不要用部分時間窗合計覆寫全日列；不要宣稱 Free 額度「剛好」只因曲線平。

#### Goal / Action / Validation

- Goal: 在保留可接受統計延遲的前提下，把 edge SQL 日讀／日寫壓到配額內，且管理數字不因熱路徑優化而失真。
- Action: 依 Generalized Lesson 分層事件／彙總、hot／full、快取預熱與列表 join 事實表。
- Validation or reference source: 部署後比較小時 `writeQueries`／`rowsWritten` 與 hot tick log 的 upsert 數；管理「今日上線」與當日 uniques 應同量級；全日寫入遠低於改造前步階×tick 數。

#### Applies When

- 使用有每日 row 配額或昂貴 row 計費的 serverless SQL，且有定時彙總＋訪客讀寫。
- 公開讀已（或可）由物件儲存／CDN 承擔，SQL 主要服務管理／彙總。

#### Does Not Apply When

- SQL 本身是唯一即時讀寫庫且 SLA 要求秒級強一致計數（需別的架構，不是本條的 hot／full 延遲模型）。
- 已在付費方案且成本可忽略、且沒有配額硬限——仍可參考分層，但不必為 Free 額度優化。
- 純靜態站無分析彙總。

#### Validation

- 改造前後同一 UTC 日的 `rowsRead`／`rowsWritten`／`writeQueries` 對照表。
- hot 無活躍 key 時 log 顯示 0 upsert。
- 刻意製造「回訪同日再訪」：device-day 更新、devices 主檔不在 hot 被重寫；列表仍看得到（join 事實表）。
- 後台提示的分鐘數與 cron 一致。

#### Promotion Target

- `workflow/software-delivery/architecture/architecture-minimality-principle.md`（避免多餘 dual-write／重彙總）
- `workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md`（姊妹：Worker invocation／CDN／WAF；SQL 配額與 invocation 分開處理）
- `intelligence/engineering/economics/responsive-cost-curve.md`（成本壓力何時該早處理）

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- 已更新本分類 [`README.md`](README.md) 索引列。
- 已在 method-only 目標 [`architecture-minimality-principle.md`](../../../../workflow/software-delivery/architecture/architecture-minimality-principle.md) 加反向 Related feedback 連結。
- 專案證據與 ops 腳本留在 `<PROJECT_ROOT>/docs/`，不搬入共用庫。

#### Transfer Contract

- Inputs: 日／小時 row 配額指標、cron 排程、事件流 vs SQL 寫入點、管理統計讀取路徑與 cache 行為
- Mechanism: 定時全窗覆寫與無 index 的 per-key 掃描把穩定步階放大成配額爆衝；cache evict 把讀也打回 SQL
- Decision: 訪客事件→分析流；SQL←hot 活躍 key 全日聚合＋full 對帳；cache 預熱對齊 TTL；列表 join 事實表
- Verification: 小時 writeQueries／rowsWritten 下降且管理當日上線數不歸零；部分視窗覆寫會令當日合計回退（應避免）
- Counterexample: 需要秒級強一致計數的主庫路徑；或無 row 配額壓力的付費叢集
- Transfer case: 任何「edge 排程把分析事件彙總進有配額的 SQL、前台讀 CDN」的站點（不限單一雲廠商品牌）

#### Intelligence Review

- Decision: method-only
- Reason: 增量主要是可操作的配額／同步方法與驗證次序，尚不足以另建 economics atom；承接「少做多餘寫入／重算」的既有最小化原則。
- Target: workflow/software-delivery/architecture/architecture-minimality-principle.md
- Revisit: 第二個獨立 edge SQL 專案套用本 playbook 後，評估是否抽取 economics／delivery checklist。
- Discovery: not applicable (method-only)

#### Abstraction Check

- Swap-project test: PASS — 拿掉具體產品名與 DB 綁定後，「先量測 row 配額 → 事件與彙總分層 → hot／full → 禁部分窗覆寫全日 → cache 預熱而非 evict → 列表跟事實表」仍適用於其他 edge SQL 專案。
- Project evidence kept in: `<PROJECT_ROOT>/docs/`（worker／stats 同步與用量腳本輸出）
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
