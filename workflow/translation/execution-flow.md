# Translation Decision — Execution Flow

Canonical lifecycle。欄位 SoT 在 [`contracts/`](contracts/)。**不要**寫 provider／prompt／固定譯詞表。

## Lifecycle

```text
0a. Source Intake              → text + text_origin + source_version + content_genre + owner
0b. Source Readiness Review（I26–I29；source-readiness contract；subtitle 可選）
    ├── PASS   → Source Locked（source_version 凍結）
    └── REVIEW → Upstream Feedback → owner 改版 → 新 version 重跑 0b（審查不沿用）
0. Bind TranslationContext     → locale + content.type + speaker/addressee/scene
1. Locale Resolution           → bind only; ≠ Language Detection
2. Content-Type Resolution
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

## Source Readiness（step 0a–0b／I26–I29）

原文不是預設定稿。型錄、行銷、技術文件、標題、UI 文案可能在進入翻譯前就有品質問題；
I14／I18 又禁止譯文代修原文，所以原文問題必須往上游回報。
契約 SoT：[`source-readiness.yaml`](contracts/source-readiness.yaml)（語言中立、不含目標語欄位；翻譯是第一個消費者）。

- **只回報、不修改（I26）**：審查者與下游都不得改原文；改寫建議只給原文 owner。
- **綁定版本（I27）**：`reviewed_version` 必須等於 `source_version`；原文改版 → 舊審查失效、重跑 0b，既有譯文重驗。
- **來源不是判決（I28）**：`text_origin=llm_drafted` 只是來源紀錄；人工撰寫也不免審。依文體標準與語言中立訊號判斷，不用關鍵詞黑名單。
- **四種品質分開歸責（I29）**：

| 責任 | 問題 | 驗收欄 |
| --- | --- | --- |
| Source Quality | 原文適不適合進入下游（文體、具體性、標題與內文、完整性） | `source_quality` |
| Source Consistency | 原文內部概念與用詞是否一致 | `source_consistency` |
| Translation Fidelity | 譯文是否保留原文內容（角色、否定、關係、無新增） | semantic／semantic_roles／modality／semantic_expansion… |
| Target-language Quality | 譯文是否符合目標語同類文體（忠實≠自然） | naturalness／register／lexical… |

歸責：原文不自然而譯文忠實 → 原文問題；原文正確而譯文漏否定 → 翻譯問題；
原文正確、譯文忠實但不自然 → 目標語品質問題；原文與譯文術語都不一致 → 兩端都留證據。

Phase A 寄居 `workflow/translation/`；≥3 個消費者收斂後再升格 `workflow/cross-cutting/`（見契約 `scope.promotion`）。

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
- 在譯文裡順手修原文的語氣、術語或結構，而不回報上游（I26；candidate F19）
- 沿用舊版本原文的審查結果（I27）；用 AI 詞彙黑名單或 `text_origin` 判定原文品質（I28）
- `if locale: += 例句` prompt 膨脹
- Phase 4 route／provider 寫進本檔

## Dogfood

- 驗收證據與多維摘要：[`adapters/dogfood-acceptance.md`](adapters/dogfood-acceptance.md)。Reference、Semantic、Acceptance 與 locale lexical 分責；未驗證不可投影為 pass。

- Ep8（PASS／REVIEW／BLOCK retune）：[`ep8-ja-walkthrough.yaml`](examples/ep8-ja-walkthrough.yaml)
- Product gate mapping（mechanical subset）：truncated source → Finality `blocked` before Selection；kinship source token left in target → Validation residue（not accepted／blank publish）；locale honorific via structured／Candidate Space. See [`adapters/README.md`](adapters/README.md) §Product Selection Actor wiring.
- Product failure registry mirror：core ∪ `locale/<locale>/` + binding（plan [`14`](../../plans/active/2026-09-22-1000-translation-decision-workflow/14-locale-layered-failure-registry.md)）；JA／ID dogfood evidence [`2026-09-29-product-locale-registry-ja-id-dogfood`](../../plans/active/2026-09-22-1000-translation-decision-workflow/evidence/2026-09-29-product-locale-registry-ja-id-dogfood.md).
