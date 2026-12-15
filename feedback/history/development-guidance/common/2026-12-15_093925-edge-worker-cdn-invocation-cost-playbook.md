> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-15 - Edge Worker／CDN：先拆層再砍 invocation；403 髒流量邊緣擋

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。本次來自單一 Workers＋物件 CDN 站點的首次 edge 開發與省流量改造，不構成第二個專案的實測。

#### One-line Summary

在 edge Worker 上先把「公開靜態／SPA 殼／金鑰 API／髒流量」分層；SPA 與目錄走 Assets／CDN，金鑰與閘道留 Worker；Worker 內 403 仍計費，要用邊緣 WAF／限流在進 script 前擋，並分開量測業務 2xx 與閘道 4xx。

#### Human Explanation

第一次做 Worker＋CDN 時，常見把「能靜態的」和「必須動態的」混在同一條 Worker-first 路徑上，再被夜間刮取的空 body 403 嚇到——卻以為防護已經夠了。實際上：

1. **封面／catalog JSON 能上公開 CDN，AES 金鑰不能。** 媒體 CDN 省的是讀放大；金鑰路徑省的是「重複合法讀」與「擋住非法讀進 Worker」。
2. **SPA HTML 若 `run_worker_first` 涵蓋 `/*`，每次開頁都計 Worker。** Assets-first（只讓 `/api`／`/data`／`/media` 進 script）＋長一點的 `s-maxage`＋deploy purge，才能把殼變成邊緣 HIT。
3. **Bot-gate 403 仍計 invocation。** 要壓帳單，靠邊緣 Rate Limit（429）與 WAF Block；限流前先 observe，避免誤傷。
4. **狀態碼要拆帳。** 同一金鑰路徑上 429≫403≫200 可能是健康的「髒流量被邊緣吃掉」；只看「403 很多」會誤判。
5. **窄規則優於寬規則。** 「空／工具 UA **且** 無裝置 cookie」比「凡 Unknown 就擋」安全；平台若禁止 `matches`，用 `contains`／長度即可。

#### Trigger

- 首次或早期在 Workers／同類邊緣上同時掛 SPA、公開 JSON／媒體、金鑰或裝置閘道。
- Worker 請求曲線高，但大量是 403／刮取；或 SPA 導航占比異常。
- 討論「能不能像封面一樣把 X 丟 CDN」——需先判斷 X 是否可公開。
- 已有 bot-gate，夜間同 IP 仍把 403 燒過業務 200。

#### Evidence

- Tool: 平台 Worker 用量／zone GraphQL（路徑、status、UA、IP、cache status）；部署後抽樣請求頭（邊緣 Block vs Worker 空 body 閘道）。
- Sanitized excerpt: 金鑰路徑上邊緣 429 可遠高於 Worker 403；Assets-first 後 HTML 可帶長 `s-maxage` 且 `cf-cache-status` 可 HIT；窄 UA＋無 cookie 規則可對工具 UA 回邊緣 403、對正常瀏覽器 UA 仍落到 Worker 閘道。
- Evidence path: `<PROJECT_ROOT>/docs/` 中 worker／CDN／token 權限與 ops 綁定腳本說明；不複製 zone id、hostname、IP 清單或原始帳單。

#### Generalized Lesson

1. **先畫四層：** 物件 CDN｜Static Assets｜Worker｜邊緣 WAF／限流；每類資源只放一層。
2. **可公開才上 CDN；** 金鑰、內部前綴、登入態永不進公開桶；同域公開前先邊緣 deny 內部路徑。
3. **SPA 預設 Assets-first；** Worker-first 只留給必須跑閘道／DB 的前綴；HTML 用 headers 設邊緣 TTL，**deploy 必 purge**。
4. **裝置指紋：** SPA 啟動寫 cookie；API 仍閘道。Assets-first 後不要依賴「首次 HTML JS challenge」當唯一防線。
5. **髒流量：** 假路徑／編碼詭異 URI → WAF；同 IP 狂刷 → observe→enforce 限流（注意方案規則條數上限）；空／工具 UA **且** 無 cookie → 窄 WAF（AND）。
6. **量測：** 分開業務 2xx、Worker 閘道 403、邊緣 429／Block；優化目標是「403＜業務 200」或「403 趨近 0」，不是消滅所有 4xx。
7. **文件與腳本：** 邊緣規則冪等 upsert、Dashboard 後備、權限表；ops 快照可 gitignore，不把刮取 IP 當可重用知識寫進共用庫。

#### Agent Action

下次做 edge Worker／CDN 或「省 Worker 流量」時：

