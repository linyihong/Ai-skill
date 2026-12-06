> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的 commit 與 session transcript。

### 2026-12-03 - 指定工具的 config 檔會整個取代內建預設；掛點晚於要涵蓋的工作時，改從程序開始時間證明穩定

Status: candidate

#### Reuse Evidence

單一專案，一次實作（影子）：要在 Angular 的 Karma 測試加一個自訂 reporter。

- **預設被取代**：唯一的掛法是在 `angular.json` 指定 `karmaConfig`。一指定，builder 就不再套用內建 config。照抄 `@angular/build` 的內建 config 後，測試跑了「0 of 0 SUCCESS」，exit 0。
  - 實際執行的是 `@angular-devkit/build-angular:karma`，它的 `builderMode` 預設是 `browser`（webpack），需要另一個 framework。
  - 改成照抄 devkit 的內建函式就恢復成 47 of 47。測試改成從安裝的 builder 原始碼抽出這個函式求值、逐項比對。
- **掛點太晚**：builder 先編譯完，才載入 Karma config。在 reporter 裡算「開始時指紋」，涵蓋不到編譯期間的改檔。
  - 改成用 config 載入時的 `Date.now() - process.uptime()*1000` 當起點：結束時先算指紋，再確認所有輸入檔與輸入資料夾的 `max(mtime, ctime)` 都不晚於起點。
  - 實機：執行中改檔再還原，內容與指紋都相同，照樣被擋。

#### One-line Summary

替工具指定 config 檔之前，先找出它在沒有 config 時實際用的內建預設（注意預設模式），重現後拿安裝版本的函式比對；掛點若晚於要證明的工作，就從程序開始時間證明期間沒有改動。

#### Human Explanation

1. 「0 of 0 SUCCESS」是通過，不是錯誤。少了 framework 的測試設定會安靜地什麼都不測，只看 exit code 看不出來。
2. 工具常有兩條路徑，例如新舊 builder、esbuild 與 webpack。要先確認實際走哪條，再抄那條的預設；看到哪份原始碼就抄哪份，很容易抄錯。
3. 重現預設必須有守門測試，從安裝的套件求值比對；只比對當下的樣子會在升級後悄悄漂移。
4. 程序開始時間一定早於程序內的所有工作，所以「起點之後沒有任何輸入的 mtime 或 ctime 變過」可以涵蓋看不到的前段。ctime 無法用一般手段設回去，可以擋掉保留 mtime 的複製。

#### Trigger

- 為了加 reporter、plugin、hook 而替工具指定 config 檔（Karma、Jest、Playwright、ESLint、MSBuild 等）。
- 要證明某段執行看到的輸入，但最早能掛上的時間點已在工作開始之後。

#### Generalized Lesson

1. **先找出實際預設，再取代。** 讀工具「沒有 config 時」的程式路徑，包括預設模式選擇，不要只讀文件或另一個套件的同名函式。
2. **重現的預設要有漂移測試。** 從安裝的套件取得官方預設來比對，升級後不一致就紅。
3. **測試數量也是結果。** 自訂測試設定上線前，先比對前後執行的測試數，不能只看 exit code。
4. **掛點晚，就從程序起點證明穩定。** 起點是程序開始時間；結束時先取內容指紋，再確認輸入檔與資料夾的 mtime 與 ctime 都不晚於起點。順序不能反。

#### Evidence

- Tool: Angular Karma／devkit builder；從安裝套件求值內建 config；mtime／ctime 穩定度檢查。
- Sanitized excerpt: 指定 `karmaConfig` 後抄錯套件預設 →「0 of 0 SUCCESS」exit 0；改抄實際路徑後恢復完整件數；執行中改檔再還原仍被 ctime／起點檢查擋下。
- Evidence path: `<PROJECT_ROOT>` 影子實作與 session transcript。

#### Agent Action

- 先做：指定工具 config 前重現「實際執行路徑」的內建預設，並用安裝版本函式做漂移測試；比較前後測試數。
- 不要做：不要只看 exit code，也不要抄同名但不同模式／套件的預設。

#### Goal / Action / Validation

- Goal: 自訂 config 不靜默丟掉預設；晚掛點仍能證明輸入穩定。
- Action: 對齊實際預設＋漂移測試；程序起點＋指紋後再查 mtime／ctime。
- Validation or reference source: 缺 framework 的設定必須被測試數斷言抓到；執行中改檔必須被穩定度檢查擋。

#### Applies When

- 為加 reporter／plugin 而替工具指定完整 config 檔。
- 最早掛點已晚於編譯或其他輸入讀取。

#### Does Not Apply When

- 工具是合併／extend 設定，不是整份取代。
- 掛點早於全部輸入讀取，且可用內容指紋涵蓋。

#### Validation

上線前比對測試數；漂移測試在改官方預設後應紅；執行中改輸入後還原內容仍應因 ctime／mtime 失敗。

#### Promotion Target

- `analysis/ai-augmented-delivery/` 工具閘／reporter 設計相關文件（候選）

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- [x] `feedback/history/development-guidance/common/README.md`
- 依 reusable-guidance-boundary：Angular／Karma 專名留 Evidence；Lesson 寫成通用工具 config 取代行為。

#### Transfer Contract

- Inputs: 工具「無 config」時的實際程式路徑、安裝套件中的預設函式、程序起點時間。
- Mechanism: 指定 config 常整份取代內建；抄錯路徑會空跑仍成功；晚掛點看不到前段改檔。
- Decision: 先對齊實際預設並做漂移測試；晚掛點改用程序起點＋指紋後的 mtime／ctime。
- Verification: 測試數前後相等；執行中改檔被擋。
- Counterexample: 設定是合併而非取代；掛點已涵蓋全部輸入窗。
- Transfer case: Jest／Playwright／ESLint／MSBuild 為加 reporter 而放入完整設定檔。

#### Intelligence Review

- Decision: deferred
- Reason: 單一工具鏈影子實作；方法可搬但尚未第二個宿主。
- Target: none
- Revisit: 第二個「整份取代預設」的工具閘採用時

#### Abstraction Check

- Swap-project test: PASS — 任何「給完整 config 就取代內建預設」的工具都適用。
- Project evidence kept in: `<PROJECT_ROOT>` 影子實作
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
