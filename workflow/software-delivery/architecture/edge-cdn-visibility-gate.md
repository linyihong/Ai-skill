# Edge CDN：公開／內部可見性閘

> Architecture 薄章。綁公開媒體／物件 CDN **之前**必須先定可見性，再上邊緣 deny。
> 總索引：[`edge-worker-cdn-cost-playbook.md`](edge-worker-cdn-cost-playbook.md)。

## 核心規則

**可見性 ≠ 快取壽命。** 先回答「誰可以讀」，再回答「多久可 HIT」。

| 可見性 | 誰可讀 | 可否進公開 CDN／自訂網域 |
| --- | --- | --- |
| **public-cdn** | 任何人 | **是** |
| **site-origin** | 同源應用（Worker／同源 API） | **否** |
| **ops-auth** | 運維／Bearer／管理面 | **否** |

錯誤順序：先綁公開域名再補擋 → 內部前綴一瞬公開。

## 綁 CDN 前閘門（blocking）

1. 列出桶／前綴：哪些是 public-cdn、哪些是 site-origin／ops。
2. 公開自訂域名上線前，邊緣規則 **deny** 所有內部前綴（或等價 ACL）。
3. 寫入 API 用單一入口帶 `visibility`（或同等），前綴與 Cache-Control 由函式決定——禁止手拼「公開路徑寫內部 JSON」。
4. 驗證：公開域名打內部 key → 403／失敗；同源 Worker 路徑仍可讀。
5. 通過後才設定公開媒體／物件 CDN 的 base URL env（名稱因專案而異）。

## Cache class（寫讀同一套）

公開 JSON 與長快取媒體 **不要**共用同一 TTL 類。寫入物件與經 Worker 讀出必須同一 cache class，避免「桶內短、邊緣長」或相反。Publish／rollback 應能 purge 或版本化，使長 `s-maxage` 安全。

## Agent checklist

```text
[ ] 每個物件／前綴已標 public-cdn | site-origin | ops-auth
[ ] 公開域名 deny 內部前綴已上線並抽樣驗證
[ ] 寫入走 visibility 入口；無手拼洩漏路徑
[ ] 公開 JSON 與媒體長快取分開 cache class
[ ] 金鑰／登入態／內部索引未進公開桶
```

## 不適用

- 全站私有、無公開物件域名。
- 已有獨立私有桶且永不綁公開自訂域名（仍建議標可見性，閘門可簡化）。

## Related feedback

- [Edge CDN：可見性閘、物化分界、區域規則／用量契約](../../../feedback/history/development-guidance/common/2026-12-15_094721-edge-cdn-visibility-materialize-zone-ops-contracts.md)（candidate）
