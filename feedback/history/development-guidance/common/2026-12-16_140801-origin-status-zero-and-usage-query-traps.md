> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-16 - Origin status 0 與用量查詢窗：先分欄再下故障結論

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。由單一邊緣 Worker＋CDN 站的用量圖表與 GraphQL 查詢限制抽象；第二專案套用前不升 validated。

#### One-line Summary

儀表板上的 status 0 要先分「origin 沒回 HTTP」與「script 沒完成」；24h 用量若用分鐘維度查詢，列數上限會讓加總偏低。抽樣業務路徑還要帶過閘道的 UA 與裝置憑證。

#### Human Explanation

邊緣站很少有傳統 origin。Cache HIT、Worker 處理、WAF 擋下，平台常把 **origin status** 記成 0；這時訪客拿到的 **edge status** 仍可能是 200／403。把 origin 0 當成 origin 掛掉，會誤導故障判斷與砍量排序。

另一種 0 出現在 **Worker／script 分析**：請求逾時、客戶端中斷、未捕捉例外，平台可能記成沒有完成狀態。這種 0 才要對 live 查庫、fallback 與 fail-fast。

用量腳本若為了看尖峰而加上分鐘維度，平台常有列數上限。把被截斷的分鐘列加總，會低估 24h 總量，誤判「用量已經降下來」。

運維探針若只送短 UA 或不帶裝置 cookie，會被閘道 403；這不能當成業務路徑失敗。

#### Trigger

- 儀表板 Cache／狀態碼出現大量 0。
- 要對 24h Worker 用量下結論。
- 外部 curl 業務 API 卻一直 403。

#### Evidence

- Tool: zone／Worker 分析（edge status vs origin status、cache、requestSource）；固定視窗加總；帶閘道條件的抽樣請求。
- Sanitized excerpt: 同一小時 origin 0 可隨 cache HIT 上升，而 edge 沒有 0；分鐘維度查詢列數封頂後，加總小於不分分鐘的總量；短 UA 或無 cookie 的探針得到閘道 403。
- Evidence path: `<PROJECT_ROOT>/docs/` 中用量與閘道說明。

#### Generalized Lesson

1. **先分欄**：edge status、origin status、script／Worker status 不可混成一個「HTTP 0」。
2. **Origin 0 預設不是故障**：HIT、Worker、邊緣擋下都可能讓 origin 為 0；要用 edge 2xx／4xx／5xx 與 cache 對照。
3. **Script 0 才查未完成請求**：逾時、abort、未捕捉例外；對 live fallback 設 fail-fast。
4. **24h 總量不要只加分鐘列**：分鐘維度有上限時，改用不分分鐘的總量查詢，或分段加總並聲明截斷。
5. **探針要過閘道**：完整瀏覽器 UA＋裝置 cookie／同等憑證；壞 UA 403 只證明閘道，不證明業務掛了。

#### Agent Action

1. 先讀 [`edge-zone-rules-and-usage-contract.md`](../../../../workflow/software-delivery/architecture/edge-zone-rules-and-usage-contract.md) 用量拆帳與本節狀態 0。
2. 看到大量 0：先問是哪一欄；origin 0 對 cache／WAF／Worker；script 0 對逾時路徑。
3. 報 24h 用量前檢查查詢是否帶分鐘維度與列數上限。
4. 抽樣業務 URL 時帶與真實 SPA 相同的閘道條件。

#### Goal / Action / Validation

- Goal: 避免把正常邊緣處理或截斷查詢誤判成故障或已省量。
- Action: 分欄歸因 → 無截斷總量 → 過閘道抽樣。
- Validation or reference source: 同一視窗 edge 無 0 而 origin 有 0；無分鐘維度總量 ≥ 分鐘列加總；過閘道探針與無憑證探針結果分開記錄。

#### Applies When

- 有邊緣分析、Worker／CDN、可選 bot-gate 的站點。

#### Does Not Apply When

- 無邊緣代理、狀態碼只來自單一應用 origin。
- 已確認 script 長時間無回應且 origin 連線測試失敗（改走連線診斷 lesson）。

#### Validation

- 任抽一窗：origin 0 的主因可對上 HIT／Worker／擋下，而不是只看 0 的數量。
- 24h 報告寫明查詢維度；若用分鐘列，必須證明未觸及上限或改用不截斷查詢。

#### Promotion Target

- `workflow/software-delivery/architecture/edge-zone-rules-and-usage-contract.md`
- `workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md`

#### Promotion Record

方法正文已寫入 zone 契約「狀態 0 與查詢窗」；lesson 維持 candidate。

#### Required Linked Updates

- 已更新 zone 用量契約、cost playbook Related／checklist、本分類 README 與 domain README 數量。
- Step 6 不適用新建 intelligence atom：本條是操作契約。
- Step 7：屬 validation-gap 的首次專案觀察；以 zone checklist 補強，不另開 failure-pattern。
- 專案證據留 `<PROJECT_ROOT>/docs/`。

#### Transfer Contract

- Inputs: 儀表板狀態欄位、分析查詢維度、閘道條件
- Mechanism: origin 0 可為正常邊緣結束；分鐘列上限低估總量；無憑證探針被閘道拒絕
- Decision: 先分欄，再決定是正常 HIT、未完成 script，或查詢截斷
- Verification: 分欄對照表；無截斷總量；過閘道與不過閘道探針分列
- Counterexample: 無邊緣層的單一 origin 站
- Transfer case: 任一「CDN＋Worker＋可選閘道」站的用量／故障圖表解讀

#### Intelligence Review

- Decision: method-only
- Reason: 用量分欄與查詢契約，承接既有 zone 薄章。
- Target: workflow/software-delivery/architecture/edge-zone-rules-and-usage-contract.md
- Revisit: 第二專案用同一分欄否決錯誤故障結論後可升 validated。
- Discovery: not applicable (method-only)

#### Abstraction Check

- Swap-project test: PASS — 拿掉站名後，origin 0／script 0／查詢截斷／閘道探針仍適用其他邊緣站。
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
