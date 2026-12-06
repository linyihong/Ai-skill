> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的 commit 與 session transcript。

### 2026-11-26 - 在 git hook 裡跑的 git 固定樣本，會把 `git config` 寫進真正的 repo

Status: candidate

#### Reuse Evidence

單一專案、兩支測試、同一個機制；另一台機器上已實際造成 5 個 commit 以錯誤身分推上共用主線。2026-12-03 同一專案第三次發生（見下方「再發」），這次連 `core.bare` 一起被改。

#### One-line Summary

hook 執行時 git 會匯出 `GIT_DIR`／`GIT_WORK_TREE`／`GIT_INDEX_FILE`（以及 `git commit` 時的 `GIT_AUTHOR_*`／`GIT_COMMITTER_*`）。測試在暫存資料夾 `git init`、`git config user.name Fixture`，若子程序繼承這些變數，指令會作用在**被提交的那個真 repo**：本機設定被改成測試身分，之後的真實 commit 都掛著測試作者。

#### Human Explanation

1. 測試用 `spawnSync('git', …, { cwd: tmp })` 或 `git -C tmp`，以為已經隔離。但 `GIT_DIR` 環境變數優先於 cwd 與 `-C`。
2. 平常在終端機跑測試一切正常；只有從 pre-commit／pre-push hook 裡跑（且 git 有匯出 `GIT_DIR`，例如 linked worktree 或呼叫端已設定）才會中。所以很久都沒被發現。
3. 症狀不在測試本身：測試照樣通過，受害的是「之後」的 commit 作者欄位，而共用主線上的 commit 不能改寫。
4. 同一類還有作者變數：`git commit` 會把 `GIT_AUTHOR_NAME` 等匯出給 hook，讓固定樣本 repo 的作者斷言在 hook 裡失敗、在終端機通過。

#### Trigger

- 測試或工具在 hook 執行路徑中會呼叫 `git init`／`git config`／`git commit`。
- 共用主線出現 `fixture@example.invalid` 之類的測試身分作者。
- 同一支 git 固定樣本測試在終端機過、在 hook 裡失敗（或反過來）。

#### Evidence

- Tool: `git log --author`、對照兩支測試的 git helper；以「誘餌 repo」重現：`GIT_DIR=<decoy>/.git GIT_WORK_TREE=<decoy> node <舊版測試>` → 誘餌 repo 的 `user.name` 被寫成測試身分；修正版不寫。
- Evidence path: 專案 repo 的修正 commit（說明與重現方式在 commit message）。

#### Generalized Lesson

1. **任何會建立或設定 git repo 的固定樣本，第一件事是清掉 git 的 repo-local 環境變數**（`git rev-parse --local-env-vars` 列出的那組）與 `GIT_AUTHOR_*`／`GIT_COMMITTER_*`，而不是依賴 cwd 或 `-C`。最好集中在一個共用 helper，並讓靜態檢查找出「spawn git 卻沒用 helper」的測試。
2. **驗證隔離要用誘餌，不是看測試通過。** 設一個假的 `GIT_DIR` 指向誘餌 repo 再跑測試，事後檢查誘餌有沒有被動到；「測試綠」證明不了沒有副作用。
3. **身分類副作用要追到下游。** 測試身分出現在共用分支時，先找出是哪個測試的 helper 外洩，再通知受影響的機器檢查並清除本機 `.git/config` 的 `user.name`／`user.email`。

#### 再發（2026-12-03）：linked worktree 的 `GIT_DIR` 讓 `git init` 把共用 repo 變成 bare

