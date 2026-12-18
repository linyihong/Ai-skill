> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-17 - 跨 lib 的根入口 import 會把對方所有頁面帶進來；先確認 LCP 元素，再用模組圖追鏈

Status: candidate

#### Reuse Evidence

同一天在兩個站群（WMS、MES）各自重現並修正，但同一個 repo、同一位工程師；換 repo 套用前維持 candidate。

#### One-line Summary

某頁 LCP 比同類頁慢好幾秒時，先看 Lighthouse 的 LCP 元素是不是頁面內容，再用 bundler 的模組圖（esbuild `--stats-json` 的 inputs）從該頁 BFS 到不該出現的模組；最常見的鏈是「只要一個 service，卻 import 了別的 lib 的根 barrel」，而 barrel 裡 re-export 的帶裝飾器頁面類別不會被 tree-shake。

#### Human Explanation

兩個陷阱連在一起：

1. **量到的不是頁面**：本機量 WMS 時沒開 MES，轉送 API 回 503，殼層錯誤橫幅成了 LCP 元素，數字跟著頁面總下載量起伏，看起來像頁面慢。改開 MES 後 LCP 元素才變成頁面內容；數字幾乎沒變，但這次才是真的在量頁面。
2. **barrel 帶頁面**：`/receiving` 只用材料 lib 的一個 service，卻 `import { X } from 'materials'`（根入口）；根入口 re-export 倉儲設定頁 → 該頁 import 出庫 lib 根入口 → 出庫所有頁面。Angular 元件類別有靜態欄位與裝飾器，bundler 視為有副作用，re-export 了就留下。窄入口也一樣：入口檔每多 re-export 一個用到大 client 的 service，所有 import 該入口的地方都帶著它。

#### Trigger

- 同站類似頁面 LCP 差 2 秒以上、下載量差數百 KB。
- lib 之間用根入口互相 import service／token。

#### Evidence

- WMS `/receiving` 9.0 → 6.6 秒、`/cycle-counts` 8.3 → 6.4 秒（手機，同輪）。
- MES 工單 routes chunk 可達原始碼 5.5 MB → 1.3 MB；工單頁手機 LCP 各降 1.8–2.3 秒。
- 41 處跨 lib 根入口 import 全部改窄入口，閘門清單清空。

#### Generalized Lesson

延後載入切出的 chunk 只有在 import 圖真的斷開時才省得到；一個 barrel import 就能把整個 lib 接回來。度量要量「該頁從 route 入口靜態可達、且不在初始 bundle 的模組」，不是 chunk 檔名或總 KB。

#### Agent Action

1. 先讀 LCP 元素（`largest-contentful-paint-element`），確認是頁面內容；若是錯誤橫幅或通知，先修量測環境。
2. 用 stats JSON 的 inputs 建靜態 import 圖，從頁面元件與 route 入口 BFS，列出「可達但不屬於本頁」的 lib 與最短鏈。
3. 改成窄入口：service／token 放 `composition`、被嵌入的元件放 `panels`；入口只放對方真正用到的東西。
4. 只需一兩個 API 呼叫時，用生成的 `Api.invoke(fn)` 而不是整個生成 service 類別。
5. 加機械閘：lib 不得 value import「會 re-export 頁面元件」的別 lib 根入口；既有案例列清單只減不增。
6. 每一步重建並重跑可達性，再量 LCP。

#### Goal / Action / Validation

- Goal：每頁只下載自己的程式。
- Action：窄入口、拆出 providers、單一 fn 呼叫、靜態閘。
- Validation：模組圖可達量前後比較＋同輪手機 Lighthouse 前後比較＋頁面實際開啟無 DI 錯誤。

#### Applies When

- 多 lib monorepo、tsconfig paths 直接指向原始碼、bundler 做 code splitting。

#### Does Not Apply When

- lib 以 `sideEffects: false` 發佈成套件且元件無頂層副作用，tree-shaking 已能剔除未用的 re-export。
