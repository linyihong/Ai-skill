> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-18 - `@defer` 只切得出 standalone 元件；下載失敗的動態 import 在重新整理前重試無效

Status: candidate

#### Reuse Evidence

同一個 repo 的四個前端 build 量到；瀏覽器重試行為只在 Chromium 149 實測。

#### One-line Summary

把對話框包進 `@defer` 後 bundle 沒變小，多半是 import 了 NgModule（`DialogModule`）；改 import standalone 類別（`Dialog`），且該類別只能出現在 defer 區塊。延後載入的東西要有下載失敗時的替代內容，不能只靠重試。

#### Human Explanation

範本寫了延後載入，不代表建置工具真的切開；只要同一個類別還從別處被引用，它就留在初始檔案。切開後又多了一個會失敗的下載，重要內容需要替代方案。

#### Trigger

- 加了 `@defer` 或動態 import，初始 bundle 大小不變。
- 延後載入的是警示、確認這類不能漏掉的內容。

#### Evidence

- 初始程式 982→797 KB、1025→787 KB（未壓縮）；只包 `@defer` 而仍 import module 時沒有縮小。
- 斷網觸發一次失敗後恢復連線，同一個 `import()` 仍失敗，重新整理才成功。

#### Generalized Lesson

延後載入有沒有生效要看 production build 的初始檔案清單，不看範本語法。`ng serve` 會把 defer 區塊全部載入，量不出來。

#### Agent Action

1. 改 import standalone 類別，並確認同檔沒有其他地方使用它。
2. 比較 production build 的初始 JS 大小。
3. 必須讓人看到的內容：加 `@error` 區塊直接顯示同樣文字與按鈕，並用預先下載降低失敗機會。
4. 手動觸發的內容：離線時先擋，失敗後提示重新整理。
5. 元件測試要主動 render defer 區塊；另加一個攔截 chunk 下載的瀏覽器測試。

#### Goal / Action / Validation

- Goal：少用的元件不拖慢第一次開啟，也不會因下載失敗而消失。
- Action：standalone import、`@error` 替代內容、離線防護。
- Validation：初始 JS 前後大小，加上攔截下載的瀏覽器測試。

#### Applies When

- Angular 17 以上、使用 `@defer` 或動態 import 的單頁應用。

#### Does Not Apply When

- 初始畫面一定會用到的元件。

#### Validation

正式建置的初始檔案變小；攔截該檔案的下載後，使用者仍看得到替代內容。

#### Promotion Target

- `workflow/software-delivery/web-load-performance.md`

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- 已由 [`web-load-performance.md`](../../../../workflow/software-delivery/web-load-performance.md) 連結，並更新本分類 [`README.md`](README.md)。
- 專案路徑與測試名稱留在專案文件，不搬入共用庫。

#### Transfer Contract

- Inputs: 支援延後載入區塊的前端框架、正式建置的檔案清單
- Mechanism: 整包模組或其他引用會讓類別留在初始檔案；瀏覽器可能記住失敗的動態下載
- Decision: 類別只在延後區塊使用才延後；不能漏看的內容必須附替代畫面
- Verification: 比較初始檔案大小；攔截下載後檢查替代內容是否出現
- Counterexample: 第一個畫面就會用到的元件，延後只會多一次往返
- Transfer case: 其他框架以動態 import 載入對話框或圖表元件

#### Intelligence Review

- Decision: method-only
- Reason: 增量是檢查建置結果與處理下載失敗的操作步驟。
- Target: workflow/software-delivery/web-load-performance.md

#### Abstraction Check

- Swap-project test: PASS — 換成其他框架的動態載入，仍要看建置結果並處理下載失敗
- Project evidence kept in: `<PROJECT_ROOT>/` 的測試與 commit 紀錄
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
