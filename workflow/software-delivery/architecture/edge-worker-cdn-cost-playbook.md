# Edge Worker／CDN 成本與流量衛生 Playbook

> Software-delivery **architecture** 附篇：在 Workers／邊緣運算＋物件 CDN 上，把「可公開靜態」與「必須進 Worker」拆開，先量測再砍計費呼叫與髒流量。
> 與 [`architecture-minimality-principle.md`](architecture-minimality-principle.md) 同向：少做多餘 edge 呼叫，不是先加更重平台。
> Edge **SQL 配額**（rows read／written）另見 feedback：[Edge SQL 配額：hot／full 分離與 cache 預熱](../../../feedback/history/development-guidance/common/2026-12-15_093500-edge-sql-quota-cut-hot-full-cache-warm.md)。本篇主攻 **Worker 呼叫量、CDN HIT、邊緣擋髒流量**。

## 何時啟用

Agent 或人類在下列情境應先讀本篇再動手：

- 首次在 edge Worker 上掛 SPA／API／媒體代理，或喊「省 Worker／省 CDN／403 太多」
- 儀表板顯示大量 4xx，但業務 2xx 其實很少
- 準備把「封面／目錄 JSON」丟公開 CDN，同時還有金鑰／登入／裝置閘道
- 已有 bot-gate 仍看到夜間同 IP 狂刷，Worker 請求曲線不降

## 分層模型（先畫再砍）

| 層 | 適合放什麼 | 計費／風險 |
| --- | --- | --- |
| **物件／媒體 CDN** | 封面、明文媒體、公開 catalog／ranks JSON、hashed 前端 bundle | 邊緣 HIT；**不可**放 AES key、內部 JSON、需登入內容 |
| **平台 Static Assets**（Worker 綁定的 SPA 產物） | HTML shell、`/assets/*` | 可 **Assets-first**（不進 Worker script）；deploy 後要能 purge 或版本化 |
| **Worker** | 需鑑權／動態／DB／金鑰下發／寫入 | **每次進 script 通常計 invocation**；bot-gate 回 403 **仍計費** |
| **邊緣 WAF／Rate Limit** | 假路徑、空／工具 UA、同 IP 狂刷 | Block／429 可在進 Worker **前**結束（方案與配額依平台） |

錯誤心智模型：

1. 「封面能丟 CDN → 金鑰也能丟」——金鑰／裝置閘道必須留在 Worker（或更內層）。
2. 「SPA 還走 Worker 是正常的」——HTML 導航若 `run_worker_first = /*`，開頁就燒 invocation；靜態殼應優先 Assets／CDN。
3. 「403 很多＝防護有效就好」——Worker 內 403 仍是髒流量帳單；要壓的是 **進 Worker 之前** 的 Block／429。
4. 「限流開到越嚴越好」——先 SCRAPE 判定再 enforce；過嚴會誤傷行動瀏覽器與弱 UA。**例行 probe 不可預設卸掉已 armed 的 Block。**
5. 「zone 金鑰路徑 403 很大＝Worker 還在狂燒」——zone 403 常混入邊緣 WAF Block；必須用 **Worker／script 請求總量**校準。
6. 「對 bot-gate 403 做反向快取就能只計一次 Worker」——Worker-first 下每次仍進 script；閘道 403 本身幾乎無後端成本。省 invoke 靠邊緣擋，不靠 403 負向快取（且 URL 鍵有誤傷無 cookie 合法客戶端的風險）。

## 建議執行順序

1. **量測拆帳**
   - Worker 總請求／分鐘 vs 路徑族（SPA HTML、公開 API、金鑰／媒體、管理）。
   - 同一路徑分開：**業務 2xx**、**閘道 403**、**邊緣 429／WAF Block**。
   - 403 top UA／top IP；「Unknown／空 UA」占比高 → 優先邊緣擋，不是加業務邏輯。

2. **公開讀搬出 Worker**
   - Catalog／封面／playlist（已改寫過的）→ 媒體 CDN；前端 CDN 優先、Worker 僅 fallback。
   - 內部前綴若與公開桶同域：上線前必須有 **邊緣 deny**（Custom Rule），再綁自訂域名。

