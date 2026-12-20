> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-20 - 畫面送出的請求數不能跟著列數變多；設計時先問，前端也要有閘

Status: candidate

#### Reuse Evidence

單一專案掃描約 1,300 個前端檔案，找到 42 處；尚未有第二個專案的獨立驗證。

#### One-line Summary

後端的 N+1 閘看不到「前端每列各打一次 API」，因為每個請求只查一次資料庫。設計清單畫面時先回答「100 筆時送出幾個請求」，契約缺批次端點就同一切片補上，並在前端加一個靜態閘擋新的逐筆呼叫。

#### Human Explanation

示範資料只有幾筆時，逐筆呼叫感覺不到。資料變多後請求數等比例增加，而且前端限制並行數之後，會變成長長的排隊。常見成因是契約只有單筆讀取：畫面先用它頂著，之後沒有人回來補批次端點。

串流不是這個問題的解法。伺服器邊讀邊寫，瀏覽器端若等整個 JSON 收完才解析，使用者不會更早看到任何東西；一次索引查詢就拿齊的小批次，串流也沒有東西可以提早。

#### Trigger

- 清單畫面要替每一列補一個欄位、標記或名稱。
- 前端程式在 `for`、`map`、`mergeMap` 裡呼叫 API，或用頁碼迴圈讀完全部才顯示。
- 有人提議用串流讓清單「早點出現」。

#### Evidence

- 一個 8 列的工單頁送出 14 個請求，其中 8 個是逐列查同一種標記；改成一個批次請求後固定 1 個。
- 最嚴重的一處先逐單讀明細，再一筆接一筆讀每個物料，請求數是「單數 + 物料數」。
- 只認 `xxxApi` 命名的第一版閘漏掉最嚴重的那一處；改成也認「等待單次回應的呼叫」後才抓到。

#### Generalized Lesson

1. **設計時就問數量**：一頁 100 筆時幾個請求？答案必須是固定數字。
2. **契約負責批次**：缺批次端點是契約缺口，不是前端豁免的理由。批次端點要有上限，後端一次查完。
3. **先顯示再補**：清單先出現，額外資訊到了再補；清單很長就先顯示第一頁。
4. **串流只用在逐步產生的資料**：匯出、設備逐台回應、長時間計算；而且消費端也要能逐段讀。
5. **各自快慢不同的來源各自顯示**：不要等最慢的那一個。
6. **閘要用已知最壞案例驗收**：先把已知的壞例子丟進新閘，抓不到就不算完成。

#### Agent Action

1. 設計清單畫面時，在 consumer contract 寫明請求數上限與額外資訊來源。
2. 沒有前端閘的專案：用語法樹掃「迴圈內 API 呼叫」與「讀完所有頁」，現況存成只能減少的清單，新案擋下，例外要寫理由。
3. 回答「要不要串流」前，先確認資料是否逐步產生、消費端是否逐段讀。

#### Goal / Action / Validation

- Goal: 資料量變多時，畫面的請求數不變。
- Action: 設計提問 → 批次端點 → 前端靜態閘。
- Validation or reference source: 用瀏覽器數兩種列數下的請求；閘的 fixture 含已知壞例子與批次版。

#### Applies When

- 任何會列出多筆資料、而且資料量會成長的畫面或用戶端。

#### Does Not Apply When

- 每筆是獨立的寫入命令，需要各自成功或失敗。
- 匯出要逐頁讀完，或使用者逐筆點開才讀的明細。

#### Validation

- 同一頁在 10 筆與 100 筆時請求數相同。

#### Required Linked Updates

- 已更新 [`ui-contracts.md`](../../../../workflow/software-delivery/ui-contracts.md)、[`perf-risk-gate.md`](../../../../workflow/software-delivery/perf-risk-gate.md)、[`web-load-performance.md`](../../../../workflow/software-delivery/web-load-performance.md)、[`ai-codegen-perf-risk-checklist.yaml`](../../../../validation/scenarios/software-delivery/ai-codegen-perf-risk-checklist.yaml) 與本分類 [`README.md`](README.md)。
- 專案路徑、端點名稱與現有清單留在專案文件，不搬入共用庫。

#### Transfer Contract

- Inputs: 清單畫面或用戶端、它呼叫的 API 契約
- Mechanism: 逐筆呼叫讓請求數隨列數成長，而每個請求單獨看都正常，所以後端檢查不會發現
- Decision: 請求數固定才算完成；缺批次端點就補契約
- Verification: 同一頁在兩種列數下數請求；新閘先用已知壞例子驗收
- Counterexample: 每筆獨立的寫入命令、使用者點開才讀的明細
- Transfer case: 行動 App、BFF 彙整多個服務、背景工作逐筆呼叫外部 API

#### Intelligence Review

- Decision: method-only
- Reason: 逐筆往返的成因已由 [`perf-test-bottleneck-anatomy.md`](../../../../analysis/ai-augmented-delivery/perf-test-bottleneck-anatomy.md) 涵蓋；增量是設計時的提問與消費端檢查步驟。
- Target: workflow/software-delivery/ui-contracts.md

#### Abstraction Check

- Swap-project test: PASS — 換成其他前端框架或 BFF，問題與提問方式相同
- Project evidence kept in: `<PROJECT_ROOT>/` 的前端 API 呼叫規範與檢查清單
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS

#### Promotion Target

- `workflow/software-delivery/ui-contracts.md`、`workflow/software-delivery/perf-risk-gate.md`（已加入步驟，狀態 candidate）

#### Promotion Record

2026-12-20：consumer contract 加入 `request_count` 欄位，perf-risk-gate 加入 `no_api_call_per_item`。
