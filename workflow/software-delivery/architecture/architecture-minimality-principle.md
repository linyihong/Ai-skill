# Architecture Minimality Principle

## 原則

選擇能保護目前已知 business complexity 的最小架構。不要為 speculative future complexity 預先付款。

## 必問問題

- 更簡單方案會破壞哪個 business invariant？
- 更重方案的成本是否有 evidence 支持？
- 這個 abstraction 現在是否有第二個 use case？
- 若未來需要升級，migration path 是否可接受？

## 降級規則

若找不到明確 invariant、lifecycle、integration 或 team evidence，降級為 DDD Lite、feature module 或 simple service layer。

## Related feedback

- [Edge Worker／CDN：先拆層再砍 invocation](../../../feedback/history/development-guidance/common/2026-12-15_093925-edge-worker-cdn-invocation-cost-playbook.md) — 少做多餘 Worker-first／公開桶誤放敏感資源（candidate）；方法正文見 [`edge-worker-cdn-cost-playbook.md`](edge-worker-cdn-cost-playbook.md)。
- [Edge：補齊 deploy／secrets；中價值依主題併入](../../../feedback/history/development-guidance/common/2026-12-15_100109-edge-deploy-secrets-and-theme-merges.md) — deploy 讀回與機密分層；勿另開雜章（candidate）。
- [Edge CDN：可見性閘、物化分界、區域規則／用量契約](../../../feedback/history/development-guidance/common/2026-12-15_094721-edge-cdn-visibility-materialize-zone-ops-contracts.md) — 綁域名前閘門與 ops 契約（candidate）。
- [Edge SQL 配額：hot／full 分離與 cache 預熱](../../../feedback/history/development-guidance/common/2026-12-15_093500-edge-sql-quota-cut-hot-full-cache-warm.md) — 避免多餘 dual-write、全窗重彙總與 cache 全清（candidate）。
- [Origin status 0 與用量查詢窗](../../../feedback/history/development-guidance/common/2026-12-16_140801-origin-status-zero-and-usage-query-traps.md) — 先分欄再判斷故障或已省量（candidate）。
- [託管連線假綠](../../../feedback/history/development-guidance/common/2026-12-16_140802-managed-db-connector-false-green.md) — 勿用公開庫埠或先殺 session 當預設恢復（candidate）。
- [CDN 卸載後剩餘 Worker 命中](../../../feedback/history/development-guidance/common/2026-12-16_140803-cdn-offload-leftover-worker-hits.md) — 先分類剩餘命中，不先加更重平台（candidate）。
