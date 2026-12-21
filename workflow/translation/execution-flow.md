# Translation Decision — Execution Flow

Canonical lifecycle。欄位 SoT 在 [`contracts/`](contracts/)。**不要**寫 provider／prompt／固定譯詞表。

## Lifecycle

```text
0. Bind TranslationContext     → locale + content.type + speaker/addressee/scene
1. Locale Resolution           → bind only; ≠ Language Detection
2. Content-Type Resolution
2b. Source Readiness Review（I26；description／title／ui 必跑，subtitle 可選）
   ├── 原文問題 → source_review.findings → 回報原文 owner（Selection 不代修）
   └── 翻譯綁定已凍結的 source_version；findings 未處置 → Finality 最多 REVIEW
3. Reference / Identity Resolution  ← dialogue kinship／pronouns（I23）
4. Title Structure Analysis    → when content.type=title
5. Expression + Semantic Analysis
   ├── lexical_units + target_realization risk（F18）
   ├── lexical / pragmatic / syntactic / discourse / cultural
   ├── semantic_structure + roles + modality
   └── when compound／title: head＋domain_modifier
5b. Target-Language Lexical Realization（strengthen Analysis／Validation — not a mega-step）
   ├── L1 script legality ≠ error
   ├── L2 target lexical existence
   ├── L3 semantic equivalence（links F13）
   └── L4 contextual naturalness → Selection（not mechanical sole answer）
6. Target-Locale Realization seeds → name／script／kinship Candidate Space
7. Registry binding + Guards → failure-registry-binding → core ∪ locale patterns
8. Apply Constraints / Guards  → Feasible Candidates（含 CORE-F21 truncated；F18）
9. Selection + Target Realization
   ├── semantic / syntax（I14–I15）
   ├── target_lexical_naturalness／semantic_equivalence（F18／JA-F12）
   ├── avoid_source_structure_imitation／source_lexeme_preserve
   ├── register / character_voice / politeness / gendered（I24）
   └── naturalness（I16／I18；≠ grammatical）
10. Independent Review
11. Validation（分欄）
12. Finality — PASS / REVIEW / BLOCK（I21–I22）
12b. Repair Loop（on FAIL；不新增主鏈步驟編號意義上的 mega-step）
    ├── Failure Evidence（pattern／manifestation／violated_constraint／repair_direction）
    ├── known? → refine Constraint／Candidate → `selection_notes` + `repair_of` → re-Select
    └── unknown? → Escalate Arbitration → Governance Review → registry writeback
13. (post) Failure Learning → Governance Review（I13）
```

校正能力屬於 Workflow／Governance，不屬於 ChatGPT／本地模型任一 Actor。
Loop Interfaces 與 telemetry：[`adapters/repair-loop.md`](adapters/repair-loop.md)。

## Finality ternary

| Status | When |
| --- | --- |
| **PASS** `accepted` | gates pass + `review.required=false` + source complete |
| **REVIEW** `needs_review` | explicit `review.reason[]` only |
| **BLOCK** `blocked` | truncated source／hard fail／missing required context |

禁止：不確定 → 一律 REVIEW。詳見 [`finality.yaml`](contracts/finality.yaml)、[`13`](../../../plans/active/2026-09-22-1000-translation-decision-workflow/13-ep8-contract-revision.md)。

## Source Readiness（step 2b／I26）

原文不是預設定稿。型錄、說明、標題、UI 文案常見 AI 起草或模板腔，
I14／I18 又禁止譯者在譯文裡改寫原文事實、結構與術語，所以原文問題必須往上游回報：

| 檢查 | 例 | 規則 |
| --- | --- | --- |
| 模板／AI 語氣 | 問句標題省略受詞、「既…也…」堆疊、空泛標語 | `source_register_template_tone` |
| 術語不一致 | 同一概念混用兩個詞（工單／製令） | `source_term_consistency` |
| 標題與內文不對齊 | 標題講效率，問句講利潤 | `source_heading_body_alignment` |
| 地區用詞 | zh-TW 文案用非慣用詞 | `source_locale_lexical_fit` |

- 輸出寫入 [`source.yaml`](contracts/source.yaml) 的 `source_review`；改寫建議只給原文 owner，Selection 不套用。
- 原文定稿後標 `source_version`，再翻譯。原文改版 → 既有譯文要對新版本重驗。
- 原文 AI 腔不等於譯文自然度通過：描述類文案的 naturalness 以目標語同類文體為準（`naturalness_under_I16`）。

## Failure registry binding（step 7–8）

```text
Locale Resolution
        ▼
failure-registry-binding.yaml     # binding / index only
     /                    \
    ▼                      ▼
Core failure-patterns    locale/<target>/failure-patterns
        \                    /
         ▼                  ▼
           Constraint Space
```

| 讀 | 路徑 | 角色 |
| --- | --- | --- |
| Binding | [`registry/failure-registry-binding.yaml`](registry/failure-registry-binding.yaml) | 載入哪些 registry（`pattern_ids`） |
| Core SoT | [`registry/failure-patterns.yaml`](registry/failure-patterns.yaml) | 跨語言 failure concepts |
| Locale SoT | [`registry/locale/<locale>/`](registry/locale/README.md) | manifestations（`manifests: F*`） |

新語言：加 locale 檔 + binding entry；**不**改主鏈。
舊檔名 `locale-failure-taxonomy.yaml` → deprecated pointer。

## 禁止

- 固定 姐夫=義兄さん／女强人=バリバリ… 當唯一答案（I10／I23）
- 補全 truncated source（I21）
- 在譯文裡順手修原文的語氣、術語或結構，而不回報上游（I26）
- `if locale: += 例句` prompt 膨脹
- Phase 4 route／provider 寫進本檔

## Dogfood

- 驗收證據與多維摘要：[`adapters/dogfood-acceptance.md`](adapters/dogfood-acceptance.md)。Reference、Semantic、Acceptance 與 locale lexical 分責；未驗證不可投影為 pass。

- Ep8（PASS／REVIEW／BLOCK retune）：[`ep8-ja-walkthrough.yaml`](examples/ep8-ja-walkthrough.yaml)
- Product gate mapping（mechanical subset）：truncated source → Finality `blocked` before Selection；kinship source token left in target → Validation residue（not accepted／blank publish）；locale honorific via structured／Candidate Space. See [`adapters/README.md`](adapters/README.md) §Product Selection Actor wiring.
- Product failure registry mirror：core ∪ `locale/<locale>/` + binding（plan [`14`](../../plans/active/2026-09-22-1000-translation-decision-workflow/14-locale-layered-failure-registry.md)）；JA／ID dogfood evidence [`2026-09-29-product-locale-registry-ja-id-dogfood`](../../plans/active/2026-09-22-1000-translation-decision-workflow/evidence/2026-09-29-product-locale-registry-ja-id-dogfood.md).
