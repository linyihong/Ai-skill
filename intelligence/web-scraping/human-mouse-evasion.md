# Human Mouse Movement & Pointer Event Evasion

整理自 Sylvestre Graziani 的實測研究 [I spent 4 days trying to fake a human mouse](https://sylvestre.dev/blog/human-mouse-movement)（2026-12-23），用於指導瀏覽器自動化中的指標模擬與反偵測設計。

## 核心結論

只把滑鼠軌跡畫成「像真人的曲線」通常不足以通過反機器人偵測。反爬系統除了檢查軌跡形狀與速度，還會直接檢查瀏覽器送出的底層指標事件屬性（按壓時間、點擊偏移、`pressure`、整數座標、跨 iframe 連續性與 `getCoalescedEvents()`）。

## 一、軌跡與速度模型

| 方法 | 速度曲線特徵 | 風險與限制 |
| --- | --- | --- |
| 單次瞬移 / 等距直線（`steps`） | 瞬間到達或固定步長 | 最容易被偵測（直線度 1.00、速度零變化） |
| 貝茲曲線（等距取樣） | 弧線正確，但全程等速 | 速度仍是平的，容易被抓 |
| 貝茲 + Minimum Jerk | 單峰對稱鐘形（峰值在 50%），公式：`10u³ - 15u⁴ + 6u⁵` | 峰值過於規律、缺乏末端修正 |
| 雙段 Minimum Jerk + Fitts's Law | 主移動（快速接近）+ 重疊啟動的末端微調，時間依 `a + b × log2(distance / width + 1)` 乘上 log-normal 變異，並加入隨速度放大、接近目標衰減的噪聲 | 單次接近真人，但大量重複時變異範圍仍小於真人（峰值集中在 28–36%，真人為 11–48%） |
| 真人錄製軌跡重播（如 `cursory`） | 從真實錄製庫挑選相近軌跡做旋轉、縮放與微彎 | 公開資料集可被比對識別（單次 5% 誤報率下可抓出約 31%，多動作 session 風險累積） |

## 二、重播排程（避免延遲累加）

不要用「送一個點 → 固定 sleep」的方式重播。每次瀏覽器協定呼叫（如 CDP `mouse.move`）本身就會耗時 10–15 ms，直接疊加會把 700 ms 的移動拉長到 1,300 ms 以上，徹底破壞速度曲線。

正確做法是記錄起始單調時鐘（monotonic clock），每步計算 `wait = startTime + stepTime - now`，只在 `wait > 0` 時等待，落後則立即送出。

## 三、比軌跡更關鍵的底層事件信號

| 檢查項目 | 真人特徵 | 自動化常見破綻 | 緩解方式 |
| --- | --- | --- | --- |
| 座標精度 | 無縮放螢幕下皆為整數像素 | 曲線生成器送出小數（如 `87.02`），導致 `pointermove` 與 `mousemove` 不一致 | 每步四捨五入為整數，且與前一點相同時跳過不送 |
| 按壓時間（hold） | 數十至一百多 ms | 預設 `click()` 為 0–0.3 ms | 拆成 `down()` → 隨機停頓（約 50–130 ms）→ `up()` |
| 點擊位置偏移 | 偏離元素正中心 | 預設點擊正中心（offset = 0 px） | 在元素安全範圍（如寬高 30%–70%）內隨機取點 |
| 點擊壓力（`pressure`） | `pointerdown` 時為 `0.5`（W3C 規範） | 舊版 Playwright（< 1.53）、Puppeteer 或未帶 `force` 的 CDP 為 `0` | 升級自動化引擎（Playwright >= 1.53）或在 CDP 明確帶入 `force` |
| 跨 iframe 進入 | 從主頁邊緣連續進入 iframe | 直接瞬移到 iframe 內部深處（大 jump + 高 depth） | 從當前游標位置逐步移動跨越 iframe 邊界 |
| iframe `screenX/Y` | 反映真實螢幕座標 | Chrome < 142 經 CDP 點擊 iframe 時將 `clientX/Y` 直接抄成 `screenX/Y` | 確保瀏覽器核心 >= Chrome 142 |
| 合併事件數（`getCoalescedEvents()`） | 高回報率滑鼠在單一畫面幀內平均合併多筆（如 3.86 筆），滑鼠頻率 ≠ 螢幕更新率 | 逐點等待 CDP 回應導致每筆 `pointermove` 永遠只有 1 筆，且頻率等於螢幕 Hz | 純瀏覽器協定難以偽造；若目標站點嚴格驗證此項，需改採 OS 層輸入或人機協作 |

## 實作檢查清單

1. 確認瀏覽器版本 >= Chrome 142、Playwright >= 1.53（避免 `screenX/Y` 與 `pressure=0` 的已知破綻）。
2. 所有移動座標取整並去除連續重複點；重播使用絕對時鐘對齊而非固定延遲。
3. 採用 Fitts's Law 時間分佈 + Minimum Jerk（建議含末端微調與適度噪聲）。
4. 點擊一律隨機偏移中心並保留自然按壓時間；跨 iframe 操作必須由外部邊緣移入。
5. 若事件細節已全數修正仍被攔截，優先排查 `getCoalescedEvents()`、TLS/瀏覽器指紋與 IP 信譽，而非繼續微調曲線形狀。

← [Back to web-scraping intelligence](README.md)
