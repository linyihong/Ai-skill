# Edge CDN：物化讀寫分界

> Architecture 薄章。來源庫／動態 API **寫入** 物化成物件；瀏覽器 **讀取** 優先純靜態 CDN；敏感列與金鑰永不進公開 JSON。
> 總索引：[`edge-worker-cdn-cost-playbook.md`](edge-worker-cdn-cost-playbook.md)。可見性閘：[`edge-cdn-visibility-gate.md`](edge-cdn-visibility-gate.md)。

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
5. **衍生物件**（改寫 playlist、明文封面）：源站 URL 改寫後再物化；金鑰 URL 仍指向同源 Worker。

## Agent checklist

```text
[ ] 讀路徑：CDN 優先、Worker fallback；無「預設打源庫」
[ ] 物化查詢未選密鑰／PII 列
[ ] live cron 有就緒閘；fixture 不進生產公開前綴
[ ] 列表／詳情完整性閘（無半成品 stub）
[ ] 可見性：公開物化 vs site-origin 分開前綴（見可見性閘）
```

## 與 SQL 配額

高頻事件勿每擊打 serverless SQL；事件進分析流、定時彙總——見 [edge SQL lesson](../../../feedback/history/development-guidance/common/2026-12-15_093500-edge-sql-quota-cut-hot-full-cache-warm.md)。本篇只管 **物化物件 vs Worker 讀寫分界**。

## 不適用

- 無靜態物化、全程 SSR／每請求查庫且接受該成本。
- 即時強一致讀必須打主庫（可局部物化，但本篇「CDN 優先」不全套）。
