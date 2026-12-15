# Edge：Deploy＋Purge／版本化讀回

> Architecture／release 銜接薄章。長邊緣 TTL（`s-maxage`）只有在 **deploy 後可證明新版已生效** 時才安全。
> 總索引：[`edge-worker-cdn-cost-playbook.md`](edge-worker-cdn-cost-playbook.md)。
> 部署現況權威見 [部署讀回候選](../../../feedback/history/development-guidance/common/2026-10-22_093000-deployment-state-is-readback-not-narrative.md)。

## 契約

**Deploy ≠ `wrangler deploy`／平台 upload 成功。** 對長快取的 SPA 殼與可邊緣 HIT 的 JSON／規則，成功條件是：

1. **建置**產出進部署產物（含 `_headers`／同等 Cache-Control 設定）。
2. **平台部署** Worker／Assets／設定生效（version id 或等價讀回）。
3. **快取失效或版本化**：zone／路徑 **purge**，或 content-hash URL 使舊殼自然失效。
4. **讀回**：對公開 URL 抽樣，確認新 `Cache-Control`／內容／規則行為；不可只報「指令 exit 0」。

## 與長 s-maxage 的關係

| 做法 | 何時用 |
| --- | --- |
| Deploy 後 `purge_everything` 或前綴 purge | HTML／`index` 殼、未 hash 的入口 |
| Content-hash `/assets/*` | 已 immutable；通常不必為 JS／CSS 全站 purge |
| 版本前綴／publish 指針 | 物化 catalog；publish／rollback 時 purge 或翻指針 |

未 purge 又拉長 `s-maxage` → 使用者長時間卡在舊 SPA／舊閘道行為，用量與事故排查會失真。

## Agent checklist

```text
[ ] 部署入口含 build → 平台 deploy → purge（或證明全 hash）
[ ] 讀回：公開 HTML／關鍵 API 的 Cache-Control 或內容指紋
[ ] 成功陳述與「已讀回 version／purge ok」分開記錄
[ ] 未知（purge token 缺、讀回失敗）標 unknown，不宣稱完成
```

## 不適用

- 全站 `max-age=0`／每次強制 revalidate 且無邊緣長 HIT（仍建議保留 deploy 讀回，但 purge 可選）。
- 與邊緣快取無關的純後端部署（改走一般 release readback）。

## Related feedback

- [Edge：補齊 deploy／secrets，並依主題併入 bot-gate／方案限制／衍生物](../../../feedback/history/development-guidance/common/2026-12-15_100109-edge-deploy-secrets-and-theme-merges.md)（candidate）
