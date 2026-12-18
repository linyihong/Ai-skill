> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-18 - 自己量尺寸的第三方元件造成 CLS：先抓位移的 x/寬度，再在量完前隱藏

Status: candidate

#### Reuse Evidence

單一 repo、單一元件（FullCalendar 7 時間格）在兩個站台重現並修正；換元件套用前維持 candidate。

#### One-line Summary

Lighthouse CLS 來自第三方元件時，用 PerformanceObserver(layout-shift) 印出每個 source 的 previousRect/currentRect 四個值（含 x 與寬度）；若是元件「先畫一次、量完再畫一次」的水平位移，就在它的 mount hook 把 view 設 `visibility:hidden`，等 DOM 連續兩幀沒寫入再顯示（加 1 秒保底），不要在 ResizeObserver 裡觀察它。

#### Human Explanation

FullCalendar 7 第一次渲染時時間軸寬度未知，格子貼左；它的 ResizeObserver 量完標籤後重畫，整個格子右移約 72px，手機 CLS 0.3–0.65。只印 y/高度時位移看起來是 0，一度誤判為列高問題、去改時段標籤（無效）。隱藏期間的位移不計分、內容出現不算位移，所以隱藏到版面穩定即可。用 ResizeObserver 偵測「量完」會在元件自己的 RO 回呼中觀察較淺層元素，瀏覽器丟出 "ResizeObserver loop completed with undelivered notifications"，單元測試直接失敗；改用 MutationObserver 監看 style/class/childList，連續兩個 animation frame 無變動才顯示。

#### Trigger

- CLS 的 layout-shift 元素是第三方元件內部的 obfuscated class。
- 元件文件沒有固定該尺寸的選項。

#### Evidence

- `/mes/schedules` 手機 CLS 0.322 → 0、效能 52 → 68（兩個站台，各 3 次）；LCP 不變；月／週切換後 view 正常顯示。

#### Generalized Lesson

量位移要量完整矩形；第三方元件的兩段式版面不靠改選項就靠「穩定前不可見」。偵測穩定用 MutationObserver＋rAF，不要在別人的 ResizeObserver 週期裡加觀察者。

#### Agent Action

1. 抓 layout-shift entries 的 sources，印 x、y、width、height 的前後值。
2. 確認元件有沒有能固定該尺寸的選項（看 .d.ts，不同大版本選項名稱會改，例如 v7 `slotHeaderInterval`）。
3. 沒有就在 view mount hook 隱藏到 DOM 穩定；保底逾時。
4. 驗證：CLS 探針、Lighthouse 同輪 A/B、切換 view 後仍可見、單元測試無 RO loop 錯誤。

#### Goal / Action / Validation

- Goal：CLS 歸零且不延後 LCP。
- Action：mount hook 隱藏＋MutationObserver 兩幀穩定後顯示。
- Validation：Lighthouse CLS、LCP 前後同值、互動切換、karma。

#### Applies When

- 元件在首次渲染後依量測重畫，且 LCP 元素不在被隱藏的區塊內。

#### Does Not Apply When

- 被隱藏區塊就是 LCP 元素（隱藏會延後 LCP）；改用預留尺寸。
