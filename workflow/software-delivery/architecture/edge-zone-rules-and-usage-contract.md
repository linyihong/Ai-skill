# Edge：區域規則變更與用量驗證契約

> Architecture 薄章。邊緣 WAF／限流／Cache Rule 的變更方式，以及如何用用量拆帳驗證「省到的是 invocation，不是誤傷」。
> 總索引：[`edge-worker-cdn-cost-playbook.md`](edge-worker-cdn-cost-playbook.md)。平台腳本留在 `<PROJECT_ROOT>`；本檔只寫契約。
> Deploy／purge 讀回：[`edge-deploy-purge-readback.md`](edge-deploy-purge-readback.md)。

## 規則變更契約

1. **冪等 upsert**：以穩定 `description`／expression 識別「本專案的規則」；更新時 **保留 siblings**，禁止整份 ruleset 盲覆蓋。
2. **Dashboard 後備**：token 缺權限時腳本必須印出可手動建立的 expression／phase／action——不可靜默失敗裝成功。
3. **Token 最小權限表**：文件列出 Zone／Account 需要的能力（WAF、Rate Limit、Cache Purge、Analytics Read…），與各腳本對照。
4. **Observe → enforce（限流）**：確認 SCRAPE（或等價判定）再 Block；提供 `--force` 須寫清風險。
5. **Probe 預設不可卸生產 Block：** 狀態檢查／定時 probe＝**唯讀**（不改 `enabled`）。顯式 `--observe`／`--disable` 才允許冷卻卸規則。預設「先 disable 再 probe」會在例行檢查時打開刮取。一區一條共用 rate-limit 時，卸規則＝同時打開金鑰路徑與管理探測。
6. **由窄到寬**：假路徑／無意義 URI → 窄 AND（壞 UA **且** 無裝置 cookie）→ 再收緊閾值。不要一開始對全部 `/api/*` 限流。

## 方案限制當成設計輸入

邊緣產品能力是**設計約束**，不是事後抱怨：

| 常見限制 | 設計含義 |
| --- | --- |
| Zone **只能一條** rate-limit 規則 | 合併 expression（金鑰路徑＋管理探測等）；不要開第二條幻想 |
| 規則語言禁 `matches`／正則（Free／低階） | 用 `contains`、長度、精確相等；在腳本註解寫明 |
| Rate-limit **period** 僅允許短窗（如 10s） | 閾值用「每短窗 N 次」，不要抄 60s 文件當可部署 |
| WAF／限流條數或 phase 配額 | 優先假路徑與窄 AND；寬規則排後面或放棄 |
| Analytics／GraphQL 延遲與取樣 | 用量拆帳用固定視窗對照，不拿單分鐘毛刺當 enforce 依據 |

Agent 提案前先查：本 zone／方案實際允許什麼；失敗時把平台錯誤當輸入改寫 expression，而不是重複提交同一規則。

## 用量拆帳契約

報告（腳本或手查）至少能分開：

| 維度 | 用途 |
| --- | --- |
| 路徑族 | SPA／公開 API／金鑰／媒體／管理 |
| 狀態 | 業務 2xx vs 閘道 403 vs 邊緣 429／WAF Block |
| UA／IP（可選快照） | 刮取歸因；**gitignore** 原始 IP 清單，不進共用庫 |
| Cache status | HIT／MISS／BYPASS／none——確認 Assets／CDN 是否生效 |

**通過標準（方向性）：** 邊緣 Block／429 上升且 **Worker／script 請求**下降（或至少不再被刮取主導）；業務 2xx 穩定；抽樣：壞 UA→邊緣拒、好 UA 無 cookie→Worker 閘道、有效裝置憑證→業務路徑。

**zone 403 ≠ Worker 計費：** 同一路徑上，邊緣 WAF Block 與 Worker 空 body 閘道在 zone 分析裡常都記成 403。zone 路徑 403 可以遠高於 **Worker 請求總量**——此時多數 403 已死在邊緣。解讀「還在燒 Worker」必須用 script／Worker 用量校準，不能只看 zone 閘道 403。

Deploy 後：長 `s-maxage` 必須搭配 **purge 或 content-hash**（見 deploy 讀回薄章）。

## 狀態 0 與查詢窗

儀表板或分析裡的 **0** 必須先分欄，不可直接當成 origin 故障或已省量：

| 欄位 | 0 通常含義 | 正確動作 |
| --- | --- | --- |
| **Origin status** | 邊緣沒向傳統 origin 要到 HTTP：cache HIT、Worker／Assets 處理、WAF 擋下都常見 | 對照 **edge status** 與 cache；origin 0 本身不是故障 |
| **Edge status** | 訪客實際拿到的狀態；正常站不應大量為 0 | 若 edge 也是 0，才查中斷／平台異常 |
| **Worker／script status** | 請求未完成：逾時、客戶端 abort、未捕捉例外 | 查 live fallback、fail-fast、未快取金鑰；見連線薄章 |

