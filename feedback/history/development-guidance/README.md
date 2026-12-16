# Development Guidance Feedback History

## 分類

| 分類 | 數量 | 說明 |
|------|------|------|
| [`common/`](common/) | 110 | 跨分類或通用 lesson（開發流程、契約治理、測試策略、後端架構、安全審計等） |
| [`controls/`](controls/) | 2 | 控制項相關 lesson |

## 來源

所有 lesson 原位於 `skills/app-development-guidance/feedback_history/`，已於 2026-05-13 搬遷至此，舊目錄已刪除。

## Recent (2026-12-16)

| Slug | Category |
|------|----------|
| `common/2026-12-16_140801-origin-status-zero-and-usage-query-traps` | origin status 0 不是故障；script 0 才是未完成；分鐘查詢上限會低估 24h |
| `common/2026-12-16_140802-managed-db-connector-false-green` | binding／CDN／快取金鑰不能證明託管連線已恢復 |
| `common/2026-12-16_140803-cdn-offload-leftover-worker-hits` | 卸載後剩餘 Worker 命中先分類：轉址 TTL、壞密文、未快取金鑰 |

## Recent (2026-11-26)

| Slug | Category |
|------|----------|
| `common/2026-11-26_051500-git-fixture-inherits-hook-git-dir` | hook 匯出的 `GIT_DIR`／作者變數優先於 cwd 與 `-C`，固定樣本會改到真 repo 的設定；集中在共用 helper 清除，以誘餌 repo 驗證隔離 |

## Recent (2026-11-25)

| Slug | Category |
|------|----------|
| `common/2026-11-25_084854-bootstrap-receipt-gate-blind-to-mid-turn-text` | Receipt gate 只讀 transcript；回合中的文字可能未寫入，120 秒寬限後整回合被擋；第一回合 bootstrap 完就結束回合，被擋時結束回合而不是重試 |

## Recent (2026-11-24)

| Slug | Category |
|------|----------|
| `common/2026-11-24_160000-validator-block-check-finding-before-routing-around` | validator 擋下時先判斷 finding 是否成立；改設定讓檢查不執行也是繞過；缺設定等於檢查靜默失效；metadata 要描述工具實際做了什麼 |

## Recent (2026-10-22)

| Slug | Category |
|------|----------|
| `common/2026-10-22_093000-deployment-state-is-readback-not-narrative` | 部署現況必須讀回並記進帳本，tag 只是索引；遺漏發生在寫程式的一端；環境也要記 |

## Recent (2026-10-15)

| Slug | Category |
|------|----------|
| `common/2026-10-15_190000-mutate-the-layer-that-decides-and-reset-the-template` | 突變要打在最後決定行為的那一層；共用範本庫每個突變後重建，否則「存活」或「紅」都可能不是它的結果 |

## Recent (2026-09-30)

新增原生模型載入診斷候選：[已知案例優先與重驗邊界](common/2026-10-07_125417-native-model-load-known-case-first.md)。

| Slug | Category |
|------|----------|
| `common/2026-09-30_081600-ocr-recognition-lang-must-not-erase-latin-word-boundaries` | recognition≠observed script；Latin 詞界／raw≠derived |

## Recent (2026-09-29)

| Slug | Category |
|------|----------|
| `common/2026-09-29_132500-same-lang-skip-must-block-pretranslate-cache` | same-lang skip 必須閘預譯；OCR 拉丁 junk 不可臆造譯名 |
| `common/2026-09-29_105651-translation-decision-selection-adapter-finality-gates` | Selection adapter + 機械 Finality（I21／親屬 residual） |
| `common/2026-09-28_133500-payline-chips-mirrors-vs-scaled-tags` | 连线 CHIPS 先剥镜像，剩余标签再 ×lineBet 对服赔 |
| `common/2026-09-28_131830-runtime-image-must-copy-baked-repo-root-data` | 多階段映像若烤死絕對 repoRoot，final stage 必須把仍 fs 讀取的資料樹 COPY 到同一路徑 |

## Recent (2026-09-15)

| Slug | Category |
|------|----------|
| `common/2026-09-15_112000-wire-rewards-parse-collapse-richest-block` | 只取最完整 REWARDS 块；解析 COLLAPSE/NEW，终盘反推爆裂盘面 |
| `common/2026-09-15_110000-multi-seat-s2c-must-not-assume-fixed-row-glass` | 多座位 S2C 不可假設固定可見行；jagged 用 reel-major，且勿把 desk-wide NEXT 賠付併到 seat-scoped RESULT |
| `common/2026-09-15_012600-stale-peer-refused-refresh-not-fail-job` | 快取 peer `ECONNREFUSED` 時強制 discovery 刷新並留下 durable job `running`，勿直接 `failed` |