3. **SPA Assets-first**
   - `run_worker_first`（或同等）**只**涵蓋 `/api`、`/data`、`/media` 等必須進 script 的前綴。
   - HTML／hashed assets 由 Assets 服務；用 `_headers`（或同等）設 `s-maxage`（殼可數十分鐘～一小時），**deploy 必 purge**（或 content-hash URL）。
   - 裝置 cookie 由 SPA 啟動時寫入；API 仍做 bot-gate——不要假設 HTML challenge 仍會跑（Assets-first 後常不跑）。

4. **金鑰／敏感 API 留在 Worker**
   - 短邊緣 TTL 可減少重複 Hyperdrive／源站讀；**不要**為了省呼叫把金鑰物件化到公開 CDN。
   - Playlist 可上 CDN，但 `EXT-X-KEY` 應指向**同源 Worker** 金鑰路徑。
   - Live 查庫／fallback 必須 fail-fast；失敗 `no-store`。健康檢查或快取金鑰 HIT 不能當成 connector 已恢復（見連線薄章）。
   - 封面卸載後剩餘用量先查 302 TTL 與壞密文，不要假設「還沒轉換」（見物化分界）。

5. **髒流量邊緣擋（由窄到寬）**
   - **假路徑／百分號編碼**（真實客戶端不會發）→ WAF Block。
   - **同 IP 限流**：observe → 確認 SCRAPE → enforce；注意方案常 **只能一條** rate-limit 規則，需合併 expression。
   - **窄 WAF**：空／工具 UA **且** 無裝置 cookie（AND）；不要一刀切「分析分類 = Unknown」。
   - 平台若禁 `matches` 正則，改用 `contains`／長度條件（Free／低階常見限制）。

6. **再收斂**
   - 隔夜對照：金鑰路徑上 403 是否降、429／WAF 是否升、業務 200 是否穩定。
   - 403 仍 > 200 且幾乎全是壞 UA 時，才考慮再收緊限流閾值——並記錄誤傷風險。

## Agent checklist（可複製）

```text
[ ] 已分開：Worker 計費呼叫 vs 邊緣 Block/429 vs 業務 2xx（zone 403 已用 Worker 總量校準）
[ ] 公開靜態／JSON 是否已（或可）走物件 CDN；內部前綴是否有邊緣 deny
[ ] SPA：Assets-first？HTML Cache-Control + deploy purge？
[ ] 金鑰／登入／裝置閘道是否仍只經 Worker（未進公開 CDN）
[ ] 刮取：假路徑 WAF？rate-limit probe→enforce（probe 不誤卸）？窄 UA+cookie AND？
[ ] 限流前歸因：平台 RUM／CDN 404／Worker 刮取已分列？（見 zone 契約「用量歸因」）
[ ] 未把「bot-gate 403 負向快取」當省 invocation 主方案
[ ] 狀態 0 已分 origin／script；24h 總量查詢未被分鐘列上限截斷？
[ ] Live fallback fail-fast＋失敗 no-store？恢復是否打過未快取路徑？
[ ] 第一方統計：寫入拒爬蟲＋同步標記＋後台預設排除？（閘道≠統計已乾淨）
[ ] 文件／ops 腳本：冪等 upsert、手動 Dashboard 後備、勿寫 secrets 進 git
[ ] 驗證：部署後抽樣 curl（壞 UA→邊緣 403；好 UA 無 cookie→Worker 閘道；帶 cookie→業務路徑）
```

## 附錄：裝置／UA 閘道（Bot-gate）與 Assets-first

主題歸本 playbook（流量衛生），不另開大章。

| 層 | 行為 |
| --- | --- |
| **壞／空／工具 UA** | Worker 可硬拒（空 body 403）——**仍計 invocation**；大宗應再加邊緣 WAF |
| **裝置 cookie／指紋** | API／資料路徑缺 cookie → 拒；SPA 啟動時寫入 |
| **Assets-first 之後** | HTML **不再**跑 Worker，首次 visit 的「HTML JS challenge」常失效；不要當唯一防線 |
| **邊緣窄規則** | 壞 UA **且** 無 cookie（AND）才 Block；好 UA 無 cookie 仍可落到 Worker 閘道 |

