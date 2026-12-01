> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-01 - Lobby/catalog card art: UIWeb silence + no tall remote textures ⇒ local/non-readable GPU path

Status: candidate

#### Reuse Evidence

尚未有獨立重用證據，維持 candidate。目前只在單一 Unity IL2CPP 目標的 lobby／catalog 卡片原圖 hunt 中觀察到，並以同一 session 的 cache-clear、PrepareUrl hook、tall-aspect UIWeb dump、imgcache 解碼交叉驗證。

#### One-line Summary

當清除遠端圖快取後 PrepareUrl／Prefetch 不出現卡片 URL，且 live `UIWebImage` 中也沒有 tall-aspect 可 Encode 紋理時，停止 CDN 檔名猜測；改走 readable blit／**live `RenderTexture` 動態圖集 dump**／AssetBundle／非 PrepareUrl 的 HTTPS 載入器。

#### Human Explanation

同一 lobby 裡，機台方圖／高卡常走可 Encode 的遠端 `UIWebImage`；另一類活動／入口卡片卻可能是本機 AssetBundle 或不可讀 GPU 紋理。若只靠「清空 imgcache → 重開 UI → hook PrepareUrl」會得到空結果，容易誤判成「還沒觸發載入」而繼續猜 CDN 路徑。真正的分流訊號是：遠端 hook 安靜 **且** tall-aspect UIWeb 紋理計數為 0，同時畫面仍顯示完整卡片。

#### Trigger

- 要拉取 lobby／catalog 左側或其他非標準比例的卡片原圖。
- 已確認畫面在目標 UI，但 PrepareUrl／Prefetch hook 在 cache clear 後不吐相關 URL。
- `FindObjectsOfTypeAll(UIWebImage)` 很多，卻沒有符合卡片長寬比、可 `EncodeToPNG` 的 Texture2D。

#### Evidence

- Tool: Frida IL2CPP（PrepareUrl／Prefetch hooks、`UIWebImage` 紋理列舉、`EncodeToPNG`）、裝置圖快取解碼
- Sanitized excerpt: cache clear 後重開目標 UI 只見到無關遠端圖；UIWeb 實例數百但 tall-aspect 可 dump 紋理為 0；快取中 tall RGB blob 僅為漸層／chrome，與卡片插畫相關度低
- Evidence path: `<PROJECT_ROOT>/` 工作筆記（具體 URL／檔名／裝置留在專案）

#### Generalized Lesson

對 Unity IL2CPP lobby／catalog 卡片原圖做三分流，不要在第一條路上空轉：

1. **Remote-readable path**：PrepareUrl／Prefetch 有具體相對路徑，且 `UIWebImage` 紋理可 `EncodeToPNG` → 拉 CDN／快取原圖。
2. **Remote-but-silent path**：UI 顯示完整，但 cache clear 後 PrepareUrl 安靜 → 不要無限猜檔名；改 hook 更底層的 `UnityWebRequest`／平台 HTTP，或確認是否根本不走遠端。
3. **Local／GPU-non-readable path**：UIWeb tall 計數為 0 且 Encode 幾乎只剩 font／atlas → 改 Graphics.Blit→ReadPixels（或 AssetBundle／Addressables 抽取），停止把「更多 CDN 404」當進度。
4. **Dynamic RT atlas path**（路徑 3 的常見下一步）：對所有 live `Texture2D` 做 tall-aspect blit 仍抽不到卡片插畫，但畫面可見 → **不要**認定「沒有 GPU 紋理」。改 `FindObjectsOfTypeAll(RenderTexture)`，在渲染執行緒上 `set_active`→`ReadPixels`→PNG；插畫常被 pack 進 **方形**動態圖集（例如 1024²／2048²），與其他遠端 tile 同 atlas。之後用連通域／色相篩選切出 tall island，而不是只掃 `h/w≥1.2` 的獨立 Texture2D。

imgcache 的 tall blob 需用正確 header／通道／Y-flip 解碼後再做相關度；解出來若是純漸層／邊框，那是 chrome，不是插畫本體。UnityCache／AssetBundle 名稱掃描無 tall 命中 **不**否證路徑 4。

#### Agent Action