1. 先讀 workflow [`edge-worker-cdn-cost-playbook.md`](../../../../workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md) checklist。
2. 問清：這份資源可公開嗎？進 Worker 的原因是鑑權、動態，還是歷史上「全都 Worker-first」？
3. 提案順序：公開讀→CDN／Assets → 金鑰留 Worker → 量測拆帳 → 假路徑 WAF → 限流 observe→enforce → 窄 UA+cookie → 再考慮收緊閾值。
4. 不要建議把金鑰物件化到公開 CDN；不要在未 observe 時把限流打到全部 `/api/*`。
5. SQL 配額問題改走 [edge SQL lesson](./2026-12-15_093500-edge-sql-quota-cut-hot-full-cache-warm.md)，不要和 invocation 混成一個「再砍一點」口號。

#### Goal / Action / Validation

- Goal: 在不削弱金鑰／裝置閘道的前提下，降低可避免的 Worker invocation，並讓髒流量盡量死在邊緣。
- Action: 依 Generalized Lesson 拆層、Assets-first、邊緣擋假路徑／狂刷／窄壞 UA，並維持業務金鑰路徑可用。
- Validation or reference source: 部署後用量報告中金鑰路徑 429／WAF 上升、Worker 403 下降；HTML 響應帶預期 `s-maxage`；抽樣壞 UA→邊緣頁、好 UA 無 cookie→Worker 空 body 閘道。

#### Applies When

- Edge Worker（或同等）同時服務 SPA／靜態與需鑑權 API，且有公開物件 CDN 或可綁定 Assets。
- 有配額或成本壓力來自 **invocation** 或邊緣讀，而非（僅）SQL rows。

#### Does Not Apply When

- 純 SSR／每請求必須跑應用邏輯、無法 Assets-first 的架構（仍可參考 CDN 與限流，但不套 SPA 殼策略）。
- 無公開面、全站私有、且 invocation 成本可忽略。
- 問題主因是 serverless SQL rows——改用 SQL 配額 lesson。

#### Validation

- Checklist 勾選後有「改造前／後」路徑狀態碼對照（可留在專案 docs）。
- 故意用工具 UA 無 cookie 打金鑰路徑 → 邊緣 Block；帶瀏覽器 UA 無 cookie → Worker 閘道；帶有效裝置 cookie → 業務回應（200／404 等，非空 body 閘道）。
- Deploy 後 HTML 不快取到無法更新（purge 或 hash 驗證）。

#### Promotion Target

- `workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md`（本輪已建立 method playbook）
- `workflow/software-delivery/architecture/architecture-minimality-principle.md`（反向 Related）
- 姊妹篇：`2026-12-15_093500-edge-sql-quota-cut-hot-full-cache-warm.md`

#### Promotion Record

尚未標 `promoted` status；method 正文已寫入 playbook，lesson 維持 candidate 至第二專案複用驗證。

#### Required Linked Updates

- 已新增 [`edge-worker-cdn-cost-playbook.md`](../../../../workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md)。
- 已更新本分類 [`README.md`](README.md) 索引列。
- 已更新 [`architecture/README.md`](../../../../workflow/software-delivery/architecture/README.md) 與 [`architecture-minimality-principle.md`](../../../../workflow/software-delivery/architecture/architecture-minimality-principle.md) Related。
- 專案證據與 hostname／IP 留在 `<PROJECT_ROOT>/docs/`，不進本檔。

#### Transfer Contract

- Inputs: Worker／邊緣用量（路徑、status、UA、IP）、資源可否公開、SPA 路由是否 Worker-first、是否已有限流／WAF 配額
- Mechanism: Worker-first 與閘道 403 把開頁／刮取算進 invocation；公開靜態與 SPA 殼可在 Assets／CDN HIT；邊緣 Block／429 在 script 前結束
- Decision: 可公開→CDN／Assets；敏感→Worker；髒流量由窄到寬邊緣擋；先量測拆帳再收緊
- Verification: 403 下降且業務 200 穩定；抽樣區分邊緣 Block vs Worker 閘道；HTML `s-maxage`＋purge 後可見新版
- Counterexample: 每請求必須 SSR／強一致動態殼；或成本幾乎全在 SQL rows 而非 invocation
- Transfer case: 任何「邊緣 Worker 掛 SPA＋公開媒體 CDN＋少數敏感 API」的站點（不限單一雲廠商）

#### Intelligence Review

- Decision: method-only
- Reason: 可操作的分層與邊緣衛生次序，承接 architecture minimality；已落 playbook，暫不另建 economics atom。
- Target: workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md
- Revisit: 第二個獨立 edge Worker＋CDN 專案套用後，可將 lesson 升 validated，並視需要抽更短 checklist 進 intake。
- Discovery: not applicable (method-only)

#### Abstraction Check

- Swap-project test: PASS — 拿掉具體站名與路徑後，「公開靜態／SPA 殼／敏感 API／邊緣擋髒流量」四層與量測拆帳、窄 AND 規則仍適用其他 Worker＋CDN 專案。
- Project evidence kept in: `<PROJECT_ROOT>/docs/`（worker／CDN／ops 用量說明）
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
