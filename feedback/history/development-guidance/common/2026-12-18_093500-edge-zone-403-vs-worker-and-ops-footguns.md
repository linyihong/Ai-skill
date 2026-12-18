> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-18 - Edge：zone 403≠Worker 計費；observe 勿誤卸限流；Worker-first 負向快取省不了 invoke

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。補強既有 edge cost／zone 契約在「拆帳之後」仍常踩的量測與 ops 腳槍；第二專案複用前不升 validated。

#### One-line Summary

Zone 路徑上的閘道 403 常混入邊緣 WAF Block，不可直接當成 Worker 帳單；限流狀態／probe 腳本預設不可卸掉已 enforce 的 Block；在 Worker-first 路由上對 bot-gate 403 做負向快取仍會計 invocation；Cache API 是 per-Worker，預熱要打到「真正服務該 GET 的那個 Worker」。

#### Human Explanation

cost playbook 已說「Worker 內 403 仍計費、要靠邊緣擋」。實務上還會再踩四個洞：

1. **Zone 圖表的金鑰／閘道路徑 403 很大，Worker 總請求卻小得多。** 邊緣 WAF Block 與 Worker 空 body 閘道在 zone 分析裡常都記成 403。只看 zone 403 會高估「還在燒 Worker」；要對照 **script／Worker 請求總量**（與可選的 429）。
2. **「先 observe」腳本若預設 disable Block 再 probe，會把生產限流卸掉。** 狀態檢查／每小時 probe 不該有副作用；冷卻才用顯式 `--observe`／`--disable`。
3. **想對 bot-gate 403 做反向快取「只進 Worker 一次」。** 在 `run_worker_first`（或同等「路由先跑 script」）下，每次請求仍進 Worker；`caches.default.match` 只省後續重活。閘道 403 本身幾乎無 DB／源站成本——省 invoke 仍靠邊緣 WAF／限流。Catalog 類負向 404 是省 DB，不是省 script 次數。
4. **店面 cron 預熱 `caches.default`，管理 Worker 的 GET 仍 MISS。** Cache API 不跨 Worker 共用；要麼在**服務該 API 的 Worker** 內預熱，要麼用 **service binding**（或同等）讓寫入方打進讀取方的快取命名空間。

#### Trigger

- 爭論「WAF 不是開了嗎？為什麼還有那麼多 403／Worker 用量」。
- 跑限流 observe／probe 之後發現 Block 突然 `enabled=false`。
- 提案對閘道 403 做負向快取以「少算 Worker」。
- 管理統計／admin API 已寫 Cache，訪客或另一 Worker 的同類 GET 仍打滿 SQL。

#### Evidence

- Tool: Worker 用量（script requests）對照 zone 路徑 status；限流 ruleset `enabled` 讀回；Cache HIT 標頭／服務綁定預熱後的 admin GET。
- Sanitized excerpt: 同窗 zone 閘道路徑 403 可遠高於 Worker 總請求；預設 observe 可把唯一 rate-limit 規則卸成 disabled；enforce 後 429 上升才是邊緣在吃刷；跨 Worker 預熱前後 admin 路徑 HIT 對照留專案 docs。
- Evidence path: `<PROJECT_ROOT>/docs/` 中 worker／media／ops 用量與限流腳本說明；不複製 hostname、IP、token、帳單數字。

#### Generalized Lesson

1. **拆帳要加一欄「計費邊界」：** zone edge status ≠ script 計費。報告至少能對照：Worker／script 請求總量｜zone 路徑 2xx｜zone 路徑 403（可能含 WAF）｜邊緣 429／明確 WAF Block。
2. **通過標準修正：** 「zone 403 下降」不夠；要看 **Worker 請求下降** 或 **429／邊緣 Block 上升且業務 2xx 穩定**。
3. **限流腳本契約：** 預設＝唯讀 probe（不改規則）；`--enforce` 在 SCRAPE（或等價）後武裝；`--observe`／`--disable` 才顯式卸 Block。共用「一區一條」rate-limit 時，卸規則等於同時打開金鑰刮取與管理探測。
4. **Worker-first 下負向快取不省 invocation。** 對空 body 閘道 403 加 `s-maxage`／Cache API 不能代替邊緣擋；且 URL 鍵負向 403 有誤傷「尚未帶裝置憑證的合法客戶端」風險。
5. **Cache API = per-Worker（per isolate 命名空間）。** 預熱必須發生在服務讀路徑的那個 Worker；跨 Worker 用 service binding／內部 warm API，不要假設「同帳號同區就共用」。

#### Agent Action

下次做 edge 用量解讀或限流／快取提案時：