- **新的機制**：在 linked worktree 裡 commit 時，hook 匯出的 `GIT_DIR` 指向 `.git/worktrees/<name>`。固定樣本在暫存資料夾跑 `git init`，git 依「有 `GIT_DIR`、沒有 work tree」把它當成 bare 重新初始化，寫進**共用的** `.git/config`：`core.bare = true`。所有 worktree 立刻都變成 `must be run in a work tree`，包括同時在跑的其他 session 的 pre-push；那邊的快取查詢因為 git 出錯而多跑（fail closed），沒有誤略過。`git config user.*` 也照舊寫進去。
- **怎麼再發的**：這個 repo 已經有隔離 helper，大部分測試也都用了；但隔離是**逐檔自願**。這次是在一個原本不碰 git 的既有測試檔裡，新增了一段建 repo 的區塊，那個檔頂端沒有清環境。上一條 lesson 已建議靜態檢查，但沒落地。
- **補強的規則**：
  1. 靜態檢查要以「會建 repo 的測試」為範圍，掃描全部測試檔，而不是列舉已知的檔案：凡是出現 `git init` 的測試檔，都必須 import 隔離 helper，或在任何 git 呼叫前刪掉 `GIT_*`。新增的區塊、新增的檔案都會被抓到。
  2. 重現時讓 `GIT_DIR` 指向**誘餌 repo 的 linked worktree gitdir**（`<decoy>/.git/worktrees/<wt>`），再檢查誘餌主 repo 的 `core.bare`／`user.*`；只指向一般 repo 的 `.git` 時看不到 bare 被翻轉。
  3. 事故處理：先把共用設定改回（`core.bare false`、移除測試寫入的 `[user]`；用近期 commit 的作者確認原本的身分），再查同時段其他 session 的驗證紀錄，確認只是多跑、沒有誤略過。

#### Agent Action

- 先做：任何會 `git init`／`git config`／`git commit` 的測試，在第一個 git 呼叫前清掉 `git rev-parse --local-env-vars` 與作者變數；靜態檢查掃全部含 `git init` 的測試檔。
- 不要做：不要依賴 cwd／`-C`、也不要用「已知檔案白名單」當隔離保證。

#### Goal / Action / Validation

- Goal: hook 路徑上的 git 固定樣本不能改寫被提交的真 repo（身分與 `core.bare`）。
- Action: 共用隔離 helper ＋涵蓋全部 `git init` 測試的靜態檢查；誘餌用 linked worktree gitdir。
- Validation or reference source: 設 `GIT_DIR` 指向誘餌 worktree gitdir 後跑測試，誘餌主 repo 的 `core.bare`／`user.*` 不變；未清環境的對照組會變。

#### Applies When

- 測試或工具會在 git hook／linked worktree 匯出的環境裡建立或設定 git repo。
- 共用主線出現測試身分作者，或工作樹突然變成 bare。

#### Does Not Apply When

- 測試只讀 git、從不 `init`／`config`／`commit`。
- 子程序已明確清空 repo-local `GIT_*` 與作者變數，且有誘餌正反對照。

#### Validation

誘餌正反對照：未隔離時 `user.*`／`core.bare` 被改；隔離後不變。靜態檢查對新增的含 `git init` 測試檔必須失敗直到接上 helper。

#### Promotion Target

- `enforcement/failure-patterns/`（若升級為跨工具 hook 隔離規則）或保持 candidate history

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- [x] `feedback/history/development-guidance/common/README.md`（既有索引列）
- [ ] 靜態檢查落地（專案側；本條只記方法）
- 依 reusable-guidance-boundary：具體 commit／機器細節留專案；本條只保留機制與驗證法。

#### Transfer Contract

- Inputs: hook／worktree 匯出的 `GIT_*`；會 `git init`／`git config` 的測試。
- Mechanism: `GIT_DIR` 優先於 cwd／`-C`；指向 worktree gitdir 且無 work tree 時 `git init` 會把共用 repo 當 bare 重寫。
- Decision: 建 repo 前清環境；靜態檢查以「含 `git init` 的檔」為範圍；誘餌用 worktree gitdir。
- Verification: 誘餌正反對照；未隔離對照組必須改到誘餌設定。
- Counterexample: 只讀 git、或不在 hook／worktree 環境跑的測試。
- Transfer case: 任何在 CI hook、git wrapper、或 nested worktree 裡 spawn git 的測試固定樣本。

#### Intelligence Review

- Decision: deferred
- Reason: 第三次再發補強靜態檢查範圍；跨 repo 落地仍待第二個 consumer。
- Target: none
- Revisit: 第二個專案出現同機制，或要把 helper 升成 enforcement failure pattern 時

#### Abstraction Check

- Swap-project test: PASS — 任何在 hook／worktree 環境建立 git 固定樣本的專案都會踩同一優先序。
- Project evidence kept in: `<PROJECT_ROOT>` 的修正 commit 與 session transcript
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