**24h 總量：** 分析查詢若帶**分鐘維度**，平台常有列數上限。被截斷的分鐘列加總會低估用量。報總量時改用不分分鐘的查詢，或分段加總並寫明未觸及上限。

**抽樣探針：** 過 bot-gate 的業務路徑要用完整瀏覽器 UA＋裝置 cookie（或同等憑證）。短 UA／無 cookie 的 403 只證明閘道，不證明業務失敗。

細節 lesson：[`2026-12-16_140801-origin-status-zero-and-usage-query-traps.md`](../../../feedback/history/development-guidance/common/2026-12-16_140801-origin-status-zero-and-usage-query-traps.md)。

## 用量歸因（限流／加規則前必做）

Zone 總圖「很多請求／很多 404／同 URL 狂 POST」**不能**直接換成限流提案。先填歸因，再決定動哪一層：

| 常見主峰 | 通常含義 | 正確動作 |
| --- | --- | --- |
| `POST` 平台保留路徑（如 `/cdn-cgi/*` RUM）且多為 204 | Web Analytics／Browser Insights；**不進 Worker** | 關平台分析或接受；**不要**佔 rate-limit 槽 |
| 媒體／物件 **CDN host** 上 404 | 死鏈、缺物化、探針；不算店面 script | 物化／可見性／死鏈治理；不限流店面 Worker |
| Cache API／內部 purge 噪音 | 非 eyeball | 用量腳本過濾 `requestSource`；不當刮取 |
| 店面 Worker 路徑上同 IP 短窗 403／429 暴衝 | 可能 SCRAPE | observe→enforce；合併進**唯一** rate-limit expression |
| 低量 GET 換 ID 404（已有 WAF／負向快取） | 輕探針 | 維持閘道＋neg-cache；不新開限流幻想 |
| SPA `sendBeacon` 打**自家** telemetry API | 產品計次（常有日／指紋 debounce） | 與平台 RUM 分列；改產品契約而非當 bot 限流 |

**稀缺槽規則：** 方案常只能一條 rate-limit → expression 只合併「已證實進 Worker 的刮取＋必要管理探測」。歸因後若主峰是 RUM／CDN，回覆「不限流」並指向上表，而不是湊一條 404 規則。

細節 lesson：[`2026-12-15_165801-zone-analytics-attribution-before-rate-limit.md`](../../../feedback/history/development-guidance/common/2026-12-15_165801-zone-analytics-attribution-before-rate-limit.md)。

## Agent checklist

```text
[ ] 變更腳本：冪等、保 siblings、失敗印手動步驟
[ ] 方案限制已查（條數／period／matches）；expression 可部署
[ ] 限流前：host×path×status 歸因（RUM／CDN／Worker 分列）
[ ] 限流：先 observe 再 enforce；未誤傷搜尋／播放等熱路徑；未把槽位燒在 RUM／CDN 404
[ ] 用量報告：2xx／403／429 分列；並用 Worker／script 總量校準 zone 403（勿把 WAF Block 全算成 Worker）
[ ] 限流腳本預設 probe 不 disable；讀回 `enabled` 與預期一致
[ ] 狀態 0 已分 origin／edge／script；24h 總量查詢未因分鐘列上限被截斷
[ ] 抽樣 curl／請求區分邊緣 Block vs Worker 空 body 閘道；業務探針帶過閘道 UA＋裝置憑證
[ ] 刮取快照不進 git；共用文件無 host／IP／token
```

## 不適用

- 無邊緣 WAF／限流產品、僅應用內 middleware（仍可做用量拆帳，略過 upsert 契約）。
- 純靜態托管、無 Worker invocation 帳單。

## Related feedback

- [Edge：zone 403≠Worker 計費；observe 勿誤卸限流；Worker-first 負向快取省不了 invoke](../../../feedback/history/development-guidance/common/2026-12-18_093500-edge-zone-403-vs-worker-and-ops-footguns.md)（candidate）
- [Origin status 0 與用量查詢窗：先分欄再下故障結論](../../../feedback/history/development-guidance/common/2026-12-16_140801-origin-status-zero-and-usage-query-traps.md)（candidate）
- [Zone 用量歸因先於限流；平台 RUM／CDN 404 不當 Worker 刮取](../../../feedback/history/development-guidance/common/2026-12-15_165801-zone-analytics-attribution-before-rate-limit.md)（candidate）
