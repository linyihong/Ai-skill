> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-16 - 託管連線假綠：binding／CDN／快取金鑰都不能證明 live 路徑

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。由單一邊緣 Worker＋託管連線站的連線失敗與播放恢復觀察抽象；第二專案套用前不升 validated。

#### One-line Summary

本機連得上來源庫、健康檢查顯示 binding、物化 JSON 200、已快取的內容金鑰 HIT，都不能證明平台 connector 還能打到 origin。要做未快取 live 探針、平台連線測試，並在 origin 確認是否看到 connector 的 SYN。

#### Human Explanation

邊緣 Worker 常經託管連線池讀來源庫。常見誤判：

1. 開發者筆電 TCP 通，就以為平台也能通。connector 與筆電走不同網路路徑。
2. 健康檢查只證明 binding／secret **存在**，不證明 origin 可達。
3. catalog／tags 從物件儲存讀出 200，只證明物化讀路徑。
4. 內容金鑰短 TTL 命中，只證明舊快取，不證明未快取集數能下發。
5. 為了「恢復」去終止 connector 持有的 idle session，若新連線建不起來，會把掛死變成長斷。
6. 為了繞過防火牆，把來源庫埠發成未授權公開 hostname，會擴大暴露面。私有恢復應走網路面或 Access／VPC 決策，而不是公開隧道。

Live fallback 若沒有短逾時，未捕捉的連線等待會拖成 script 未完成（分析上常見 status 0 或 5xx）。失敗回應若帶公開 Cache-Control，錯誤還會被邊緣黏住。

#### Trigger

- 播放或 live API 大量 503／逾時，但健康檢查或 CDN JSON 仍綠。
- 本機可連來源庫，平台連線測試卻 timeout。
- 想靠終止 DB session 或公開隧道恢復。

#### Evidence

- Tool: 未快取金鑰／live fallback 探針；平台連線測試；origin 連線日誌或短窗封包觀察；健康檢查欄位語意。
- Sanitized excerpt: 物化讀 200 與快取金鑰 HIT 同時存在，未快取 live 路徑仍 503；本機可連 origin 埠，平台測試 timeout，origin 未見到 connector SYN。
- Evidence path: `<PROJECT_ROOT>/docs/` 中媒體／連線說明。

#### Generalized Lesson

1. **假綠清單**：binding 存在、本機 TCP、CDN／R2 物化 200、快取金鑰 HIT，都不是 live connector 恢復證明。
2. **診斷順序**：未快取 live 探針 → 平台連線測試 → origin 是否接受 connector 連線。本機可連只當對照，不當結論。
3. **不要把終止池內 session 當第一恢復手段**；先證明新連線能建立。
4. **不要把來源庫埠暴露成未授權公開入口**；緊急業務 fallback 若走應用層 HTTPS，仍須獨立 token，且不得把庫埠本身公開。
5. **Live fallback 要 fail-fast**，失敗必須 `no-store`（或同等），避免掛死與錯誤被快取。
6. 連線清單／除錯輸出可能含 origin host，不進共用庫與對話。

#### Agent Action

1. 讀 [`edge-secrets-and-connection-layering.md`](../../../../workflow/software-delivery/architecture/edge-secrets-and-connection-layering.md) 的連線診斷節。
2. 使用者回報不能播：先打未快取金鑰與 live fallback，再看健康檢查。
3. 平台連線失敗時，對 origin 做 SYN／accept 對照；不要只重部署 Worker。
4. 拒絕「先殺 idle session」「先開公開 DB 隧道」作為預設恢復。
5. 緊急 fallback 可恢復播放，但要另開 live 路徑恢復目標，並把失敗回應設為不快取。

#### Goal / Action / Validation

- Goal: 避免假綠導致誤判已恢復，並避免危險恢復手段。
- Action: 未快取探針＋平台測試＋origin accept；fail-fast／no-store。
- Validation or reference source: 未快取金鑰 200 且長度正確；平台測試成功；origin 可見 connector 連線。缺一不可宣稱 live 恢復。

#### Applies When

- Worker（或同等）經託管連線讀來源庫，且有 CDN 物化或短 TTL 金鑰快取。

#### Does Not Apply When

- 無外部庫、無託管連線。
- 問題純屬物件缺失或可見性（走物化／可見性章）。

#### Validation

- 恢復檢查清單必須含一條未快取 live 路徑。
- 文件與回覆不得把健康檢查 binding 寫成 origin 可達。

#### Promotion Target

- `workflow/software-delivery/architecture/edge-secrets-and-connection-layering.md`
- `workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md`

#### Promotion Record

方法正文已寫入機密／連線薄章；lesson 維持 candidate。

#### Required Linked Updates

- 已更新 secrets／連線薄章、cost playbook Related、本分類與 domain README。
- Step 6 不適用新建 atom：操作與診斷契約。
- Step 7：validation-gap（假綠當恢復）；以連線章 checklist 補強，不另開 failure-pattern。
- 專案證據留 `<PROJECT_ROOT>/docs/`。

#### Transfer Contract

- Inputs: 健康檢查欄位、CDN 讀結果、快取金鑰、平台連線測試、origin accept
- Mechanism: 不同層的成功訊號不能互相代理；connector 路徑與開發者路徑分離
- Decision: 未快取 live＋平台測試＋origin accept 才算恢復；禁止公開庫埠與先殺 session
- Verification: 三證齊備；失敗回應不快取；未快取探針不再 503
- Counterexample: 純靜態無來源庫
- Transfer case: 任一邊緣函式經託管池讀私有庫的站

#### Intelligence Review

- Decision: method-only
- Reason: 連線診斷與恢復邊界，承接 secrets 薄章。
- Target: workflow/software-delivery/architecture/edge-secrets-and-connection-layering.md
- Revisit: 第二專案用同一假綠清單否決錯誤恢復後可升 validated。
- Discovery: not applicable (method-only)

#### Abstraction Check

- Swap-project test: PASS — 拿掉站名與產品暱稱後，假綠清單與恢復禁令仍成立。
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