- 先同時收集三個訊號：PrepareUrl 日誌、tall-aspect UIWeb dump 數、畫面仍可見卡片。
- 若 1＋2 為「安靜／0」且 3 為「可見」，立即切換到 blit／bundle，而不是再加一輪 CDN 名稱列表。
- 若 Texture2D blit 候選只有 reel strip／normal map／chrome，且 bundle corr 偏低 → 立刻 dump live `RenderTexture` 並做 island 切割。
- 不要把「機台高卡可 UIWeb dump」外推成「所有 tall 卡片都可 UIWeb dump」。
- 不要把 Focus／enum 數值偶然等於某個 `SlotsType` 常數當成卡片資源 id。

#### Goal / Action / Validation

- Goal: 用最少輪次判斷卡片原圖是遠端可讀、本機 bundle、還是動態 RT 圖集島。
- Action: cache-clear＋PrepareUrl 與 tall UIWeb dump 並行；雙失敗則 Texture2D blit／bundle；再失敗則 RT dump＋island。
- Validation or reference source: 遠端路徑下應出現可核對的 URL 與可 Encode 紋理；本機／RT 路徑下抽出的圖與無文案的畫面裁切目視一致（相關度可因 chrome／裁切框偏低，以構圖核對為準）。

#### Applies When

- Unity IL2CPP，lobby／catalog／活動入口同時存在遠端 tile 與本機卡片。
- 目標卡片比例與標準方圖／`2x1` 高卡不同，或疊了 UILabel 文案。

#### Does Not Apply When

- 已證明同卡片在 PrepareUrl 中有穩定 URL 且 UIWeb Encode 成功。
- 非 Unity／無 `UIWebImage` 管線的客戶端。

#### Validation

- PrepareUrl 日誌與 tall UIWeb dump 報告寫入專案工作目錄。
- 分流決策（remote vs local）在 FINDINGS／runbook 中顯式記錄。
- 若繼續 CDN 猜測，必須有新的 hook 證據（不是又一批 404）。

#### Promotion Target

- `analysis/unity/workflows/`（待第二個獨立目標出現相同三分流後再評估 procedure）

#### Promotion Record

尚未 promotion；保留為 candidate history。

#### Required Linked Updates

- 更新 [`unity-il2cpp/README.md`](README.md) 索引列（若該 README 維護索引表）。
- 已依 reusable-guidance-boundary 抽象化：產品名、CDN host、具體檔名、裝置序號只留在 `<PROJECT_ROOT>`。

#### Transfer Contract

- Inputs: live Unity IL2CPP process、可見的 lobby／catalog 卡片、可清的遠端圖快取、Frida PrepareUrl／UIWeb dump／Blit／RenderTexture dump 能力。
- Mechanism: 遠端可讀紋理會在 PrepareUrl 與 UIWeb Encode 至少一處露餡；本機／不可讀／**已 pack 進方形 RT** 的紋理可讓 tall Texture2D 掃描為空，但 RT dump 仍可見插畫島。
- Decision: 雙安靜 → 停 CDN 猜測；Texture2D blit／bundle 再空 → dump RenderTexture 並切 island。
- Verification: 分流後抽出的圖與無文案裁切構圖一致；或重新得到可核對的遠端 URL。
- Counterexample: 已知穩定走 UIWeb 的標準 tile／高卡，不必強制走 blit／RT。
- Transfer case: 其他 Unity 賭場／catalog 客戶端在「特殊入口卡 vs 標準遠端 tile」並存、且可能使用動態圖集時可套用同一分流。

#### Intelligence Review

- Decision: deferred
- Reason: 單一目標、單一 session；不夠升格 intelligence atom。
- Target: none
- Revisit: 第二個獨立 Unity IL2CPP 目標再次出現「PrepareUrl 安靜 + tall UIWeb 為 0 但卡片可見」時重評。

#### Abstraction Check

- Swap-project test: PASS — 拿掉具體遊戲／CDN／檔名後，「遠端 hook 安靜且無 tall UIWeb → 改 blit／bundle」仍成立。
- Project evidence kept in: `<PROJECT_ROOT>/` 工作筆記與 lobby tile 文件
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
