# Policy Gate Narrower Than Stated Rule（機械閘門涵蓋範圍窄於書面規則）

Status: candidate
Class: `validation-gap` / `rule-without-executor`

## Trigger

文件或 release flow 寫明「某類路徑／模組一律禁止」，但 pre-commit / verify / onboarding gate 只掃子集（例如部分模組、僅 staged 路徑、僅已清理模組）。或 public docs 仍貼出 private validation tree 的路徑與指令，等於用文件繞過 placement 規則。

## Failure Mode

Agent 與維護者把「閘門綠燈」讀成「規則已遵守」。實際上：

1. **子集閘門** — 規則寫「所有 runtime SDK」，閘門只擋兩個模組；其餘 `src/test` 繼續進公開樹。
2. **文件洩漏** — 測試已搬走，但 public README／CHANGELOG／flow 仍寫 private `*-test` 模組名與 maintainer 指令。
3. **表面漂移** — 單一 artifact 拆成多 surface 後，閘門仍綁舊 factory／第一個 facade，私有樹反而無法提交，公開樹卻早已偏離契約。

這是 [`rule-without-executor.md`](rule-without-executor.md) 的 placement／coverage 變種，也常與 [`cross-boundary-agreement-never-mechanically-checked.md`](cross-boundary-agreement-never-mechanically-checked.md) 同時出現（policy 文字 ↔ gate 實作兩側各自「正確」）。

## Risk

- 公開／可同步樹持續帶測試或洩漏私有驗證入口。
- Grandfathered 例外變成常態，後續清理成本上升。
- 使用者以為機械強制已到位，實際只覆蓋示範模組。

## Required Agent Action

1. 對照書面規則列出**完整**模組／路徑集合；閘門的 allow/deny list 必須與該集合相同，或明確標示例外與清理截止日期。
2. 對集合內每個名稱做一次會紅的 mutation（新增禁止路徑）再採信綠燈。
3. 清理 public docs：刪除 private module 路徑與 maintainer-only 指令；只保留「測試在私有驗證樹」的中性說明（若需要）。
4. 多 surface artifact：為每個 surface／backend 更新 surface class、context、downloads facade 解析，勿依賴 `find | head`。
5. 若只能先擋子集，在規則段落與閘門輸出同時寫明「尚未涵蓋：…」，不要靜默省略。

## Prevention Gate

| Check | Required answer |
| --- | --- |
| Set parity | 閘門列舉的模組／路徑是否等於規則宣稱的集合？ |
| Mutation | 集合內每個名稱是否都有會失敗的 forbidden-path 測試？ |
| Doc leak | public docs 是否仍含 private validation 路徑或指令？ |
| Surface map | 多 surface 時是否每個 surface 都有明確解析？ |

## Validation

- Forbidden-path mutation 對規則命名的每個模組都失敗。
- Public tree 搜尋禁止路徑為空；public docs 搜尋 private module 名為空。
- 多 surface onboarding／contract gate 在私有樹綠燈。

## Related

- [`rule-without-executor.md`](rule-without-executor.md)
- [`cross-boundary-agreement-never-mechanically-checked.md`](cross-boundary-agreement-never-mechanically-checked.md)
- [`gate-strength-differs-between-commit-and-push.md`](gate-strength-differs-between-commit-and-push.md)
- Lesson: [`../../feedback/history/development-guidance/controls/2026-12-04_104922-runtime-tests-stay-in-private-tree.md`](../../feedback/history/development-guidance/controls/2026-12-04_104922-runtime-tests-stay-in-private-tree.md)

## 審查邊界

「部分模組已擋」不等於規則生效。未列名的模組若仍帶 `src/test`，必須記為 open exception 或納入閘門，不可只靠敘述性 UPDATE-FLOW 段落。
