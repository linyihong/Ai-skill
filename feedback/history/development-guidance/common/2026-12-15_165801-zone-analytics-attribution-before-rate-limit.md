> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-15 - Zone 用量歸因先於限流；平台 RUM／CDN 404 不當 Worker 刮取

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。由單一邊緣 Worker＋物件 CDN 站點的 zone GraphQL 歸因與限流決策抽象；第二專案套用前不升 validated。

#### One-line Summary

看到「同 URL 狂打／404 很多」時，先按 host×method×path 族×狀態×是否進 script 歸因；平台 `/cdn-cgi/*` RUM、媒體 CDN 404、Cache API 噪音與自家 telemetry beacon 都不是把唯一一條 rate-limit 規則燒在 404 上的理由。

#### Human Explanation

邊緣方案常 **只能一條** rate-limit。Ops／產品看到 zone 圖表裡高頻 POST 或 404，容易直覺「機器人在測、該限流」。實務上常見誤判：

1. **平台 Web Analytics／Browser Insights** 會對同源打 `POST /cdn-cgi/rum`（多為 204）。這條在邊緣結束，**不進 Worker**，也不在應用 repo 的 SPA 原始碼裡——卻常被當成「前端一直在打怪 API」。
2. **物件／媒體 CDN host 上的 404**（死鏈 m3u8、缺 catalog JSON、探針路徑）不算店面 Worker invocation。
3. **SPA 的 `navigator.sendBeacon`** 可能打的是自家訪問／事件 API（每日一次或 debounce），路徑與 RUM 不同；不要把 DevTools 裡所有 beacon 都當成 `/cdn-cgi/rum`。
4. **輕量 ID 枚舉 GET 404**（換資源 ID、量級每分鐘個位數）在已有 cookie／UA 閘道＋穩定 GET 負向快取時，ROI 遠低於金鑰路徑狂刷；不值得佔唯一限流槽。

限流槽應留給：**已證明會進 Worker 且帳單相關** 的刮取（例如敏感金鑰／裝置閘道路徑上的同 IP 短窗暴衝），並維持 observe→enforce。

#### Trigger

- 使用者或報表要求「對 404／同 URL POST 做流量限制」。
- Zone 分析裡 `POST` 量遠高於業務 API，或 404 看起來「一直有」。
- 爭論要不要為 blog／catalog 枚舉再開限流，而方案只允一條 rate-limit。
- 懷疑 SPA「在打奇怪路徑」，但 repo 搜不到該字串。

#### Evidence

- Tool: zone GraphQL／Adaptive 請求（host、method、path、status、UA、cache、requestSource）；對照 SPA／Assets 原始碼與線上 HTML 是否含平台 beacon script。
- Sanitized excerpt: 高頻 POST 可整段落在平台 RUM 路徑且 status 204；業務 404 可集中在 CDN host；店面 Worker 視窗仍 QUIET；應用 dist／src 無 RUM 字串。
- Evidence path: `<PROJECT_ROOT>/docs/` 中 worker／CDN／ops 用量說明；不複製 hostname、IP、token。

#### Generalized Lesson

1. **限流前歸因表（最低欄位）：** host 族（店面 Worker／管理／媒體 CDN／平台保留路徑）× method × path 族 × status × `requestSource`／cache × 是否計 script invocation。
2. **平台保留路徑**（如 `/cdn-cgi/*`）預設標「非應用、非 Worker」；要減少只能關平台 Web Analytics／Insights，不要對它 WAF／限流當刮取治。
3. **CDN host 4xx** 與 **Worker 閘道 4xx** 分列；前者不驅動「省 Worker」限流。
4. **同 URL POST：** 先對齊實際 path——平台 RUM、自家 telemetry、業務 mutate；再談 bot。
5. **稀缺 rate-limit 槽：** 優先合併「已證實進 Worker 的刮取路徑＋管理探測」；低量 GET 枚舉用既有 WAF／負向快取／observe，不新開規則幻想。
6. **SPA 疑雲：** repo＋線上 HTML／主 bundle 搜不到字串 → 當邊緣注入或平台功能，不要改業務 API「少打一點」來滅 RUM。

#### Agent Action

