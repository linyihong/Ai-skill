# Plan evidence — Translation Decision Workflow

## 引用規則

- 引用寫 `evidence/<file>.md` 或 markdown 連結；**禁止**行號引用。
- 每個 `evidence/*.md`（除本 README）必須列於下方 Run 索引。
- 去敏：不寫 live path、API key、未公開 episode 全文；只保留契約相關 segment 對照。

## Run 索引

| Run ID | 檔案 | 狀態 | 摘要 |
| --- | --- | --- | --- |
| 2026-12-21-source-readiness-brochure | [2026-12-21-source-readiness-brochure.md](2026-12-21-source-readiness-brochure.md) | doc contract; adapter open; Phase B criteria unmet | 型錄原文不合文體／術語不一致→獨立 source-readiness 契約（I26–I29）；回報上游、綁版本、來源≠判決、四責歸責 |
| 2026-10-15-fil-xiaozhang-not-pangulo | [2026-10-15-fil-xiaozhang-not-pangulo.md](2026-10-15-fil-xiaozhang-not-pangulo.md) | scoped adapter; semantic REVIEW open | FIL 校长≠Pangulo→Direktor；Panggawa on 总裁→Ginoong；REVIEW only |
| 2026-10-14-romance-fil-workplace-boss-title | [2026-10-14-romance-fil-workplace-boss-title.md](2026-10-14-romance-fil-workplace-boss-title.md) | scoped adapter; 总裁 semantic REVIEW open | es／fr／pt `X总`≠presidente；FIL Panggawa→Ginoong；总裁 skip；REVIEW only |
| 2026-10-14-tr-boss-title-gloss-mechanical | [2026-10-14-tr-boss-title-gloss-mechanical.md](2026-10-14-tr-boss-title-gloss-mechanical.md) | scoped adapter; other-locale CEO gloss open | TR `X总`→`{Pinyin} Bey`；≠Genel Müdür／Bayan／Zong；REVIEW only |
| 2026-10-14-latin-letter-space-glue | [2026-10-14-latin-letter-space-glue.md](2026-10-14-latin-letter-space-glue.md) | scoped adapter; whitelist expand open | Latin MT／OCR `a nd`／`A fter`／`to gether` glue；script≠word integrity；REVIEW only |
| 2026-10-14-digit-only-pivot-not-publishable | [2026-10-14-digit-only-pivot-not-publishable.md](2026-10-14-digit-only-pivot-not-publishable.md) | scoped adapter; force re-acq open | digit-only／CN numeral OCR ≠ publishable ZH；I21+fuse；REVIEW only |
| 2026-10-14-fil-phrase-polarity-mechanical | [2026-10-14-fil-phrase-polarity-mechanical.md](2026-10-14-fil-phrase-polarity-mechanical.md) | scoped adapter; pack rebuild／declared open | FIL／TL ZH-keyed Maganda／Nagkasakit／gagaling polarity；script≠polarity；REVIEW only |
| 2026-10-14-ass-empty-unresolved-skew-and-semantic-review | [2026-10-14-ass-empty-unresolved-skew-and-semantic-review.md](2026-10-14-ass-empty-unresolved-skew-and-semantic-review.md) | scoped dogfood; ASS／romanization narrowed; pack REVIEW | cache 1:1≠ASS；empty unresolved；Latin soften；FIL／陆→Lu mechanical；publish open |
| 2026-10-13-locale-projection-and-selection-leak | [2026-10-13-locale-projection-and-selection-leak.md](2026-10-13-locale-projection-and-selection-leak.md) | scoped dogfood; honorific／1:1 skew open | mono hardsub≠MT；strip-before-admit；I21 crumbs；Selection scaffolding≠dst |
| 2026-10-08-repair-loop-interfaces | [2026-10-08-repair-loop-interfaces.md](2026-10-08-repair-loop-interfaces.md) | scoped adapter; publish open | Failure Evidence→selection_notes／repair_of；known→local／unknown→escalate；Governance≠Actor |
| 2026-10-08-divorce-marry-polarity-invert | [2026-10-08-divorce-marry-polarity-invert.md](2026-10-08-divorce-marry-polarity-invert.md) | scoped dogfood; acceptance open | Arabic divorce cue inverted to marry root until constraint escalation; script pass ≠ meaning pass |
| 2026-10-08-near-name-not-honorific-identity | [2026-10-08-near-name-not-honorific-identity.md](2026-10-08-near-name-not-honorific-identity.md) | scoped probe; identity still open | co-series/near-form OCR-ASR/watermark ≠ honorific identity bind; defer_no_bind without co-reference |
| 2026-10-08-independent-name-review-binding | [2026-10-08-independent-name-review-binding.md](2026-10-08-independent-name-review-binding.md) | scoped review; content Finality open | honorific defer／conflict+Latin residue reject／independent accept only→established |
| 2026-10-08-phase3-acceptance-surface | [2026-10-08-phase3-acceptance-surface.md](2026-10-08-phase3-acceptance-surface.md) | scoped consumer; semantic producer open | independent evidence binding／declared assertions／mechanical≠lexical≠semantic／content≠artifact acceptance／per-series Reference consumer |
| 2026-10-08-durable-title-resolution | [2026-10-08-durable-title-resolution.md](2026-10-08-durable-title-resolution.md) | scoped adapter; semantic gates open | per-entity canonical cache bundle／existing locale catalog／read-only migration／atomic reuse／orthography exceptions; cache admission≠Finality |
| 2026-10-07-source-analysis-and-provider-selection | [2026-10-07-source-analysis-and-provider-selection.md](2026-10-07-source-analysis-and-provider-selection.md) | investigation; gates open | provider≠probe override；head-scoped analysis≠semantic truth；retain timeout/runtime failure；resource error≠class mismatch |
| 2026-10-07-target-orthography-boundaries | [2026-10-07-target-orthography-boundaries.md](2026-10-07-target-orthography-boundaries.md) | scoped adapter; corpus execution pending | locale aliases／cache／caption boundaries；source immutable；seeded background manifest／retention≠corpus acceptance |
| 2026-09-22-qwen-ep12-14 | [`2026-09-22-qwen-ep12-14-locale-realization.md`](2026-09-22-qwen-ep12-14-locale-realization.md) | observed | en／ja／id 覆盖率 + 称谓；I11 name realization |
| 2026-09-22-title-yiriqianli | [`2026-09-22-title-yiriqianli.md`](2026-09-22-title-yiriqianli.md) | observed | 空姐被一日千里-上；I12 invented_information + title content_type |
| 2026-09-29-ep7-ja-dogfood | [`2026-09-29-ep7-ja-dogfood.md`](2026-09-29-ep7-ja-dogfood.md) | observed | ep7 zh→ja；JA-F01–F10 |
| 2026-09-29-ep8-ja-walkthrough | [`2026-09-29-ep8-ja-walkthrough.md`](2026-09-29-ep8-ja-walkthrough.md) | walkthrough | ep8 26 cues；locale taxonomy bound；**待人審** |
| 2026-09-29-product-locale-registry-ja-id | [`2026-09-29-product-locale-registry-ja-id-dogfood.md`](2026-09-29-product-locale-registry-ja-id-dogfood.md) | observed | Product core∪locale binding mirror + JA／ID mechanical Finality dogfood |
| 2026-09-29-product-other-locale-gaps | [`2026-09-29-product-other-locale-gaps.md`](2026-09-29-product-other-locale-gaps.md) | observed | ar／ko／th／vi title drop；honorific gate Latin-only bug；registry／seeds gaps |
