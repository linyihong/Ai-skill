> 遵守 [共用規則索引](../../../../enforcement/README.md)、[dependency-reading](../../../../enforcement/dependency-reading.md)、[neutral-language](../../../../enforcement/neutral-language.md)、[goal-action-validation](../../../../enforcement/goal-action-validation.md) 與 [feedback-lessons](../../../feedback-lessons.md)；本檔只寫本條 lesson，不重複貼上共用政策全文。

### 2026-12-02 - Gate the distribution shape of the parameter you tune, and look for the lever whose side effect on the gated metric is zero

Status: candidate

#### Reuse Evidence

N=1：同一 consumer 的第五次完整校準（2026-12-02）；尚無獨立 consumer 重用證據。

#### One-line Summary

當調整的是分布型參數（停點、權重）時，只閘門總值與命中率會讓調整把分布形狀弄歪；形狀（逐軸比例對官方）本身要進契約的閘門，並且先分軸量測每個槓桿對各指標的影響，找出「動這個、另一個指標不動」的槓桿。

#### Human Explanation

上一輪為了把命中率拉回容忍內，把兩條右軸的高分字母砍掉一半，總值與命中率都過關，但字母分布左右嚴重不對稱，契約裡沒有任何一項會抓到。事後比對官方，官方其實是對稱的。重新調時，先把「每個槓桿對總值與命中的影響」逐軸量出來：左軸的特殊符號對命中影響大，右軸的同一符號只影響總值，不影響命中。於是用右軸的符號調總值、用左軸的小幅字母調命中，就能在分布形狀合格的前提下同時達標。

#### Trigger

- 調整的是分布參數，契約只閘門少數彙總指標
- 決定者指出分布「看起來不對」
- 兩個目標指標需要同時移動，且它們對同一個槓桿的敏感度因位置而異

#### Evidence

- Tool: 同隨機數成對量測；單點探測每個槓桿的影響；官方逐軸比例的唯讀彙總
- Sanitized excerpt: 左側單位影響 −0.021／−0.0039；右側單位影響 −0.004／0；形狀閘門通過後兩個彙總指標仍在帶內
- Evidence path: `<PROJECT_ROOT>/docs/` 的校準契約修訂、紀錄與缺口登錄

#### Generalized Lesson

1. 契約要把分布形狀（逐位置、逐類別的比例對參照）列為閘門，容忍以參照樣本的標準誤定。
2. 調參前先對每個槓桿做單點探測，記下它對每個閘門指標的影響，找出對某一指標影響為零的槓桿。
3. 用「只動一個指標」的槓桿做粗調，用另一個做細調；離散粒度大於需要的移動量時，把兩個槓桿配成差分。
4. 參照樣本不足（帳號數、手數）時，形狀閘門當弱目標，在紀錄寫明樣本限制，而不是放棄閘門。
5. 預算耗盡前若發現槓桿比預期粗，先在調參前提交預算修訂，而不是悄悄超出。

#### Agent Action

- 先做：先寫形狀閘門，再單點探測槓桿，最後才組合調整。
- 不要做：不要做：只閘門彙總指標，之後才發現分布被扭曲。

#### Goal / Action / Validation

- Goal: 彙總指標達標且分布形狀貼近參照。
- Action: 形狀閘門、單點探測、差分組合、獨立驗證。
- Validation or reference source: 驗證者對逐軸比例與彙總指標的獨立檢查。

#### Applies When

- 以分布型參數調整多個彙總指標的校準

#### Does Not Apply When

- 只有單一標量參數、沒有形狀可言

#### Validation

紀錄含形狀閘門結果、每個槓桿的單點影響表、以及驗證者的獨立檢查。

#### Promotion Target

- `workflow/probability-calibration/validators`（契約需列形狀閘門）

#### Promotion Record

尚未 promotion；交由 plan 擁有者評估。

#### Required Linked Updates

- [x] `feedback/history/probability-calibration/common/README.md`
- [x] `feedback/history/probability-calibration/README.md`（domain 已列）
- [ ] `workflow/probability-calibration/validators`（形狀閘門檢查）（待 plan 擁有者）

#### Transfer Contract

- Inputs: 逐位置的參照比例、每個槓桿的單點影響
- Mechanism: 彙總指標有多個自由度，調整會沿著未被閘門的方向漂移
- Decision: 把形狀列為閘門，並以零副作用槓桿分工
- Verification: 驗證者逐位置比對，彙總指標在帶內
- Counterexample: 單一標量、無形狀
- Transfer case: 推薦系統的類別權重調校、感測器濾波器多段增益調整、排程器的優先級權重配置

#### Intelligence Review

- Decision: deferred
- Reason: 單一 consumer（N=1）；承接位置由 plan 擁有者決定
- Target: none
- Revisit: plan Phase 3 或第二個 consumer

#### Abstraction Check

- Swap-project test: PASS — 任何以分布參數調整多個彙總指標的校準都適用
- Project evidence kept in: `<PROJECT_ROOT>/docs/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS
