> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-15 - 訪問／播放統計剔爬蟲要寫入＋同步＋讀取三層；「其他」瀏覽器先分解析缺口

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。由單一站點「邊緣閘道已開、統計仍含爬蟲／品牌 UA 顯示其他」的改造抽象；第二專案複用前不升 validated。

#### One-line Summary

入口 bot-gate／WAF 擋請求 ≠ 統計庫已乾淨；beacon 寫入要拒具名爬蟲／工具 UA，彙總同步要跳過或標記，後台預設排除；UA 標「其他／空」要先分「品牌 WebView 未建模」與「歷史沒存 UA」，不要當成系統壞了或一律當機器人。

#### Human Explanation

產品問「統計能不能去掉機器人」時，常見只回「API 有閘道了」。但：

1. **閘道防的是進 Worker／刮業務**；若歷史分析流已寫入、或偽造 cookie＋瀏覽器 UA 的信標仍進寫入路徑，彙總表仍會數到。
2. **播放／互動事件** 若分析點不帶 UA，同步層無法事後按 UA 剔除——寫入拒才是主閘。
3. **後台若只 SUM 日表／小時表** 而不 join「是否 bot」標記，管理者仍看到髒數；預設排除＋可選「顯示疑似機器人」才閉環。
4. **「瀏覽器＝其他」** 常常是：應用內 WebView（僅 AppleWebKit＋Mobile／無 Version/Safari）、地區瀏覽器品牌字串未建模、或早期事件沒存 UA。應補解析與「未知」標籤，不是先當 bug 重寫整條統計。

#### Trigger

- 已有邊緣／Worker bot-gate，仍問統計是否含爬蟲、或裝置列表出現 Bot／怪 UA。
- 管理後台「瀏覽器」大量「其他」或空白。
- 要設計 visit／view beacon → 分析流 → SQL 彙總 → admin 報表。

#### Evidence

- Tool: 寫入 handler、同步 job、裝置／日表 schema、UA 解析單元；抽樣彙總列的 UA 與 is_bot（或等價）標記。
- Sanitized excerpt: 閘道後仍可有具名爬蟲列進裝置表直至同步標記；補品牌／WebView 規則後「其他」下降；空 UA 標「未知」而非「其他」。
- Evidence path: `<PROJECT_ROOT>/docs/` 中 worker／統計說明；不寫具體表名以外的可識別流量。

#### Generalized Lesson

1. **三層剔爬蟲：**（寫入）拒 stats-excluded UA；（同步）不入人流量彙總／標記裝置；（讀取）admin 預設 `is_bot=0`（或等價），可選顯示。
2. **閘道與統計解耦敘事：** 回覆「入口已擋」時必須同時回答「歷史列與寫入雙保險做了沒有」。
3. **無 UA 的事件流** 不能假裝同步層能剔爬蟲——要在寫入拒，或接受無法事後清洗。
4. **UA 顯示：** 空→未知；應用內 WebView／地區品牌→具名；具名爬蟲→Bot＋is_bot；剩餘才是其他。
5. **稀缺限流槽** 不負責清洗統計；統計清洗是產品彙總契約，見姊妹 zone 歸因 lesson。

#### Agent Action

1. 查 beacon 寫入、同步、admin 查詢是否三處一致用同一份爬蟲／工具 UA 清單。
2. 抽樣「其他」UA：能命名就補解析；空 UA 標歷史缺口。
3. 不要只改後台文案「已排除機器人」卻未改寫入／同步。
4. 全量重標放在低頻 full sync 或一次性維護，避免 hot path 掃全表拖垮配額（與 SQL 配額 lesson 交叉）。

#### Goal / Action / Validation

- Goal: 統計數字與裝置列表預設代表人流量；爬蟲可審計但不進預設 KPI。
- Action: 共用 UA 分類；寫入拒；同步 skip／mark；admin 預設排除；補強 WebView／品牌解析。
- Validation or reference source: 用爬蟲 UA 打 beacon → 不進分析或同步後 is_bot；人流量日合計與「含 bot」開關可對照；「其他」抽樣可解釋。

#### Applies When

- 第一方 visit／play（或等價）beacon → 分析彙總 → 營運後台。
- 同時有邊緣 bot 閘道與產品統計。

#### Does Not Apply When

- 只用第三方分析且無自建彙總。
- 統計刻意含爬蟲（SEO 監測）——改為顯式「含機器人」模式，而非默認混進 KPI。

#### Validation

- 爬蟲 UA 寫入被拒或同步標記；admin 預設列表無該指紋。
- 一組 WebView／品牌 UA fixture 解析不再落「其他」。

#### Promotion Target

- `workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md`（Related：統計衛生與閘道成本分家）
- 可選未來薄章：`edge-first-party-telemetry-hygiene.md`（尚未建立則維持 candidate＋本 lesson）
- 姊妹：`2026-12-15_093500-edge-sql-quota-cut-hot-full-cache-warm.md`、`2026-12-15_165801-zone-analytics-attribution-before-rate-limit.md`

#### Promotion Record

尚未另建薄章；lesson 維持 candidate。方法以本檔 Generalized Lesson 為準，待第二專案複用或薄章落地後再升。

#### Required Linked Updates

- 已更新本分類 [`README.md`](README.md) 索引列。
- cost playbook 僅加 Related 一行（若本輪提交含該檔）；未新建 telemetry 薄章 → 標 not applicable beyond index。
- 專案證據留 `<PROJECT_ROOT>/docs/`。

#### Transfer Contract

- Inputs: beacon 寫入路徑、同步彙總、admin 查詢、UA 樣本、是否已有邊緣閘道
- Mechanism: 閘道不回溯清洗分析流；顯示層「其他」混雜解析缺口與空 UA
- Decision: 三層一致剔爬蟲；解析補強優先於當 bug；空 UA≠bot
- Verification: 爬蟲 UA 不進預設 KPI；WebView fixture 具名；含／不含 bot 開關可對照
- Counterexample: 刻意監控爬蟲的 SEO 報表（顯式模式）
- Transfer case: 任何自建 visit／play 彙總＋營運後台的內容站

#### Intelligence Review

- Decision: method-only
- Reason: 產品統計衛生 checklist；暫不抽獨立 atom，避免與 cost／SQL 配額薄章重疊。
- Target: workflow/software-delivery/architecture/edge-worker-cdn-cost-playbook.md
- Revisit: 若第二專案重複同一三層清單，再抽 `edge-first-party-telemetry-hygiene.md`。
- Discovery: not applicable (method-only)

#### Abstraction Check

- Swap-project test: PASS — 拿掉具體表名／站名後，「寫入＋同步＋讀取三層剔爬蟲、UA 其他先分解析缺口」仍適用其他自建統計站。
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
