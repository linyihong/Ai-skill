> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-15 - Edge CDN：可見性閘、物化讀寫分界、區域規則／用量契約

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。由單一 Workers＋物件 CDN 專案的運維文件與腳本模式抽象；第二專案套用前不升 validated。

#### One-line Summary

綁公開 CDN 前先做可見性閘；物化只寫可公開列且讀走 CDN；邊緣規則變更要冪等＋observe→enforce，並用狀態碼拆帳驗證省到的是 Worker invocation。

#### Human Explanation

成本 playbook 回答「為什麼要分層」。實作時還缺三張可勾選契約：（1）誰可讀／綁域名前 deny；（2）DB→物件寫、瀏覽器 CDN 讀、密鑰不物化；（3）怎麼改 WAF／限流、怎麼證明沒誤傷。缺任一張，下一站容易重踩「先公開再補洞」或「403 很多卻以為成功」。

#### Trigger

- 準備綁公開媒體／R2 自訂域名，或把 catalog JSON 丟 CDN。
- 設計 cron 物化／Hyperdrive（或同等）讀庫寫物件。
- 新增 zone WAF／限流腳本，或爭論「要不要再收緊」。
- 需要可重複的用量驗證（2xx vs 403 vs 429）。

#### Evidence

- Tool: 專案 visibility／cache-policy／物化與 ops 綁定腳本模式（去敏後）。
- Sanitized excerpt: 公開域名 deny 內部前綴；物化 SQL 不選密鑰列；規則 upsert 保留 siblings；observe 後再 enforce；用量分狀態碼。
- Evidence path: `<PROJECT_ROOT>/docs/` 中 CDN 可見性、物化、token 權限說明。

#### Generalized Lesson

1. **可見性先於域名**：public-cdn／site-origin／ops-auth；deny 內部前綴通過後才綁公開 base URL。
2. **可見性 ≠ TTL**：JSON 與媒體長快取分 cache class；寫讀同一套。
3. **物化讀寫分界**：寫＝Worker／cron；公開讀＝CDN；敏感讀＝Worker；就緒閘＋完整性閘＋禁止半成品 stub。
4. **區域規則契約**：冪等、保 siblings、Dashboard 後備、方案限制當輸入、窄到寬、observe→enforce。
5. **用量契約**：路徑×狀態拆帳；抽樣區分邊緣 Block 與 Worker 閘道；deploy＋purge／hash。

#### Agent Action

1. 讀 [`edge-worker-cdn-cost-playbook.md`](../../../../workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md) 後，依任務打開三張薄章之一。
2. 綁 CDN／寫物化／改 WAF 前先勾對應 checklist；缺閘門就停。
3. 不要把專案 expression／IP／hostname 寫進共用庫。

#### Goal / Action / Validation

- Goal: 第二個 edge CDN 站可依三張契約開工，少靠口述。
- Action: 方法正文落在三張 workflow 薄章；本 lesson 作觸發與索引。
- Validation or reference source: 新站上線前 checklist 全勾；公開域名抽樣內部 key 失敗；用量報告分列 2xx／403／429。

#### Applies When

- Edge Worker＋可選公開物件 CDN，有物化與／或邊緣規則。

#### Does Not Apply When

- 無公開 CDN、無邊緣規則產品；或問題純屬 SQL rows（走 SQL 配額 lesson）。

#### Validation

- 三張薄章可從 architecture README 與 cost playbook 點到。
- 抽象化：無專案站名／桶名／具體 expression。

#### Promotion Target

- `workflow/software-delivery/architecture/edge-cdn-visibility-gate.md`
- `workflow/software-delivery/architecture/edge-cdn-materialize-read-write-boundary.md`
- `workflow/software-delivery/architecture/edge-zone-rules-and-usage-contract.md`
- `workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md`（總索引）

#### Promotion Record

方法正文已寫入三張薄章；lesson 維持 candidate 至第二專案複用。

#### Required Linked Updates

- 已新增上述三張薄章；已更新 cost playbook、architecture README、minimality Related、本分類 README。
- 專案證據留 `<PROJECT_ROOT>/docs/`。

#### Transfer Contract

- Inputs: 桶前綴可見性、是否綁公開域名、物化來源、是否改邊緣規則、用量指標
- Mechanism: 未閘門先公開會洩漏；未分界會把密鑰／半成品寫進 CDN；未拆帳會把閘道 403 當成功
- Decision: 可見性→物化分界→規則／用量契約，依任務選章
- Verification: deny 抽樣、CDN 讀優先、2xx／403／429 對照
- Counterexample: 全私有無 CDN；或僅 SQL 配額問題
- Transfer case: 任一「Worker 物化＋公開 CDN＋可選 WAF／限流」站點

#### Intelligence Review

- Decision: method-only
- Reason: 三張可操作契約，承接 cost playbook；不另建 atom。
- Target: workflow/software-delivery/architecture/edge-cdn-visibility-gate.md
- Revisit: 第二專案套用後升 validated；兩姊妹章已列於 Promotion Target。
- Discovery: not applicable (method-only)

#### Abstraction Check

- Swap-project test: PASS — 拿掉站名與路徑後，可見性閘／物化分界／規則與用量契約仍適用其他 edge CDN 專案。
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
