# 型錄原文就緒：原文 AI 腔不能靠譯文代修

## 決策

1. 描述類內容（型錄、說明、標題、UI）在翻譯前加 Source Readiness Review（I26）。
2. 原文問題寫進 `source_review.findings`，回報原文 owner；Selection 不套用改寫建議，也不自行統一術語。
3. 翻譯綁定凍結的 `source_version`；findings 未處置時 Finality 最多 `needs_review`（`source_readiness_open`）。
4. 描述類文案的 naturalness 以目標語同類文體為準；忠實照搬原文模板句型不等於自然度通過。
5. 不新增 failure pattern：原文模板腔不是翻譯失敗；以 `source_readiness` 欄與 validation rules 承接。

## 觀測（sanitized）

- 案例：zh-TW B2B 型錄（製造業系統）→ ja-JP，兩頁。
- 譯文對照（既有規則即可抓到）：多處段落遺漏（`segment_coverage`）、語意角色遺失（點燈觸發條件，F1）、詞義錯誤（原工單 → 一般產品）、標題語意不符；數字與規格全部一致。
- 原文本身：讀者回饋「中文也太 AI 了」。逐句檢查約 26 處：痛點問句省略受詞、行銷套話、「既…也…」「讓…就能」堆疊、三動詞串接、書面虛詞；另有術語混用（工單／製令、客戶／貴公司）、標題與問句主題不一致、地區用詞不合。
- 缺口：workflow 把原文當定稿，I14／I18 又禁止譯文代修，原文問題沒有出口，只能原樣流進譯文。

## 落地

- `workflow/translation/execution-flow.md` step 2b + §Source Readiness
- `contracts/source.yaml`：`text_origin=llm_drafted`、`source_version`、`source_review`、I26
- `contracts/validation.yaml`：`source_readiness` 欄；naturalness 說明
- `contracts/finality.yaml`：review reason `source_readiness_open`
- `registry/validation-rules.yaml`：`source_register_template_tone`、`source_term_consistency`、`source_heading_body_alignment`、`source_locale_lexical_fit`
- Fixture：`examples/source-readiness-brochure-question.yaml`

## 未完成

- 原文改寫與譯文重做由專案方處理；逐句清單留在專案端，不入庫。
- 尚無 runtime／product adapter 實作 `source_review`；目前為 doc contract。

## 連動

- Sibling：`2026-10-08-phase3-acceptance-surface.md`（mechanical≠semantic 分欄）
