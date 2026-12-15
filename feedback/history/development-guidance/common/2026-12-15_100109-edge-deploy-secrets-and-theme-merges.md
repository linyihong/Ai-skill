> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-15 - Edge：補齊 deploy／secrets；中價值依主題併入既有章

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。補齊同一 edge Worker／CDN 知識簇的缺口；第二專案套用前不升 validated。

#### One-line Summary

長 s-maxage 的 deploy 必須含 purge／版本化並讀回；機密與託管連線分層且不進公開 JSON；bot-gate、方案限制、源站改寫／衍生物分別併入 cost／zone／物化章，不另開「中價值大雜燴」篇章。

#### Human Explanation

高價值清單裡 Deploy 讀回與 Secrets 分層曾只點到為止。中價值若硬併成一篇會打散主題索引——正確做法是：**Bot-gate → cost playbook 附錄**；**方案限制 → zone 契約**；**URL 改寫／衍生物 → 物化分界**。

#### Trigger

- 拉長 HTML／JSON 邊緣 TTL，卻只報平台 deploy 成功。
- 物化／金鑰／DB 口令放置位置爭論。
- 想把「中價值三條」寫成獨立雜章。

#### Evidence

- Tool: 既有 cost／zone／物化薄章與專案 secrets／deploy 文件模式（去敏）。
- Sanitized excerpt: build→deploy→purge→公開 URL 讀回；secret vs 公開 vars；方案條數／禁正則當設計輸入；衍生物可 CDN、金鑰仍 Worker。
- Evidence path: `<PROJECT_ROOT>/docs/`；不複製連線串或 hostname。

#### Generalized Lesson

1. **Deploy 讀回**：長 TTL 必須 purge 或 content-hash；成功＝讀回事實，不是 exit 0。
2. **Secrets 分層**：託管連線／Secrets Store／內容金鑰／公開 vars；密鑰永不進公開物件。
3. **主題併入**：閘道行為進 cost；方案限制進 zone；衍生物進物化——不要第四個雜章。

#### Agent Action

1. 開 [`edge-deploy-purge-readback.md`](../../../../workflow/software-delivery/architecture/edge-deploy-purge-readback.md) 與 [`edge-secrets-and-connection-layering.md`](../../../../workflow/software-delivery/architecture/edge-secrets-and-connection-layering.md)。
2. Bot-gate／方案限制／衍生物分別改對應既有章，不新建雜篇。
3. Release 階段若含邊緣長快取，連 release README 指向 deploy 讀回薄章。

#### Goal / Action / Validation

- Goal: 高價值清單閉環；中價值可發現且主題正確。
- Action: 兩薄章＋三處主題併入＋索引。
- Validation or reference source: architecture README 列齊；cost 有 bot-gate 附錄；zone 有方案限制節；物化有衍生物節；deploy／secrets 有 Related 回指本 lesson。

#### Applies When

- Edge Worker／CDN 知識簇維護或新站套用整套 playbook。

#### Does Not Apply When

- 無關邊緣快取與機密的純應用業務需求。

#### Validation

- Checklist：兩新章可點到；三主題不在獨立雜章。

#### Promotion Target

- `workflow/software-delivery/architecture/edge-deploy-purge-readback.md`
- `workflow/software-delivery/architecture/edge-secrets-and-connection-layering.md`
- `workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md`
- `workflow/software-delivery/architecture/edge-zone-rules-and-usage-contract.md`
- `workflow/software-delivery/architecture/edge-cdn-materialize-read-write-boundary.md`
- `workflow/software-delivery/release/README.md`

#### Promotion Record

方法已寫入薄章與主題併入；lesson 維持 candidate。

#### Required Linked Updates

- 已新增 deploy／secrets 薄章；已更新 cost／zone／物化、architecture README、release README、minimality、本分類 README。

#### Transfer Contract

- Inputs: 是否長 s-maxage、密鑰種類、是否改 WAF／物化衍生物
- Mechanism: 未 purge 的長 TTL 卡住舊殼；密鑰入桶洩漏；雜章使 agent 打不開正確主題
- Decision: 專章補 Deploy／Secrets；中價值併主題章
- Verification: 索引與反向 Related；deploy 讀回抽樣
- Counterexample: 無邊緣快取／無秘密的靜態站
- Transfer case: 任一 Worker＋CDN 站維護知識簇

#### Intelligence Review

- Decision: method-only
- Reason: 補齊契約與正確分層，不另建 atom。
- Target: workflow/software-delivery/architecture/edge-deploy-purge-readback.md
- Revisit: 第二專案套用後升 validated。
- Discovery: not applicable (method-only)

#### Abstraction Check

- Swap-project test: PASS — 拿掉站名後，deploy 讀回、secrets 分層、依主題併入仍成立。
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
