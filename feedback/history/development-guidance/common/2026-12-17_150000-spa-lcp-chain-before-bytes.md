> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-17 - SPA 手機 LCP：先拆循序下載鏈，再看位元組；分數要看 LCP 數字

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。單一專案三個 Angular SPA 量測得出；第二專案套用前不升 validated。

#### One-line Summary

手機 Lighthouse LCP 幾乎全是 render delay 時，先把 network 依請求時間分成「波次」並對每波分類（路由群組、Http 策略、翻譯、頁面程式），找出頁面用不到卻擋在前面的波次；空路徑 lazy 群組與被 app initializer 延後的下載是常見來源。

#### Human Explanation

Lighthouse 手機模擬（150 ms RTT、約 1.6 Mbps、CPU 4 倍慢）用整個載入過程重算 LCP，所以兩件事決定它：循序下載的層數（每層至少一個 RTT），以及 LCP 前下載的總位元組。

這次的頁面 LCP 10.5 秒，本機實測才 0.36 秒。把 180 個請求依時間分波後看到：

1. 路由要先下載兩個 `path: ''` + `loadChildren` 群組（首頁、庫存），找不到相符才輪到本頁路由。router 會為每個網址嘗試空路徑群組，且 `canMatch` 之前就無法判斷，除非群組自己宣告網址（`pathMatch: 'full'` 或 `canMatch` 比對路徑前綴，兩者都在下載前判斷）。
2. 延後載入的 Http 策略由路由 `canMatch` 觸發，但 app initializer（session 檢查）會擋住第一次導航，所以下載排在 session 回應之後。改成 app init 時就開始下載（不等它），路由守衛等同一個 promise。

改完約少 300 KB，LCP 10.5 → 8.2 秒；但效能分數沒動，因為手機 LCP 超過約 6 秒時分數幾乎是 0。要用 LCP 秒數與位元組判斷進展，分數要到 4 秒附近才會反映。

#### Trigger

- 手機 LCP 遠大於本機實測 LCP，breakdown 中 render delay 佔大部分。
- network 清單中有大量請求在頁面本身的 route chunk 之前。

#### Evidence

- 三個 SPA、各 5–7 頁，手機、每頁 3 次中位數，改前改後同一台本機 host。
- 自動檢查：在路由檢查閘加「host 的空路徑 loadChildren 群組必須宣告網址」，對改前路由表抓到兩個群組。

#### Generalized Lesson

LCP 是「頁面需要的東西最晚何時到」。先確認擋在前面的每一波是不是這頁需要；不需要的波次靠路由宣告或提前並行移除，需要的再談縮小位元組。分數是非線性的，中段改善不會反映在分數上。

#### Agent Action

1. 從 Lighthouse JSON 的 `network-requests` 依 `networkRequestTime` 分波，對照 build 產物內容分類每個 chunk。
2. 檢查空路徑 lazy 路由、app initializer 之後才開始的下載、全站一次載入的翻譯或設定。
3. 改前改後用相同頁面、多次中位數比較 LCP 秒數與傳輸量，不只比分數。
4. 把「空路徑群組要宣告網址」這類規則放進既有靜態閘，並用改前版本確認會抓到。

#### Goal / Action / Validation

- Goal：降低手機 LCP。
- Action：移除頁面不需要的循序下載波次，再處理大宗位元組。
- Validation：同頁同條件改前改後 LCP 與 KB 中位數；靜態閘在舊路由表上會失敗。

#### Applies When

- 使用 lazy routes 的 SPA，有空路徑群組或延後載入的 provider。

#### Does Not Apply When

- LCP 由伺服器回應時間（TTFB）或單一大圖決定時。

#### Validation

改前改後量測表；路由測試以真實 router 導航確認不相符的群組 loader 沒被呼叫。

#### Promotion Target

前端效能檢查清單（Lighthouse 判讀）。

#### Promotion Record

尚未提升。
