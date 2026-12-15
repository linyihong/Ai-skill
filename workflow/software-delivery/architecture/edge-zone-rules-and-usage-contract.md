# Edge：區域規則變更與用量驗證契約

> Architecture 薄章。邊緣 WAF／限流／Cache Rule 的變更方式，以及如何用用量拆帳驗證「省到的是 invocation，不是誤傷」。
> 總索引：[`edge-worker-cdn-cost-playbook.md`](edge-worker-cdn-cost-playbook.md)。平台腳本留在 `<PROJECT_ROOT>`；本檔只寫契約。

## 規則變更契約

1. **冪等 upsert**：以穩定 `description`／expression 識別「本專案的規則」；更新時 **保留 siblings**，禁止整份 ruleset 盲覆蓋。
2. **Dashboard 後備**：token 缺權限時腳本必須印出可手動建立的 expression／phase／action——不可靜默失敗裝成功。
3. **Token 最小權限表**：文件列出 Zone／Account 需要的能力（WAF、Rate Limit、Cache Purge、Analytics Read…），與各腳本對照。
4. **Observe → enforce（限流）**：預設只探測／去抖；確認 SCRAPE（或等價判定）再 Block；提供 `--force` 須寫清風險。
5. **方案限制當輸入**：例如「僅一條 rate-limit」→ 合併 expression；「禁 `matches`」→ 改 `contains`／長度。不要假設付費能力。
6. **由窄到寬**：假路徑／無意義 URI → 窄 AND（壞 UA **且** 無裝置 cookie）→ 再收緊閾值。不要一開始對全部 `/api/*` 限流。

## 用量拆帳契約

報告（腳本或手查）至少能分開：

| 維度 | 用途 |
| --- | --- |
| 路徑族 | SPA／公開 API／金鑰／媒體／管理 |
| 狀態 | 業務 2xx vs 閘道 403 vs 邊緣 429／WAF Block |
| UA／IP（可選快照） | 刮取歸因；**gitignore** 原始 IP 清單，不進共用庫 |
| Cache status | HIT／MISS／BYPASS／none——確認 Assets／CDN 是否生效 |

**通過標準（方向性）：** 邊緣 Block／429 上升且 Worker 閘道 403 下降；業務 2xx 穩定；抽樣：壞 UA→邊緣拒、好 UA 無 cookie→Worker 閘道、有效裝置憑證→業務路徑。

Deploy 後：長 `s-maxage` 必須搭配 **purge 或 content-hash**；驗證新版 HTML／規則可見。

## Agent checklist

```text
[ ] 變更腳本：冪等、保 siblings、失敗印手動步驟
[ ] 限流：先 observe 再 enforce；未誤傷搜尋／播放等熱路徑
[ ] 用量報告：2xx／403／429 分列；改造前後可對照
[ ] 抽樣 curl／請求區分邊緣 Block vs Worker 空 body 閘道
[ ] 刮取快照不進 git；共用文件無 host／IP／token
```

## 不適用

- 無邊緣 WAF／限流產品、僅應用內 middleware（仍可做用量拆帳，略過 upsert 契約）。
- 純靜態托管、無 Worker invocation 帳單。
