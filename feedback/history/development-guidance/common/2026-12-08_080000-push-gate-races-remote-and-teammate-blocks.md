> 遵守 [共用規則索引](../../../../enforcement/README.md) 與 [回饋規則](../../../feedback-lessons.md)；原始證據留在專案 repo 的 commit 與 plans 證據文件。

### 2026-12-08 - 推送門禁跑很久時，遠端會前進；門禁也可能被別人的提交擋住

Status: candidate

#### Reuse Evidence

單一專案、同一次推送中發生三件事：預推送完整門禁約 25 分鐘，期間遠端分支前進（另一位成員推送了三個提交），推送被拒；rebase 後重跑門禁，門禁又因為遠端既有提交（不是本次改動）的一條靜態規則失敗；修完後又遇到一條只在重試時通過的端到端用例。同一專案的第二次出現（2026-12-08）：本地預推送門禁約 6 至 8 分鐘，期間同一工作樹被另一個會話寫入，先是本地分支多出一個他人文件提交，接著工作樹出現未暫存的他人修改；兩次推送都在門禁最後一步被拒，原因是「門禁期間輸入變動」而非檢查失敗。第二次出現後依規則停止重試並請使用者裁定，未強推、未暫存他人檔案。尚無第二個專案的獨立重用證據，維持 candidate。

#### One-line Summary

門禁越長，遠端越可能在門禁期間前進；被拒後要 rebase 並重跑門禁，不得強推或略過門禁；門禁失敗若源於他人的提交，先確認它也在遠端 tip 上失敗，再做最小修正並寫明來源。

#### Human Explanation

完整門禁要跑很久時，本地的推送前提（遠端 tip）在門禁期間就可能過時。這不是錯誤，但會產生兩個陷阱：

1. 被拒後直接強推，會覆蓋別人的提交；或為了快速推送而跳過門禁，失去驗證。
2. rebase 到新 tip 後，門禁會驗證的是「別人的提交＋我的提交」，而我的改動可能完全無關，失敗卻來自別人的程式。此時容易把整個推送當成自己的問題，或反過來把失敗歸咎於別人而不去確認。

正確做法是先把失敗歸屬：在遠端 tip（不含我的改動）上跑同一條檢查，確認它獨立失敗；然後只做最小修正，並在提交訊息裡寫明失敗來源與修法。

#### Trigger

- 預推送或推送前門禁需要超過數分鐘，期間有其他成員推送到同一分支。
- 推送被拒，遠端多出的提交不是自己的。
- 門禁失敗的檔案不屬於本次改動範圍。

#### Evidence

- Tool: 推送門禁日誌、`git rev-list --left-right --count` 比對遠端與本地、在乾淨 worktree 上重跑單一檢查。
- Sanitized excerpt: 第一次推送被拒，因遠端前進三個提交；rebase 後門禁的靜態檢查失敗，檢查點在別人提交的一個介面參數上，獨立重跑遠端 tip 同樣失敗，因此歸屬為既有問題；最小修正後靜態通過，後續前端 e2e 又出現一條只在重試時通過的用例，依 flaky 規則需修成確定性，而不是放行。
- Second occurrence (same project): 門禁兩次都在最後一步被拒，原因是「驗證快照（HEAD 或未暫存輸入）在執行中改變」；失敗時所有檢查皆 PASS。第一次是 HEAD 多出他人提交，第二次是工作樹出現他人未暫存的修改，且最後修改時間仍在數分鐘內變動。重試同一推送不會通過，只能等待或改用乾淨的分離 worktree。
- Evidence path: `<PROJECT_ROOT>` 的 push 日誌與 plans 證據文件（專案內，不在本庫）。

#### Generalized Lesson

推送與門禁的順序與責任：

