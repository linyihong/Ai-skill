> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-11-30 - A gap whose evidence is complete but whose target is a product decision needs its own status

Status: candidate

#### Reuse Evidence

N=1：同一 consumer 的第三次完整校準（2026-11-30）；尚無獨立 consumer 重用證據。

#### One-line Summary

缺口若是證據已齊、但「該對齊哪個值」是產品目標的決定（例如補到官方量級會讓總量越過產品目標錨），不是校準誤差；缺口帳需要「等待決策者定目標」這個狀態，否則會被寫成 open 或被誤當已解決。

#### Human Explanation

一個事件率的參照在重新切段後是 1.02%（穩定窗口），產品是 0.48%。補到官方量級會讓總返還由 0.89 升到約 1.08，而先前已定的目標錨是 0.91，所以「補不補」是目標決定。缺口帳只有 open、resolved、accepted_risk 三態：寫 open 會讓人以為還缺證據，寫 resolved 會謊稱已對上。最後由決策者裁決「維持現值並登記為已接受風險」，在這之前只能把原因寫在 open 的說明裡。

#### Trigger

- 參照值與產品值差距大，但差距的修正會牽動另一個被決定過的目標
- 證據已無可補的取證項
- 需要決策者在兩個合理值之間選一個

#### Evidence

- Tool: 缺口帳與契約的目標欄，並列「對齊參照」與「維持現值」兩種做法的總量影響
- Sanitized excerpt: 參照 1.02%，產品 0.48%；補上去總返還 0.89→約 1.08，目標錨 0.91；決策者選維持並登記風險
- Evidence path: `<PROJECT_ROOT>/docs/` 的研究文件（BONUS_WALK 一節）

#### Generalized Lesson

1. 缺口帳加 `awaiting_decision` 狀態：證據齊備，等決策者定目標。
2. 寫出每個選項的後果（總量、其他指標）讓決策者一次裁決。
3. 決策者裁決後轉 `accepted_risk` 或 `resolved`，並記錄決策者與日期。
4. 閘或測試的目標欄要寫明「產品值」或「官方值」，避免讀者以為是官方值。

#### Agent Action

- 先做：先做：區分「缺證據」與「缺決定」，後者用 `awaiting_decision` 並列出選項後果。
- 不要做：不要做：把等決定的缺口寫成 resolved，或讓它無限期停在 open。

#### Goal / Action / Validation

- Goal: 缺口帳的狀態反映真正阻擋的原因。
- Action: 新增狀態、列選項後果、裁決後轉態。
- Validation or reference source: 缺口帳條目含決策者與日期。

#### Applies When

- 校準目標與產品總量目標互相牽動

#### Does Not Apply When

- 缺口純屬缺證據

#### Validation

決策者裁決後狀態轉換，測試或閘的目標欄與裁決一致。

#### Promotion Target

- `workflow/probability-calibration/contracts/gap-ledger.yaml`（狀態新增 `awaiting_decision`）

#### Promotion Record

尚未 promotion；交由 plan 擁有者評估。

#### Required Linked Updates

- [x] `feedback/history/probability-calibration/common/README.md`
- [x] `feedback/history/probability-calibration/README.md`（domain 已列）
- [ ] `workflow/probability-calibration/contracts/gap-ledger.yaml`（狀態新增 `awaiting_decision`）（待 plan 擁有者）

#### Transfer Contract

- Inputs: 缺口、選項與其後果
- Mechanism: 兩個已定目標互相牽動
- Decision: 決策者裁決並轉態
- Verification: 裁決紀錄與測試目標一致
- Counterexample: 單一目標、無牽動
- Transfer case:  容量規劃與成本目標的取捨、準確率與延遲目標的取捨、SLA 與預算的取捨

#### Intelligence Review

- Decision: deferred
- Reason: 單一 consumer（N=1）；承接位置由 plan 擁有者決定
- Target: none
- Revisit: plan Phase 3 或第二個 consumer

#### Abstraction Check

- Swap-project test: PASS — 任何「校準目標牽動另一個已定目標」的取捨都適用：缺決定不是缺證據
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
