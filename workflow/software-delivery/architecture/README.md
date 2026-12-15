# Software Delivery Architecture Workflow

本目錄保存 software-delivery 的 architecture stage。它接收 requirements stage 產生的 behavior boundary 與 acceptance baseline，再判斷 domain boundary、consistency boundary 與 architecture fit。

## 流程

1. [`domain-driven-design-fit/`](domain-driven-design-fit/README.md)：判斷是否需要 CRUD、DDD Lite 或 Full DDD。
2. [`bounded-context-discovery/`](bounded-context-discovery/README.md)：從 language / invariant / lifecycle 判斷 context boundary。
3. [`consistency-boundary-design/`](consistency-boundary-design/README.md)：根據 invariant 決定 transaction / eventual consistency。
4. [`architecture-escalation/`](architecture-escalation/README.md)：處理 architecture underfit / overfit。

## 兼容文件

本目錄保留既有 flat workflow files 作為具體 gate / framework：

- [`architecture-fit-analysis.md`](architecture-fit-analysis.md)
- [`architecture-decision-framework.md`](architecture-decision-framework.md)
- [`architecture-minimality-principle.md`](architecture-minimality-principle.md)
- [`architecture-overengineering-detection.md`](architecture-overengineering-detection.md)
- [`edge-worker-cdn-cost-playbook.md`](edge-worker-cdn-cost-playbook.md) — Workers／CDN 分層、SPA Assets-first、邊緣擋髒流量（invocation 成本）；SQL rows 配額見 development-guidance feedback 姊妹篇
- [`edge-cdn-visibility-gate.md`](edge-cdn-visibility-gate.md) — 公開／內部可見性；綁 CDN 前 deny
- [`edge-cdn-materialize-read-write-boundary.md`](edge-cdn-materialize-read-write-boundary.md) — 物化寫物件、讀 CDN、密鑰不進公開 JSON
- [`edge-zone-rules-and-usage-contract.md`](edge-zone-rules-and-usage-contract.md) — 邊緣規則冪等變更、方案限制輸入、用量拆帳驗證
- [`edge-deploy-purge-readback.md`](edge-deploy-purge-readback.md) — Deploy＋purge／版本化；長 s-maxage 的讀回契約
- [`edge-secrets-and-connection-layering.md`](edge-secrets-and-connection-layering.md) — 機密／託管連線分層；不進 git／公開 JSON

## 輸出

Architecture recommendation 至少包含：chosen strategy、rejected lighter option、rejected heavier option、fit evidence、validation plan、upgrade/downgrade trigger。
