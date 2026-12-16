# Edge：機密與連線分層

> Architecture 薄章。邊緣 Worker 站的密鑰／DB 連線／公開 env 分層；**不進 git、不進公開 JSON**。
> 總索引：[`edge-worker-cdn-cost-playbook.md`](edge-worker-cdn-cost-playbook.md)。物化分界：[`edge-cdn-materialize-read-write-boundary.md`](edge-cdn-materialize-read-write-boundary.md)。

## 分層表（通用）

| 種類 | 存放 | Worker／邊緣用法 | 可否進公開 CDN／catalog JSON |
| --- | --- | --- | --- |
| **來源庫連線**（主機／庫／帳密） | 平台「託管連線／Hyperdrive／同等」或密鑰庫 | 只經 binding／connectionString | **否** |
| **運維／刷新 token、對稱解密金鑰** | Secrets Store／平台 secret binding | 獨立 binding 名；與 Worker 顯示名無關 | **否** |
| **每資源內容金鑰**（如逐集 AES） | 來源庫欄位，經託管連線讀出 | 僅同源 API 下發；短邊緣 TTL 可選 | **否**（永不物化公開物件） |
| **公開 base URL、非機密 feature flag** | 設定 vars／前端 build env | 可進客戶端 | 是（本來就是公開） |

## 閘門

1. **口令與 raw connection string 不進 git**（含示例用真實 IP／密碼）。文件用占位符與「本機匯出後跑綁定腳本」。
2. **只讀角色**：Worker／物化用只讀帳；勿把高權收集帳綁進生產 cron。
3. **就緒閘**：健康檢查顯示連線／secret binding **存在**後，才開 live 物化 cron；否則易把 fixture 寫進生產公開前綴。binding 存在仍不是 origin 可達證明，見下方診斷節。
4. **TLS**：託管連線常要求 SSL；文件寫明 `sslmode=require`（或平台同等）為前置。
5. **金鑰下發 ≠ 金鑰入桶**：playlist／封面可上 CDN；內容解密金鑰只走 Worker。

## 託管連線診斷（假綠）

健康檢查、本機 TCP、CDN 物化 200、已快取的內容金鑰 HIT，**都不能**證明平台 connector 還打得到 origin。恢復判定至少要：

1. **未快取 live 探針**（例如未命中的內容金鑰或 live fallback）成功。
2. **平台連線測試**成功（更新／探測託管連線，而不是只重部署 Worker）。
3. **Origin 對照**：日誌或短窗觀察確認 connector 連線有到達；本機可連只當對照。

禁止當預設恢復手段：

- 在新連線尚未證明可建立前，終止 connector 持有的 idle session。
- 把來源庫埠發成未授權公開 hostname／隧道。緊急播放可走**應用層** HTTPS fallback＋獨立 token，庫埠本身仍不公開。私有恢復走網路面 ACL 或 Access／VPC，需使用者選定。

Live fallback 必須 **fail-fast**（短逾時），失敗回應 **`no-store`**（或同等），避免掛死被記成 script 未完成，也避免 5xx 被公開快取。連線清單輸出可能含 origin host，不寫進共用庫或對話。

細節 lesson：[`2026-12-16_140802-managed-db-connector-false-green.md`](../../../feedback/history/development-guidance/common/2026-12-16_140802-managed-db-connector-false-green.md)。

## Agent checklist

```text
[ ] 密鑰／連線不在 git diff；公開 vars 與 secret 分開列
[ ] 物化 SQL 未 SELECT 密鑰列（見物化分界）
[ ] live cron 有連線就緒閘
[ ] 健康／admin 可讀回「binding 是否就緒」，不含 secret 明文
[ ] 宣稱 live 恢復前：未快取探針＋平台連線測試＋origin accept；未把 CDN／快取金鑰當證明
[ ] live fallback 有短逾時；失敗 no-store；未公開來源庫埠
```

## 不適用

- 無外部庫、無內容金鑰的純靜態站（仍建議公開 env vs secret 分開）。
- 企業已有統一 vault 流程且本檔與之衝突時，以組織 vault 為準，本檔作邊緣站檢查清單。

## Related feedback

- [Edge：補齊 deploy／secrets，並依主題併入 bot-gate／方案限制／衍生物](../../../feedback/history/development-guidance/common/2026-12-15_100109-edge-deploy-secrets-and-theme-merges.md)（candidate）
- [託管連線假綠：binding／CDN／快取金鑰都不能證明 live 路徑](../../../feedback/history/development-guidance/common/2026-12-16_140802-managed-db-connector-false-green.md)（candidate）