1. 先讀 [`edge-zone-rules-and-usage-contract.md`](../../../../workflow/software-delivery/architecture/edge-zone-rules-and-usage-contract.md) 用量歸因節，再讀 cost playbook。
2. 拉固定視窗 GraphQL：分開 RUM／CDN／Worker API；不要只看 zone「總請求」。
3. 使用者指「SPA 一直 POST」→ 對照 path；必要時 grep 應用與線上 HTML。
4. 未歸因前不提案「為 404 加限流」；歸因後若僅 RUM／CDN，說明不佔限流槽並給關閉平台分析的選項。
5. 真正 SCRAPE 且進 Worker → 既有 observe→enforce，合併進唯一規則 expression。

#### Goal / Action / Validation

- Goal: 避免把稀缺邊緣限流與工程時間浪費在非 Worker、非刮取流量上。
- Action: 固定視窗歸因 → 分類（平台／CDN／Worker 業務／Worker 閘道）→ 只對後兩類中的暴衝考慮 enforce。
- Validation or reference source: 歸因表可複核；限流 expression 不含純 RUM／純 CDN 404；關閉平台分析後 RUM POST 下降而業務 API 不變。

#### Applies When

- 有 zone／邊緣分析與可選 rate-limit，且 Worker（或同等）invocation 是成本關注點。
- 同時存在平台分析信標、公開 CDN、店面 API。

#### Does Not Apply When

- 無邊緣分析、限流全在應用層且無槽位限制。
- 已確認同 IP 對敏感 Worker 路徑短窗暴衝（直接走 SCRAPE→enforce，仍要 path 對）。

#### Validation

- 任抽一窗：RUM／CDN／Worker 路徑族計數可加總對上「看起來很多」的圖表主峰。
- 應用 repo 無 RUM 字串時，文件／回覆不得宣稱「是我們 SPA 業務碼在打」。

#### Promotion Target

- `workflow/software-delivery/architecture/edge-zone-rules-and-usage-contract.md`（本輪補「用量歸因」節）
- `workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md`（Related／checklist 交叉）
- 姊妹：`2026-12-15_093925-edge-worker-cdn-invocation-cost-playbook.md`、`2026-12-15_094721-edge-cdn-visibility-materialize-zone-ops-contracts.md`

#### Promotion Record

方法正文已寫入 zone 契約「用量歸因」節；lesson 維持 candidate 至第二專案複用。

#### Required Linked Updates

- 已更新 [`edge-zone-rules-and-usage-contract.md`](../../../../workflow/software-delivery/architecture/edge-zone-rules-and-usage-contract.md)。
- 已更新本分類 [`README.md`](README.md) 索引列。
- 專案證據留 `<PROJECT_ROOT>/docs/`，不進本檔。

#### Transfer Contract

- Inputs: zone 路徑／狀態／host 計數、方案 rate-limit 條數、應用是否含平台 beacon、CDN 是否獨立 host
- Mechanism: 平台 RUM 與 CDN 4xx 可主導 zone 圖表但不進 Worker；誤限流佔唯一槽位並誤傷敘事
- Decision: 先歸因再限流；RUM→關平台分析；CDN 404→物化／死鏈／可見性；Worker 刮取→合併進唯一 observe→enforce 規則
- Verification: 歸因表分列後主峰可解釋；限流 expression 對齊 Worker 刮取路徑；關 RUM 後該 path 下降
- Counterexample: 已證實敏感 API 同 IP 短窗暴衝且 path 明確（仍要合併規則，但不必為了 RUM 猶豫）
- Transfer case: 任何「邊緣 Worker＋公開 CDN＋平台 Web Analytics」且限流槽稀缺的站點

#### Intelligence Review

- Decision: method-only
- Reason: 操作次序與歸因契約，承接既有 zone 薄章；不另建 economics atom。
- Target: workflow/software-delivery/architecture/edge-zone-rules-and-usage-contract.md
- Revisit: 第二個獨立專案用同一歸因表否決錯誤限流後，可升 validated。
- Discovery: not applicable (method-only)

#### Abstraction Check

- Swap-project test: PASS — 拿掉站名與具體 path 後，「平台信標／CDN 4xx／Worker 刮取分列，稀缺限流槽留給後者」仍適用其他邊緣站。
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
