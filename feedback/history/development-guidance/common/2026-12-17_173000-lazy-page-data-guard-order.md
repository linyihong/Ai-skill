> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-17 - 按頁面延後載入資料：在 canMatch 起跑、canActivate 只等，且別在啟動時預抓

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。一個 Angular SPA（WMS 翻譯按頁面載入）三個變體 A/B 得出；第二個情境套用前不升 validated。

#### One-line Summary

把「全站一次載入」的資料（翻譯、設定）改成按頁面載入時，Angular router 是先跑守衛、後下載 `loadComponent`，所以下載要在 canMatch 起跑、canActivate 只等同一個 promise；每多一層動態 import 就多一個下載波次；在 app 啟動時預抓反而拖慢 FCP。

#### Human Explanation

Angular router 的順序是：canMatch → loadChildren → canActivate／resolve → loadComponent。若在 canActivate 才開始下載頁面資料並等待，元件 chunk 的下載會排到資料之後，兩波變循序。資料在 canMatch（下載 route chunk 之前）起跑，到 canActivate 時通常已到，等待幾乎不花時間。

三個變體的手機 Lighthouse 實測（同頁、3 次中位數）：

1. 資料 loader 用動態 import（loader chunk → JSON chunk 兩波）：多數頁 LCP 降 1.5 秒，但 `/transfers` 反而慢 0.3 秒。
2. loader 改靜態 import（只剩 JSON 一波）＋ app 啟動時預抓目錄與對照表：`/transfers` 8.2 → 6.2 秒，但所有頁 FCP 慢 0.2 秒——預抓在 HTTP/1.1 的 6 條連線上和首屏請求搶位置。
3. 保留靜態 import、拿掉啟動預抓（canMatch 時並行抓）：全部頁面最好，FCP 也比原版快。

#### Trigger

- 想把全站共用、但各頁只用一部分的資料改成按頁面載入。
- 在路由守衛裡等待資料，或在 app initializer 裡「先預抓比較快」的直覺。

#### Evidence

- WMS 七頁手機 LCP：原版 7.9–10.6 秒，變體 3 為 5.9–8.9 秒；FCP 3.57 → 3.48 秒。
- router 原始碼：`loadComponents` 在 `checkGuards` 與 `resolveData` 之後。

#### Generalized Lesson

延後載入的成本是波次，不是位元組。每加一層 import、每把起跑點往後放一步，就多一個 RTT；而「提早」也有代價：不在首屏關鍵路徑上的請求放到啟動時，會佔住首屏需要的連線。起跑點放在「已知要哪些資料、但頁面程式尚未下載」的那一刻。

#### Agent Action

1. 讀所用 router 的導航管線，確認哪一步下載程式碼、哪一步跑守衛。
2. 在最早知道目標頁的守衛（Angular：canMatch）起跑，在元件需要前的守衛等同一個 promise。
3. 數清楚資料要經過幾層 chunk；能靜態合進已在路上的 chunk 就合。
4. 不要只量 LCP：同時看 FCP，啟動預抓的副作用會先出現在 FCP。
5. 用安全網兜底（缺資料時顯示空值並補載），讓對照表漏列只影響時間、不影響正確性。

#### Goal / Action / Validation

- Goal：按頁面載入，降低首屏 LCP 而不拖慢 FCP。
- Action：canMatch 起跑、canActivate 等待、靜態合併 loader、不在啟動時預抓。
- Validation：同頁同條件，多個變體的 FCP 與 LCP 中位數比較。

#### Applies When

- Angular（或類似先守衛後下載元件的 router）SPA，資料可依路由前綴決定。

#### Does Not Apply When

- 資料本身就在首屏關鍵路徑上（殼層一定會用），那就該隨啟動載入。

#### Validation

三個 build 變體的手機 Lighthouse 表；單元測試以真實 router 驗證頁面在資料到齊後才啟動。

#### Promotion Target

前端效能檢查清單（延後載入）。

#### Promotion Record

尚未提升。
