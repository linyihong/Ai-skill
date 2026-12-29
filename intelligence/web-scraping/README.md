# Web Scraping Intelligence

`intelligence/web-scraping/` 保存從 Web Scraping 分析中萃取的工程智慧。

## Atoms

- [`adaptive-parsing.md`](adaptive-parsing.md)：自適應解析 — 當網站結構變動時自動重新定位元素
- [`anti-bot-bypass.md`](anti-bot-bypass.md)：Anti-bot Bypass 技術 — 繞過 Cloudflare、reCAPTCHA 等保護（含 L4–L6 **session-first**）
- [`human-mouse-evasion.md`](human-mouse-evasion.md)：滑鼠軌跡與底層指標事件反偵測（Minimum Jerk、Fitts's Law、絕對時鐘重播、整數座標、按壓時間、`pressure`、跨 iframe 與 `getCoalescedEvents()`）
- [`login-challenge-text-routing.md`](login-challenge-text-routing.md)：登入挑戰**文案優先**分流（email OTP／SMS／TOTP／identity）；禁止 TOTP 誤填郵箱碼
- [`scheduled-crawl-operations.md`](scheduled-crawl-operations.md)：定期爬蟲採集與人機協作實戰（雲端機房出口與 IP 輪替取捨、防指紋瀏覽器 CDP 分頁紀律、人機驗證狀態機閉環、分頁判定與磁碟背壓）

## Related feedback

- [`../../feedback/history/web-scraping/README.md`](../../feedback/history/web-scraping/README.md)