1. 推送被拒時，先 fetch 並確認遠端多出的提交範圍；只 rebase 自己未推送的提交，不強推。
2. rebase 後重跑門禁，不得 `--no-verify` 略過。
3. 門禁失敗時，先在遠端 tip 上獨立重跑同一檢查，判斷失敗是否早已存在。
4. 若失敗來自他人的程式，只做能被機械檢查證明的最小修正，並在提交與證據中寫明來源；涉及他人進行中功能的測試修改，先問使用者。
5. 用例只在重試時通過，視為待修的不穩定，不得以「重試通過」放行。
6. 門禁的驗證快照是本地 HEAD 與工作樹。同一工作樹若有其他會話寫入，門禁會因輸入變動而失敗，這不是程式錯誤。不得重試硬推，也不得暫存或提交他人的檔案；兩次同原因失敗後停止，請使用者裁定（等對方收乾淨，或改用乾淨的分離 worktree 從 HEAD 推送）。

#### Agent Action

- 推送被拒：先 fetch、列出遠端多出的提交，再 rebase，不強推。
- 門禁失敗：先在遠端 tip 重跑同一檢查，確認歸屬；只做最小修正。
- 修改他人的檔案或測試前，先向使用者說明並取得同意。

#### Goal / Action / Validation

- Goal: 推送期間遠端前進或他人提交造成失敗時，不覆蓋他人、不略過門禁，也不誤把別人的問題當成自己的。
- Action: 被拒則 rebase 重跑；失敗先獨立重跑歸屬；最小修正並寫明來源。
- Validation or reference source: 同一檢查在遠端 tip 與修正後各跑一次，結果記錄在證據中；推送後讀回遠端 ref 確認同步。

#### Applies When

- 推送前門禁耗時長，同分支有多位成員。
- 門禁失敗的檔案或檢查不在本次改動範圍內。

#### Does Not Apply When

- 單人分支、門禁只需數秒，且遠端在門禁期間沒有前進。
- 失敗確實由本次改動引起：直接修本次改動，不需歸屬判斷。

#### Validation

- 推送後讀回：遠端 ref 與本地 HEAD 一致，ahead/behind 為 0。
- 歸屬證據：在遠端 tip 的乾淨 worktree 上，同一檢查的失敗輸出可被重現。

#### Transfer Contract

- Inputs: 共用分支上的推送；推送前門禁耗時數分鐘以上；期間遠端前進，或門禁失敗的檔案不在本次改動範圍內。
- Mechanism: 門禁驗證的是「遠端 tip＋本地改動」。失敗可能來自別人的提交，若直接把失敗歸咎於本次改動、或強推覆蓋他人，都會破壞共用分支的可靠性。
- Decision: 被拒則 fetch、rebase 未推送的提交並重跑門禁；門禁失敗先在遠端 tip 獨立重跑同一檢查，確認歸屬後才做最小修正。
- Verification: 同一檢查在遠端 tip 上可重現失敗；修正後推送讀回的遠端 ref 與本地 HEAD 一致，ahead/behind 為 0。
- Counterexample: 單人分支、門禁只需數秒、遠端在門禁期間沒有前進時，不需要歸屬判斷。
- Transfer case: 任何共用分支上的推送門禁（CI、pre-push、發布前檢查），只要門禁耗時長且有多位作者，都可以套用同一順序。

#### Intelligence Review

- Decision: method-only
- Reason: 這是推送與門禁的操作順序，承接點是收尾流程（closure）；沒有需要新增到 intelligence 的獨立概念。
- Target: workflow/software-delivery/closure.md
- Revisit: 第二個獨立專案出現同類推送競態或歸屬誤判時，重新評估是否提升為 validated。
- Discovery: not applicable (method-only)

#### Abstraction Check

- Swap-project test: PASS — 拿掉專案名、檔名與平台細節後，「被拒先 rebase、失敗先獨立重現再修正」的順序仍成立。
- Project evidence kept in: `<PROJECT_ROOT>/plans/active/<plan>/evidence/`
- Product/cabinet/sample IDs absent from Generalized Lesson: PASS

#### Promotion Target

- `workflow/software-delivery/closure.md`（method-only，候選；已在檔尾加入回連）

#### Promotion Record

尚未 promotion；保留為 candidate。

#### Required Linked Updates

- 本分類 `feedback/history/development-guidance/common/README.md` 已新增索引列。
