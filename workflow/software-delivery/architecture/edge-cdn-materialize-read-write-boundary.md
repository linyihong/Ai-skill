# Edge CDN：物化讀寫分界

> Architecture 薄章。來源庫／動態 API **寫入** 物化成物件；瀏覽器 **讀取** 優先純靜態 CDN；敏感列與金鑰永不進公開 JSON。
> 總索引：[`edge-worker-cdn-cost-playbook.md`](edge-worker-cdn-cost-playbook.md)。可見性閘：[`edge-cdn-visibility-gate.md`](edge-cdn-visibility-gate.md)。機密分層：[`edge-secrets-and-connection-layering.md`](edge-secrets-and-connection-layering.md)。

## 分界

| 方向 | 誰做 | 放哪 |
| --- | --- | --- |
| **寫** | Worker cron／admin refresh／一次性回填 | 物件儲存（依可見性前綴） |
| **讀（公開）** | 瀏覽器／客戶端 | 公開 CDN 直連；Worker 僅 fallback |
| **讀（敏感／動態）** | 同源 Worker | 金鑰、內部索引、需鑑權 API——**不**物化到 public-cdn |

瀏覽器不直連來源資料庫。未綁 CDN 時可回退 Worker `/data`（或同等），但預設設計目標是讀放大離開 Worker。

## 物化閘門

1. **連線就緒才開 live cron**：健康檢查（或等價）顯示來源綁定可用前，勿把 fixture 當生產寫進公開桶。
2. **SQL／查詢白名單**：物化查詢不選密鑰列；只收「可公開播放／可展示」的列集合。
3. **可播／可用閘**：列表只收滿足最小完整度的實體（例如至少一集有公開媒體 URL）；禁止寫出「有 count、episodes 空陣列」這類卡住客戶端的 stub。
4. **雙寫要有理由**：未版本公開路徑（CDN 直讀）vs 版本前綴（Worker lazy／回滾）——寫清各自消費者；缺一側會造成 SPA 與邊緣不一致。

## 源站 URL 改寫與可快取衍生物件

主題：把「還不能邊緣長 HIT」的源站形態，改成「可公開、可快取」的衍生物後再上 CDN。

| 步驟 | 規則 |
| --- | --- |
| 1. 辨識 | 哪些欄位仍是源站私有 URL、加密封裝、或會打回 Worker 代理解碼 |
| 2. 改寫 | 物化前把可公開的引用改成公開 CDN／同源允許的絕對 URL |
| 3. 衍生物 | 另寫可快取物件（例如明文封面、已改寫 playlist）；與源物件前綴／命名分開，避免覆蓋仍需 Worker 的路徑 |
| 4. 敏感保留 | 內容解密金鑰、需鑑權的 URL **不**寫進衍生物；金鑰 API 仍同源 Worker |
| 5. 客戶端 | 優先打衍生物／CDN；缺檔再 fallback Worker（可 write-through 補衍生物） |
| 6. 快取 | 衍生物用媒體／JSON 對應的 cache class；改寫後部署或批次回填要能 purge／版本化 |

不要把「封面能丟 CDN」推成「金鑰也能丟」；衍生物只解決**可公開讀放大**，不改變機密分層。

## 卸載後剩餘 Worker 命中

衍生物已在 CDN 上，Worker 仍可能繼續被打到。先分類再動手：

| 剩餘命中 | 含義 | 動作 |
| --- | --- | --- |
| 缺衍生物 | 長尾尚未轉換／物化 | 回填；寫入物件儲存須符合專案授權 |
| 舊 URL 仍打 Worker | SPA 或書籤走加密／代理路徑 | Worker 轉址到 CDN；轉址用媒體級 TTL，避免短 TTL 過期後再進 script |
| 壞密文／stub | 物件存在但過小，解密後非影像 | **停止轉換**；回收集端重傳；不要 PUT 半成品 |
| 金鑰路徑 | 內容金鑰仍必須 Worker | 與封面卸載分開驗；恢復要打**未快取**金鑰 |

轉換 dry-run 列出「將轉換」不夠：寫入前要檢查物件大小，解密後核對檔頭／可解碼。存在 ≠ 可轉換。

細節 lesson：[`2026-12-16_140803-cdn-offload-leftover-worker-hits.md`](../../../feedback/history/development-guidance/common/2026-12-16_140803-cdn-offload-leftover-worker-hits.md)。

## Agent checklist

```text
[ ] 讀路徑：CDN 優先、Worker fallback；無「預設打源庫」
[ ] 物化查詢未選密鑰／PII 列
[ ] live cron 有就緒閘；fixture 不進生產公開前綴
[ ] 列表／詳情完整性閘（無半成品 stub）
[ ] 可見性：公開物化 vs site-origin 分開前綴（見可見性閘）
[ ] 需邊緣 HIT 的媒體：已改寫／衍生物；金鑰仍 Worker
[ ] 卸載後剩餘 Worker 命中已分類；轉址 TTL 足夠；壞密文未寫入衍生物
```

## 與 SQL 配額

高頻事件勿每擊打 serverless SQL；事件進分析流、定時彙總——見 [edge SQL lesson](../../../feedback/history/development-guidance/common/2026-12-15_093500-edge-sql-quota-cut-hot-full-cache-warm.md)。本篇只管 **物化物件 vs Worker 讀寫分界**。

## 不適用

- 無靜態物化、全程 SSR／每請求查庫且接受該成本。
- 即時強一致讀必須打主庫（可局部物化，但本篇「CDN 優先」不全套）。

## Related feedback

- [CDN 卸載後剩餘 Worker 命中：轉址 TTL、密文完整性、未快取金鑰](../../../feedback/history/development-guidance/common/2026-12-16_140803-cdn-offload-leftover-worker-hits.md)（candidate）
- [Edge CDN：可見性閘、物化讀寫分界、區域規則／用量契約](../../../feedback/history/development-guidance/common/2026-12-15_094721-edge-cdn-visibility-materialize-zone-ops-contracts.md)（candidate）