## Recent (2026-09-04)

| Slug | Category |
|------|----------|
| `common/2026-09-04_142100-one-shot-watch-must-terminate-on-its-own-condition` | 一次性事件的等待不能用永不結束的串流指令；事件到了監看仍武裝，留下殘留程序 |
| `common/2026-09-04_142000-derived-closure-must-not-expand-its-own-derivation-table` | 機械推導相依封包時展開了分支對照表，會坍縮回全域集合；各分支大小相同就是沒生效 |
| `common/2026-09-04_140100-index-link-gate-must-accept-the-resolvable-form` | 檢查索引連結的 gate 若比對 repo 根相對路徑，會拒絕唯一可解析的相對連結；類別長期為空時完全看不出來 |
| `common/2026-09-04_135900-lazy-migration-on-background-flush-needs-tolerant-reads` | 惰性遷移由背景批次觸發時，啟動到首次 flush 之間的查詢會 5xx；症狀外觀是 flaky test |
| `common/2026-09-04_135746-gate-that-runs-only-at-commit-is-one-bypass-from-gone` | 只掛在 commit 的 gate 檢查的是提交而非分支狀態；繞過一次就再也不會被抓回來 |
| `common/2026-09-04_101800-derived-state-before-blaming-shared-baseline` | 「原始碼相同」＋「可重現」不足以歸因給共用基線；過期的衍生狀態同樣滿足這兩點 |
| `common/2026-09-04_101559-build-gate-must-restore-not-only-build` | 以 `--no-restore` 建置的 gate 驗的是還原圖不是工作樹；過期圖會誤過，比誤擋更危險 |

## Recent (2026-09-01)

| Slug | Category |
|------|----------|
| `controls/2026-09-01_095200-media-entitlement-omit-playable-fields` | 未授權省略可播欄位；短效憑證只縮小重放窗口 |

## Recent (2026-08-03)

| Slug | Category |
|------|----------|
| `common/2026-08-03_211615-windows-cmd-shim-needs-shell-not-cmd-suffix` | Windows 的 `.cmd` shim 要走 shell 啟動；補 `.cmd` 副檔名已因安全性修補失效；spawn 失敗需與非零結束分開診斷 |
| `common/2026-07-30_221700-docx-text-extraction-without-converter` | 缺 converter／office suite／腳本 runtime 時，OPC 格式仍可解壓取 XML 抽文字；先探測能力再宣告不支援 |
| `common/2026-07-30_135800-run-new-ban-against-existing-tree` | 新機械 gate 先對整棵既有樹跑一次；首跑輸出是 scope 探測，不是待修清單 |
| `common/2026-07-30_135700-unreachable-test-surface-delete-over-repair` | 測試 surface 不在任何 gate 內時，先證明它已 rot，再刪除＋加禁令，而非修好設定 |
| `common/2026-07-23_071200-injectable-wall-clock-for-day-boundary-logic` | Inject wall clock / Instant params; freeze time in tests, never change OS date |
| `common/2026-07-17_171500-mpegurl-maybe-managed-mediasource-prefer-hlsjs` | mpegurl `"maybe"` + ManagedMediaSource → prefer hls.js; Simulator ≠ paint |
| `common/2026-07-15_140200-correct-sign-length-still-403-means-anti-bot-not-sign` | Sign parity OK but 403 = anti-bot, not formula |

2026-10-26：已覆核 10/16–10/26 的本分類條目，補齊抽象化邊界與來源指標；candidate 狀態不因文字整理或入口接線而提升。

2026-10-26 intelligence 承接覆核：[mutate-the-layer-that-decides-and-reset-the-template](common/2026-10-15_190000-mutate-the-layer-that-decides-and-reset-the-template.md)、[pipeline-behaviour-needs-host-level-test](common/2026-10-06_090000-pipeline-behaviour-needs-host-level-test.md)、[gate-that-runs-only-at-commit-is-one-bypass-from-gone](common/2026-09-04_135746-gate-that-runs-only-at-commit-is-one-bypass-from-gone.md)；候選判斷已雙向承接，未提升成熟度。
