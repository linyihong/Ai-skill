# 型錄原文就緒：原文問題不能靠譯文代修

## 決策

1. 型錄、行銷、技術文件、標題、UI 在翻譯前跑 Source Intake（0a）＋ Source Readiness Review（0b）；字幕可選。放在 TranslationContext 之前，因為審查與目標語無關。
2. 審查是**語言中立、可重用的獨立契約** [`source-readiness.yaml`](../../../../workflow/translation/contracts/source-readiness.yaml)，翻譯是第一個消費者；Phase A 寄居 `workflow/translation/`，≥3 個消費者收斂後再升格 `workflow/cross-cutting/`。
3. I26：審查者與下游都沒有修改原文的權限；問題回報原文 owner，改版後產生新版本再審。
4. I27：審查綁定 `reviewed_version`；原文改版 → 舊審查失效（Derived State Validity），必要審查缺失或過期 → `blocked`。
5. I28：`llm_drafted` 只是來源紀錄，不是判決；人工撰寫也不免審。依文體標準（genre-aware）判斷，不用 AI 詞彙黑名單。
6. I29：Source Quality、Source Consistency、Translation Fidelity、Target-language Quality 四責分開，每個發現都要歸責；原文問題不算翻譯失敗，原文問題也不替翻譯錯誤開脫。
7. 新增 candidate F19 `silent_source_repair_in_target`（I13：經 Governance Review 才可 active，未綁進 binding）。

## 觀測（sanitized）

- 案例：zh-TW B2B 型錄（製造業系統）→ ja-JP，兩頁。
- 譯文對照（既有規則即可抓到）：多處段落遺漏（`segment_coverage`）、語意角色遺失（點燈觸發條件，F1）、詞義錯誤（原工單 → 一般產品）、標題語意不符；數字與規格全部一致。
- 原文本身：讀者回饋「中文也太 AI 了」。逐句檢查約 26 處：問句標題省略受詞、空泛標語、重複模板句型、三動詞串接；另有術語混用（工單／製令、客戶／貴公司）、標題與問句主題不一致、地區用詞不合。
- 缺口：workflow 把原文當定稿，I14／I18 又禁止譯文代修，原文問題沒有出口，只能原樣流進譯文。

## 迭代

- v1（commit `0bfe04d8`）：step 2b、`source.yaml` 內嵌 `source_review`、單一 `source_readiness` 欄、規則文字含中文句型例。
- v2（外部審閱後）：改為 0a／0b 前置；抽成獨立語言中立契約；加版本綁定與 `reviewer_role`；`llm_drafted` 改為純來源；規則改 genre-aware；拆 `source_quality`／`source_consistency` 並加四責歸責；加 candidate F19。

## 落地

- `workflow/translation/contracts/source-readiness.yaml`（新；I26–I29、genre_criteria、detection_signals、attribution、promotion）
- `contracts/source.yaml`：`text_origin`（provenance only）、`source_version`、`source_readiness_ref`
- `contracts/validation.yaml`：`source_quality`／`source_consistency` 欄、`quality_responsibilities` 對照
- `contracts/finality.yaml`：review reason `source_readiness_open`；block `required_source_readiness_missing_or_stale`
- `registry/validation-rules.yaml`：`source_genre_conformance`、`source_term_consistency`、`source_heading_body_alignment`、`source_locale_lexical_fit`、`source_readiness_version_binding`
- `registry/failure-patterns.yaml`：candidate F19
- `execution-flow.md` 0a／0b + §Source Readiness；fixture `examples/source-readiness-brochure-question.yaml`

## 未完成

- 原文改寫與譯文重做由專案方處理；逐句清單留在專案端，不入庫。
- 尚無 runtime／product adapter 實作；目前為 doc contract。
- Phase B 升格條件未達：目前 1 個消費者（翻譯）、1 種原文語言、1 種文體。

## 連動

- Sibling：`2026-10-08-phase3-acceptance-surface.md`（mechanical≠semantic 分欄）
- 升格目標慣例：`workflow/cross-cutting/README.md`（三案收斂門檻）