1. 先讀 [`edge-zone-rules-and-usage-contract.md`](../../../../workflow/software-delivery/architecture/edge-zone-rules-and-usage-contract.md) 與 [`edge-worker-cdn-cost-playbook.md`](../../../../workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md)。
2. 用 Worker 總請求校準 zone 403；不要只報 zone 閘道 403。
3. 改限流腳本前確認預設不會 disable 生產 Block。
4. 拒絕「對 bot-gate 403 做負向快取以省 Worker」作為主方案；改推邊緣 WAF／限流／臨時 IP 擋。
5. 管理統計 MISS：查是否預熱打錯 Worker；需要時加 service binding warm，而不是加長店面 Cache TTL。

#### Goal / Action / Validation

- Goal: 正確解讀髒流量帳單，並避免 ops 腳本與錯誤快取提案抵銷已上線的邊緣防護。
- Action: 依 Generalized Lesson 拆計費邊界、修正腳本預設、拒 Worker-first 403 負向快取當省 invoke 手段、跨 Worker 預熱打對命名空間。
- Validation or reference source: 同一視窗 Worker requests ≪ zone 路徑 403 時標註「多為邊緣 Block」；probe 後 ruleset `enabled` 仍為 true；enforce 後 429 升、業務 2xx 穩；warm 後服務 Worker 的 GET 出現 Cache HIT。

#### Applies When

- Edge Worker＋zone WAF／限流＋可選拆分 admin／storefront Worker。
- 用量討論同時看 zone GraphQL 與 Worker 分析。

#### Does Not Apply When

- 無 Worker-first／無 script 計費（純 CDN／靜態）。
- 單一 Worker 且無邊緣 WAF（zone 403≈Worker 閘道時仍要拆業務 2xx，但本條「混帳」較輕）。
- 問題純屬 SQL rows——見 SQL 配額 lesson；本條只補「快取預熱打錯 Worker」一點。

#### Validation

- 用量報告同時列 Worker 總量與 zone 路徑 403／429。
- 限流腳本無旗標跑完後，讀回規則仍 enabled（若先前已 enforce）。
- 文件／checklist 寫明：403 負向快取不作為省 invocation 槓桿。

#### Promotion Target

- `workflow/software-delivery/architecture/edge-zone-rules-and-usage-contract.md`（本輪併入量測／腳本契約）
- `workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md`（錯誤心智模型）
- 姊妹：`2026-12-15_093925-edge-worker-cdn-invocation-cost-playbook.md`、`2026-12-15_093500-edge-sql-quota-cut-hot-full-cache-warm.md`

#### Promotion Record

尚未標 `promoted`；method 已併入 zone／cost 薄章，lesson 維持 candidate 至第二專案複用。

#### Required Linked Updates

- 更新本分類 [`README.md`](README.md) 索引列。
- 更新 [`edge-zone-rules-and-usage-contract.md`](../../../../workflow/software-delivery/architecture/edge-zone-rules-and-usage-contract.md)。
- 更新 [`edge-worker-cdn-cost-playbook.md`](../../../../workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md)。
- 更新 SQL lesson 一條「Cache API per-Worker」指引。
- 專案證據留 `<PROJECT_ROOT>/docs/`。

#### Transfer Contract

- Inputs: Worker／script 請求總量、zone 路徑 status、限流規則 enabled 讀回、是否 Worker-first、是否多 Worker
- Mechanism: 邊緣 Block 與 script 閘道在 zone 常同記 403；observe-disable 有副作用；Worker-first 必進 script；Cache API 命名空間不跨 Worker
- Decision: 先對照計費邊界 → 修腳本預設 → 邊緣擋優於 403 負向快取 → 預熱打服務方 Worker
- Verification: Worker 總量 vs zone 403；probe 後 enabled；429 升且 2xx 穩；warm 後 HIT 在正確 Worker
- Counterexample: 無 script 計費的純靜態站
- Transfer case: 任一「店面 Worker＋管理 Worker＋zone 限流」的用量與 ops 腳本設計

#### Intelligence Review

- Decision: method-only
- Reason: 補強既有 zone／cost 契約的量測與腳槍，不另開 intelligence 包。
- Target: workflow/software-delivery/architecture/edge-zone-rules-and-usage-contract.md
- Revisit: 第二專案用「Worker 總量校準 zone 403」否決誤報後可升 validated。
- Discovery: not applicable (method-only)

#### Abstraction Check

- Swap-project test: PASS — 拿掉站名／路徑專名後，zone 403 混帳、observe 誤卸、Worker-first 負向快取、Cache API per-Worker 仍適用其他邊緣站。
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
