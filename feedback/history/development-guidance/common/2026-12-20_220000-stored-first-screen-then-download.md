> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-20 - 不做 SSR 的 SPA：先存好第一個畫面，再把程式下載移到繪製之後

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。四個站台屬於同一專案，共用程式，不算獨立情境。

#### One-line Summary

SPA 的不必要下載清完後，剩下的等待是「腳本到了才有畫面」；把頁面資料回來前的樣子存成 HTML 先顯示，再讓程式在第一次繪製後下載，手機分數可以穩定到接近滿分。

#### Human Explanation

縮小檔案到一定程度後，分數會停住，因為畫面仍要等框架啟動。預先畫面讓內容不等腳本，這一步對使用者有感。

之後分數仍會上下跳，因為模擬網路會把第一次繪製前完成的下載都算進去。把程式下載排到繪製後可以消除波動，但真實限速瀏覽器的時間幾乎沒變。兩者的效益不同，回報時要分開講。

#### Trigger

- 下載波次與位元組都整理過，FCP／LCP 仍貼著腳本執行時間。
- 同一頁多次量測的分數在 96 到 100 之間跳動。
- 想要 SSR 的效果，但不想增加伺服器端執行環境。

#### Evidence

- Tool: Lighthouse，正式建置、本機、每頁 5 次取中位數，29 頁。
- Sanitized excerpt: 手機版加預先畫面後由 83–92 升到 96–98；再改下載順序後 28 頁 100、1 頁 99。最後一頁的原因是轉圈圈使用圖示字型，改用 CSS 畫後 20 次都是 100。桌機全程 98–100。限速瀏覽器中，下載順序的改動讓頁面在慢速網路快約 0.04 秒、在 Wi-Fi 慢 0.02–0.04 秒。
- Evidence path: `<PROJECT_ROOT>/docs/frontend/design.md` 與對應 commit 訊息。

#### Generalized Lesson

先移除不需要的下載，再讓第一個畫面不依賴腳本，最後才調整下載順序。預先畫面是頁面的副本，只有在「由工具產生、自動比對、不含資料、不猜結果」時才安全；少了比對，它會在下次改版後顯示過時的畫面。

#### Agent Action

1. 依 [`web-load-performance.md`](../../../../workflow/software-delivery/web-load-performance.md) 的順序進行，不要一開始就做預先畫面。
2. 先挑一頁試做並量測，有效再推廣到其他頁與其他站台。
3. 等後端的內容用「正在讀取…」，失敗時移除。
4. 檢查第一個畫面是否仍觸發字型或圖片下載。
5. 回報時分開寫分數改善與真實時間改善。

#### Goal / Action / Validation

- Goal: 首次載入盡早看到正確內容，且分數不隨機波動。
- Action: 預先畫面、繪製後下載、第一個畫面不依賴字型。
- Validation or reference source: 改前改後多次中位數與範圍、限速瀏覽器時間、預先畫面與真正頁面的自動比對。

#### Applies When

- 需要登入、以腳本繪製的 SPA，頁面開頭的內容大多固定。

#### Does Not Apply When

- 已使用 SSR 或靜態產生，或 LCP 由伺服器回應時間、大圖決定。
- 第一個畫面完全由使用者資料決定。

#### Validation

關掉預先畫面或把程式下載移回繪製前，分數應回到原本範圍；改動頁面文字但不重新產生時，比對測試應失敗。

#### Promotion Target

- `workflow/software-delivery/web-load-performance.md`

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- 已新增 [`web-load-performance.md`](../../../../workflow/software-delivery/web-load-performance.md)，並更新 software-delivery README 與本分類 [`README.md`](README.md)。
- 專案頁面、路徑與逐頁分數留在專案文件，不搬入共用庫。

#### Transfer Contract

- Inputs: 以腳本繪製的頁面、正式建置、可重複的量測環境、可改寫首頁文件的伺服器或建置步驟
- Mechanism: 畫面依賴腳本時，首次繪製受下載與啟動時間限制；繪製前完成的下載又會被模擬網路計入
- Decision: 開頭內容固定就預存畫面；已有預存畫面才把程式下載移到繪製後；內容由資料決定就只放外框與讀取中文字
- Verification: 逐項關閉改動後重量，分數應退回；限速瀏覽器若顯示首次可見時間沒提早，預存畫面就沒有實際效益
- Counterexample: 已有 SSR、LCP 是大圖，或沒有外框就延後下載，只會讓空白畫面更久
- Transfer case: 其他框架寫成的後台系統，以建置腳本產生各路由的固定開頭畫面，不增加伺服器端繪製

#### Intelligence Review

- Decision: method-only
- Reason: 增量是操作順序、安全條件與驗證方式，沒有新的獨立判斷原則。
- Target: workflow/software-delivery/web-load-performance.md

#### Abstraction Check

- Swap-project test: PASS — 拿掉站台與框架名稱後，「先清下載、再存畫面、最後調順序」仍適用於其他 SPA
- Project evidence kept in: `<PROJECT_ROOT>/docs/frontend/design.md`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
