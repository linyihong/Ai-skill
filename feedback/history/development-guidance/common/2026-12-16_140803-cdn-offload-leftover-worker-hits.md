> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-16 - CDN 卸載後剩餘 Worker 命中：轉址 TTL、密文完整性、未快取金鑰

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。由單一站封面 CDN 卸載與剩餘 Worker 命中抽象；第二專案套用前不升 validated。

#### One-line Summary

公開衍生物已在 CDN 上，Worker 仍可能因短 TTL 轉址或 SPA 仍打舊加密路徑而反覆進 script。回填轉換前要解密並檢查大小與檔頭，不能把「物件存在」或 dry-run 可列當成可上傳。

#### Human Explanation

封面／媒體改走公開 CDN 之後，剩餘 Worker 用量常常不是「還沒轉換」，而是：

1. SPA 或舊 URL 仍打 Worker 加密路徑，Worker 302 到 CDN；轉址若只有短 TTL，過期後又進 Worker。
2. 物件儲存裡有加密檔，不代表密文完整。殘缺 stub 解密後不是影像，轉換會失敗；這要回收集端重傳，而不是當成可轉檔。
3. 播放恢復不能只看已快取金鑰；內容金鑰仍走 Worker，未快取路徑才證明 live 下發。

轉址 TTL 可以拉長到與媒體生命週期匹配，但仍不可把金鑰或內部 JSON 放到公開 CDN。物件上傳／回填仍受專案授權規則約束。

#### Trigger

- 封面已上 CDN，Worker 仍看到加密封面或 302 路徑用量。
- 批次轉換 dry-run 顯示「將轉換」，實際解密失敗。
- 宣稱播放恢復，但只測到快取金鑰。

#### Evidence

- Tool: Worker 路徑族用量；轉址 Cache-Control；物件大小／解密後檔頭；未快取金鑰探針。
- Sanitized excerpt: 二次請求轉址 HIT 後 Worker 不再執行；過短 302 TTL 在一日後再次進 Worker；過小密文解密後非影像，轉換在寫入前失敗。
- Evidence path: `<PROJECT_ROOT>/docs/` 中媒體與 CDN 說明。

#### Generalized Lesson

1. **剩餘命中先分類**：缺衍生物、舊 URL 仍打 Worker、轉址 TTL 過期、壞密文，四類處理不同。
2. **轉址可快取**：公開衍生物已存在時，302／同等轉址用媒體級 TTL，避免反覆進 Worker。
3. **密文完整性閘**：轉換前檢查物件大小，解密後核對檔頭／可解碼；失敗則停，不 PUT 半成品。
4. **存在 ≠ 可轉換**：dry-run 列出候選後，仍要完整性閘。
5. **金鑰仍 Worker**：卸載封面不改變金鑰路徑；恢復驗證打未快取金鑰。
6. **上傳要授權**：回填／轉換若寫入物件儲存，須符合專案當下授權，不可因診斷需要就上傳。

#### Agent Action

1. 讀 [`edge-cdn-materialize-read-write-boundary.md`](../../../../workflow/software-delivery/architecture/edge-cdn-materialize-read-write-boundary.md) 剩餘命中節。
2. 拉剩餘 Worker 路徑：先看是否 302 到已存在 CDN 物件。
3. 轉換前做大小＋解密檔頭；失敗標損壞，不重試上傳。
4. 播放問題另走未快取金鑰探針，不與封面 302 混為同一修復。

#### Goal / Action / Validation

- Goal: 卸載後把剩餘 Worker 命中收到轉址 HIT，並避免把壞密文寫成衍生物。
- Action: 分類剩餘命中 → 拉長轉址 TTL → 完整性閘 → 未快取金鑰另驗。
- Validation or reference source: 二次請求轉址 HIT；損壞物件不被 PUT；未快取金鑰獨立成功或失敗。

#### Applies When

- 已有公開媒體／封面 CDN，同時保留 Worker 加密或轉址 fallback。

#### Does Not Apply When

- 無衍生物、全程 Worker 代理解密且接受該成本。
- 問題是來源庫連線而非剩餘媒體命中。

#### Validation

- 同一轉址 URL 第二次應 HIT，不再進 Worker（或文件聲明為何不能）。
- 轉換腳本對 stub 密文必須失敗且不寫入。

#### Promotion Target

- `workflow/software-delivery/architecture/edge-cdn-materialize-read-write-boundary.md`
- `workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md`

#### Promotion Record

方法正文已寫入物化分界薄章；lesson 維持 candidate。

#### Required Linked Updates

- 已更新物化分界、cost playbook Related、本分類與 domain README。
- Step 6 不適用新建 atom。
- Step 7 不適用 failure-pattern：屬操作契約，非跨 skill 重複 agent 失誤。
- 專案證據留 `<PROJECT_ROOT>/docs/`。物件寫入仍受專案授權規則。

#### Transfer Contract

- Inputs: 剩餘 Worker 路徑、轉址 TTL、物件大小、解密檔頭、金鑰是否快取
- Mechanism: 短 TTL 轉址與壞密文會在卸載後繼續燒 Worker 或讓轉換假成功
- Decision: 先分類剩餘命中；轉址長快取；完整性失敗則停；金鑰另驗未快取路徑
- Verification: 二次 HIT；stub 不寫入；未快取金鑰獨立結果
- Counterexample: 無 CDN 衍生物的純 Worker 媒體代理
- Transfer case: 任一「加密物件 + Worker 轉址 + 公開衍生物」卸載

#### Intelligence Review

- Decision: method-only
- Reason: 物化卸載後的剩餘命中契約，承接既有物化薄章。
- Target: workflow/software-delivery/architecture/edge-cdn-materialize-read-write-boundary.md
- Revisit: 第二專案用同一分類減少剩餘 Worker 命中後可升 validated。
- Discovery: not applicable (method-only)

#### Abstraction Check

- Swap-project test: PASS — 拿掉站名與檔名後，轉址 TTL／密文閘／未快取金鑰仍適用。
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
