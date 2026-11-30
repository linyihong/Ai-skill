> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-11-30 - A sub-cell RTP offset is trimmed with a continuous rate, measured against the pre-change engine on the same seeds

Status: candidate

#### Reuse Evidence

N=1；尚無獨立重用證據。

#### One-line Summary

引擎修正把整場返還推高不到一個百分點時，重抽離散條帶修不回來：改一格就跳約一個百分點，而且方向不單調。這種小缺口用連續的賠付率往回拉，並用修正前的引擎在同一組種子上當基準，而不是用單一種子的回歸釘值當目標。

#### Human Explanation

條帶是離散的。把高倍符比例乘上 0.97 再整條重抽，返還不是下降 3%，而是跳到另一個完全不同的盤面，這次反而更高。事後把既有條帶上的高倍符降一階，三格就讓底局均值掉約 4 個百分點，一格的步長已經大於要修的缺口。

連續的純線翻倍率則是線性的：同一個樣本上，率從 0.416 到 0.400，底局均值從 0.751 降到 0.738，系列部分逐位不變。要修的缺口約 0.34 個百分點，對應的率差是 0.004。

基準也不能用回歸釘值。2 萬手釘值在修正後升高 0.73 個百分點，但四個種子各 10 萬手的配對平均只升高約 0.40 個百分點。釘值是熱樣本，拿它當「調回原點」會調過頭。

#### Trigger

- 共用引擎或結算規則的修正，讓已校準的產品整場返還移動，而移動量小於一條條帶格子能造成的步長
- 有人提議重抽條帶，把返還拉回修正前的目標

#### Evidence

- Tool: 同一組種子，修正前與修正後的引擎各跑；再在修正後的引擎上掃描連續賠付率
- Sanitized excerpt: 重抽（高倍符比例 1.00／0.97／0.94）的整場均值為 0.894／0.972／0.918，不單調。既有條帶降一階 0／3／6 格，底局均值 0.749／0.709／0.697。純線率 0.416／0.400／0.380，底局均值 0.751／0.738／0.722，系列部分不變。四種子各 10 萬手，修正造成的整場差為 +0.40／+0.44／+0.26／+0.51 個百分點（平均 +0.40）；同一路徑的 2 萬手釘值差是 +0.73
- Evidence path: `<PROJECT_ROOT>` 的校準紀錄（G13 與調回段落）

#### Generalized Lesson

1. 先量一格條帶（或一次重抽）讓目標指標移動多少。步長大於缺口時，不要用重抽或改格子去補。
2. 改用會平滑移動該指標、且不重抽盤面的連續率（翻倍率、權重係數）。盤面形狀（命中率、相關、開局率）應維持不變，並在結果裡確認。
3. 缺口的大小用修正前引擎對修正後引擎、同一組種子的配對差，不要用單一種子的回歸釘值。釘值可以在調完後重釘，它不是目標。
4. 配對差在多個種子上取平均。單一熱樣本的差可以是平均的兩倍。

#### Agent Action

- 先做：量條帶步長；配對多個種子估計缺口；用連續率補到配對差接近 0；重釘回歸鎖。
- 不要做：重抽條帶去追一個小於步長的缺口；把回歸釘值的位移當成母體位移。

#### Goal / Action / Validation

- Goal: 引擎修正後，整場返還回到修正前，盤面形狀不變。
- Action: 配對量缺口 → 連續率內插 → 多種子覆核 → 重釘。
- Validation or reference source: 多種子配對的整場差在量測波動以內；命中率與開局率不因這次調整而變。

#### Applies When

- 結算規則修正帶來的返還位移小於離散生成器的一步
- 產品已有校準過的條帶，重抽會同時打亂已對齊的形狀指標

#### Does Not Apply When

- 缺口大於數步條帶，或形狀指標本身就是要改的目標（這時重抽是對的工具）
- 沒有任何連續率可以動，只能改格子；此時要明確記錄步長與殘差，而不是假裝對準了

#### Validation

在至少兩個種子上，調整後與修正前引擎的整場差小於調整前的配對差，且盤面計數（命中、開局）不變。

#### Promotion Target

- `workflow/probability-calibration/execution-flow.md`（引擎修正後的調回：先量步長，再選連續率）

#### Promotion Record

尚未 promotion。

#### Required Linked Updates

- [x] `feedback/history/probability-calibration/common/README.md`
- [x] `feedback/history/probability-calibration/README.md`（domain 已列）
- [ ] execution-flow 補充（待 plan 擁有者）

#### Transfer Contract

- Inputs: 離散生成器加上一個小於一步的目標位移
- Mechanism: 重抽或改一格的步長大於缺口，且重抽不單調
- Decision: 用連續率補，並以修正前的同一組種子為基準
- Verification: 多種子配對差回到量測波動以內；盤面計數不變
- Counterexample: 缺口大到需要重抽，或目標就是形狀而不是返還
- Transfer case: 離散模擬（排程、庫存）在規則修正後要把一個連續 KPI 拉回原值

#### Intelligence Review

- Decision: deferred
- Reason: 單一 consumer（N=1）
- Target: none
- Revisit: 第二個 consumer 遇到同樣的步長問題

#### Abstraction Check

- Swap-project test: PASS — 任何離散生成器配連續率的校準都適用
- Project evidence kept in: `<PROJECT_ROOT>` 的校準紀錄
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