與 [`edge-zone-rules-and-usage-contract.md`](edge-zone-rules-and-usage-contract.md) 的「由窄到寬」一致：先假路徑與 AND，再考慮收緊限流。

## 配套薄章（依任務開）

| 任務 | 文件 |
| --- | --- |
| 綁公開 CDN／內部前綴是否洩漏 | [`edge-cdn-visibility-gate.md`](edge-cdn-visibility-gate.md) |
| DB→物件物化、讀 CDN、密鑰不進公開 JSON；衍生物／URL 改寫 | [`edge-cdn-materialize-read-write-boundary.md`](edge-cdn-materialize-read-write-boundary.md) |
| WAF／限流怎麼改、方案限制、用量怎麼驗 | [`edge-zone-rules-and-usage-contract.md`](edge-zone-rules-and-usage-contract.md) |
| Deploy＋purge／版本化讀回 | [`edge-deploy-purge-readback.md`](edge-deploy-purge-readback.md) |
| 機密／連線分層 | [`edge-secrets-and-connection-layering.md`](edge-secrets-and-connection-layering.md) |

## 與 SQL 配額篇的關係

| 主題 | 文件 |
| --- | --- |
| D1／serverless SQL rows 配額、hot／full、cache 預熱 | [feedback lesson](../../../feedback/history/development-guidance/common/2026-12-15_093500-edge-sql-quota-cut-hot-full-cache-warm.md) |
| Worker invocation、CDN、WAF／限流、SPA Assets-first | **本 playbook** |
| 少做多餘架構 | [`architecture-minimality-principle.md`](architecture-minimality-principle.md) |

兩者常同時出現在同一 edge 站：先把讀寫 SQL 與公開靜態拆開，再砍「進 Worker 的髒 HTML／API」。

## Related feedback

- [Edge：zone 403≠Worker 計費；observe 勿誤卸限流；Worker-first 負向快取省不了 invoke](../../../feedback/history/development-guidance/common/2026-12-18_093500-edge-zone-403-vs-worker-and-ops-footguns.md)（candidate）
- [Origin status 0 與用量查詢窗：先分欄再下故障結論](../../../feedback/history/development-guidance/common/2026-12-16_140801-origin-status-zero-and-usage-query-traps.md)（candidate）
- [託管連線假綠：binding／CDN／快取金鑰都不能證明 live 路徑](../../../feedback/history/development-guidance/common/2026-12-16_140802-managed-db-connector-false-green.md)（candidate）
- [CDN 卸載後剩餘 Worker 命中：轉址 TTL、密文完整性、未快取金鑰](../../../feedback/history/development-guidance/common/2026-12-16_140803-cdn-offload-leftover-worker-hits.md)（candidate）
- [Zone 用量歸因先於限流；平台 RUM／CDN 404 不當 Worker 刮取](../../../feedback/history/development-guidance/common/2026-12-15_165801-zone-analytics-attribution-before-rate-limit.md)（candidate）
- [訪問／播放統計剔爬蟲要寫入＋同步＋讀取三層](../../../feedback/history/development-guidance/common/2026-12-15_165815-telemetry-stats-bot-exclusion-multi-layer.md)（candidate）
- [Edge：補齊 deploy／secrets；中價值依主題併入](../../../feedback/history/development-guidance/common/2026-12-15_100109-edge-deploy-secrets-and-theme-merges.md)（candidate）
- [Edge CDN：可見性閘、物化分界、區域規則／用量契約](../../../feedback/history/development-guidance/common/2026-12-15_094721-edge-cdn-visibility-materialize-zone-ops-contracts.md)（candidate）
- [Edge Worker／CDN：先拆層再砍 invocation；403 髒流量邊緣擋](../../../feedback/history/development-guidance/common/2026-12-15_093925-edge-worker-cdn-invocation-cost-playbook.md)（candidate）
- [Edge SQL 配額：hot／full 分離與 cache 預熱](../../../feedback/history/development-guidance/common/2026-12-15_093500-edge-sql-quota-cut-hot-full-cache-warm.md)（candidate）
