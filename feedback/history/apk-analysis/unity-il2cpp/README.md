# unity-il2cpp feedback

Unity IL2CPP / AssetBundle / UnityCache 相關 lesson。

| File | Status | Summary |
| --- | --- | --- |
| [2026-12-01_103800-lobby-card-art-uiweb-silence-means-local-gpu.md](2026-12-01_103800-lobby-card-art-uiweb-silence-means-local-gpu.md) | candidate | Lobby／catalog 卡片：PrepareUrl 安靜＋無 tall UIWeb → blit／bundle；再空則 dump 方形 RenderTexture 動態圖集切 island |
| [2026-11-24_103116-il2cpp-field-name-and-offset-verify-before-deref.md](2026-11-24_103116-il2cpp-field-name-and-offset-verify-before-deref.md) | candidate | IL2CPP 讀欄位：先 metadata 列表、再 enum 映射、解引用前驗證 class；勿沿用他處固定偏移 |
| [2026-10-27_110000-slot-soft-visual-restore-data-drive-then-kill-then-paint.md](2026-10-27_110000-slot-soft-visual-restore-data-drive-then-kill-then-paint.md) | candidate | Soft 還原：資料／進場圖 → 停 Update／Tween／Director → paint；invoke≠GetContent |
| [2026-10-27_100500-lab-soft-gate-not-visual-enter-action-queue-and-creators.md](2026-10-27_100500-lab-soft-gate-not-visual-enter-action-queue-and-creators.md) | candidate | Soft／mode 旗標 ≠ 視覺進場；Present Action＋Creator；fixture attrs 別名；glyph≠piece |
| [2026-10-27_100600-frida-il2cpp-setactive-uint8-and-invoke-nativefunction-full-arity.md](2026-10-27_100600-frida-il2cpp-setactive-uint8-and-invoke-nativefunction-full-arity.md) | candidate | SetActive 僅目標 GO＋NF uint8；breakpoint→NF 須滿 MethodInfo 參數個數 |
| [2026-10-26_160200-frida-do-not-attach-method-invoked-via-nativefunction.md](2026-10-26_160200-frida-do-not-attach-method-invoked-via-nativefunction.md) | candidate | 勿 Interceptor.attach 稍後 NativeFunction／runtime_invoke 的同一方法（breakpoint 重入） |
| [2026-10-26_160100-fx-list-may-diff-spin-vs-state-reelsets-not-desk-holes.md](2026-10-26_160100-fx-list-may-diff-spin-vs-state-reelsets-not-desk-holes.md) | candidate | 掉落列表常為 Spin↔State reel-set 差分；Group 有≠有 reel-set；滿盤可非空 |
| [2026-10-26_160018-fx-list-api-may-early-out-on-stateinfo-paid-spinscount.md](2026-10-26_160018-fx-list-api-may-early-out-on-stateinfo-paid-spinscount.md) | candidate | 列表 API 可能 Paid／SpinsCount 早退；filter 0 次≠Where 濾光；普通付費轉可恒早退 |
| [2026-10-26_113002-lab-presence-fixture-empty-fx-list-vs-force-overlay.md](2026-10-26_113002-lab-presence-fixture-empty-fx-list-vs-force-overlay.md) | candidate | Presence fixture 下列表 API 可空；force overlay ≠ 自然列表閉環；對齊 RESULT vs SPIN apply |
| [2026-10-26_100652-animator-play-visual-gap-use-feature-fx-api-not-timeline-first.md](2026-10-26_100652-animator-play-visual-gap-use-feature-fx-api-not-timeline-first.md) | candidate | Animator.Play 視覺缺口：先 dump 找 feature FX／GameAction API，勿先 Timeline／IDA |
| [2026-10-23_141500-apply-shim-visiblegrid-must-pad-processresult-strip.md](2026-10-23_141500-apply-shim-visiblegrid-must-pad-processresult-strip.md) | candidate | apply-shim visibleGrid 须 pad ProcessResult strip＋补缺格，避免灰空被误判 cascade |
| [2026-10-23_140500-apply-shim-onleave-ui-must-cover-all-processresult-owners.md](2026-10-23_140500-apply-shim-onleave-ui-must-cover-all-processresult-owners.md) | candidate | 多柜 ProcessResult apply-shim：onLeave UI 须覆盖全部 owner，勿只闸第一柜 |
| [2026-10-23_103000-slot-iface-no-oneshot-generator-use-companion-scripts.md](2026-10-23_103000-slot-iface-no-oneshot-generator-use-companion-scripts.md) | candidate | 分析方法與專案報告實作分離；未有獨立重用證據，維持 candidate |
| [2026-10-23_102500-slot-iface-analysis-seated-unitypy-batch-and-commit-cadence.md](2026-10-23_102500-slot-iface-analysis-seated-unitypy-batch-and-commit-cadence.md) | candidate | 從當前 checkpoint 取證，未捕獲窗口另列；報告格式與提交粒度由專案決定 |
| [2026-10-23_101000-unity-particle-restore-needs-unitypy-or-assetripper-not-il2cppdumper.md](2026-10-23_101000-unity-particle-restore-needs-unitypy-or-assetripper-not-il2cppdumper.md) | candidate | 粒子還原：UnityPy／AssetRipper；Il2CppDumper／AssetStudio 非主路徑 |
| [2026-10-16_173200-il2cpp-paytable-getmain-takes-system-char-not-string.md](2026-10-16_173200-il2cpp-paytable-getmain-takes-system-char-not-string.md) | candidate | GetMainPayoutInfo 可能是 System.Char（U16），勿 string_new；Dictionary&lt;char&gt; 作回退 |
| [2026-09-24_141900-slot-device-ui-harvest-via-owned-cryptor-lab-gateway.md](2026-09-24_141900-slot-device-ui-harvest-via-owned-cryptor-lab-gateway.md) | candidate | 裝置 UI harvest：自有 AES lab gateway + fixture loop；Frida 只導 game TCP；禁正式 MITM |
| [2026-09-24_135500-slot-continue-cta-scorer-needs-matte-green-and-left-band.md](2026-09-24_135500-slot-continue-cta-scorer-needs-matte-green-and-left-band.md) | candidate | Continue scorer 用 matte green＋左帶；gold-alone 誤報 Wild；screencap 需 retry |
| [2026-09-24_132000-slot-classic-chip-fx-is-not-classic-payout-window.md](2026-09-24_132000-slot-classic-chip-fx-is-not-classic-payout-window.md) | candidate | Classic ChipsWin FX ≠ classic payout window；FX 常 Create-on-demand 需 hook Create |
| [2026-09-24_114500-slot-base-line-wins-may-bypass-payout-window-show.md](2026-09-24_114500-slot-base-line-wins-may-bypass-payout-window-show.md) | candidate | 小額線獎可全程不進 PayoutWindow.Show；0 enter 先用 lab Show 驗 hook |
| [2026-09-24_113000-slot-payout-create-needs-path-rect-sound-and-settings-init.md](2026-09-24_113000-slot-payout-create-needs-path-rect-sound-and-settings-init.md) | candidate | Create 需 `_Path`+donor Rect/SoundStore；Settings 要 `runtime_object_init`；RuntimeAnimatorController 資產≠場景 AnimatorController 元件 |
| [2026-09-24_110000-slot-shared-payout-show-needs-setup-not-blind-sibling-invoke.md](2026-09-24_110000-slot-shared-payout-show-needs-setup-not-blind-sibling-invoke.md) | candidate | 共用 Payout Show 盲呼叫會開錯 sibling；需 Create/Setup；FindObjectsOfTypeAll poll 危險；Frida Python RPC 全小寫 |
| [2026-09-24_105900-slot-freespin-series-may-use-spin-and-series-finish-not-bonus.md](2026-09-24_105900-slot-freespin-series-may-use-spin-and-series-finish-not-bonus.md) | candidate | 自然 FS 系列可走 ProcessFreeSpin+SPIN 與 SERIES_FINISH；BONUS／BonusRound 可存在但未觀測 |
| [2026-09-24_085100-slot-ui-harvest-lab-fixture-apply-shim-not-live-payout-forge.md](2026-09-24_085100-slot-ui-harvest-lab-fixture-apply-shim-not-live-payout-forge.md) | candidate | Slot UI harvest lab＝fixture＋解密後 apply-shim；勿偽造正式派彩；Parse 常空 Symbols；set_Count 等 ABI 須對齊 |
| [2026-09-21_111500-slot-celebration-window-hunt-continue-cta-not-midreel-gold.md](2026-09-21_111500-slot-celebration-window-hunt-continue-cta-not-midreel-gold.md) | validated | 獵慶祝窗用 Continue CTA；轉輪中金色多半是 Wild 金幣誤報 |
| [2026-09-21_111200-slot-audio-fourth-stack-and-win-tier-sfx-names.md](2026-09-21_111200-slot-audio-fourth-stack-and-win-tier-sfx-names.md) | validated | 進桌第四棧 AudioClip／sound_store；BIG／HUGE／SUPER 常與同名 SFX 對齊 |
| [2026-09-21_091600-slot-three-visual-planes-and-in-cabinet-anim-stack.md](2026-09-21_091600-slot-three-visual-planes-and-in-cabinet-anim-stack.md) | validated | 同一 cabinet 三視覺平面；進桌動畫是 ID→Spine/Animator/Particle/Audio，不是 5×3 靜態拼圖 |
| [2026-09-15_091500-slot-collapse-level-concurrent-pays.md](2026-09-15_091500-slot-collapse-level-concurrent-pays.md) | validated | 同一 Collapse level 可並發多符號；chip multiset partition + union tumble |
| [2026-09-14_170500-frida-chain-harness-nonblocking-stdout.md](2026-09-14_170500-frida-chain-harness-nonblocking-stdout.md) | validated | Frida chain harness 勿阻塞 readline；用 select/短超時才能讓 chain timeout 生效 |
| [2026-09-14_164000-slot-multi-level-collapse-one-result.md](2026-09-14_164000-slot-multi-level-collapse-one-result.md) | validated | Rewards 多 level + Collapse = 同 RESULT 內多段付費 cascade；先 sim tumble 再改 ways 公式 |
| [2026-09-14_163000-slot-collapse-often-single-result.md](2026-09-14_163000-slot-collapse-often-single-result.md) | validated | Collapse NewSymbols 常同 RESULT 交付；勿假設每次 tumble 都有第 2 段 ProcessResult |
| [2026-09-14_162000-slot-rewards-chips-per-way-and-collapse.md](2026-09-14_162000-slot-rewards-chips-per-way-and-collapse.md) | validated | Rewards 的 Chips 是每 way 一筆；Σ Amount==Payout；Collapse= cascade |
| [2026-09-14_160500-slot-ways-payout-gap-dump-state-rewards-first.md](2026-09-14_160500-slot-ways-payout-gap-dump-state-rewards-first.md) | validated | ways 多數 exact 後若 Payout 仍偏高，先 dump StateInfo/Rewards，勿先改 ways 公式 |
| [2026-09-14_153800-slot-in-reel-vs-paytable-art-presentations.md](2026-09-14_153800-slot-in-reel-vs-paytable-art-presentations.md) | validated | 同一協議 ID 須分錄轉軸互動與賠付表靜態兩套美術，不可互相覆蓋 |
| [2026-09-14_153000-slot-variable-lines-reel-major-jagged-grid.md](2026-09-14_153000-slot-variable-lines-reel-major-jagged-grid.md) | validated | variable-lines `visibleGrid` 是 reel-major jagged；HTML/validator 勿當 row-major；high 角色優先賠付表完整構圖 |
| [2026-09-14_151200-unitypy-spine-atlas-y-origin-probe.md](2026-09-14_151200-unitypy-spine-atlas-y-origin-probe.md) | validated | UnityPy 匯出 Spine atlas 時先 A/B 驗證 xy Y 原點，再批量切片 |
| [2026-09-14_150000-slot-variable-lines-ways-desk-match.md](2026-09-14_150000-slot-variable-lines-ways-desk-match.md) | validated | variable-lines：TB=Bet×BetMultiplier；最長 L→R ways×tableMult×TB 對 Payout |
| [2026-09-14_144100-slot-variable-lines-is-third-win-mode.md](2026-09-14_144100-slot-variable-lines-is-third-win-mode.md) | validated | 動態高度「条赔付线」是第三種 winMode；勿塞進固定 paylines 或 all-ways，也勿重用固定線 chipScale |
| [2026-09-14_141200-restore-unity-preview-composite-via-main-thread-or-cdn.md](2026-09-14_141200-restore-unity-preview-composite-via-main-thread-or-cdn.md) | validated | 空 SpriteName 的 preview／title：main-thread texture dump → CDN 開啟窗 → GPU；idle 需強制重繪；步驟不進 technique-free viewer |
| [2026-09-14_134900-choose-category-preview-texture-is-composite-not-layer-sprites.md](2026-09-14_134900-choose-category-preview-texture-is-composite-not-layer-sprites.md) | validated | Choose-category `preview_texture` 是合成預覽；光暈／主體／底座／字標多半是藝術層，不是可獨立 atlas 匯出的 sprite |
| [2026-09-14_134800-uiatlasrect-valid-false-null-pointer-blocks-uv-export.md](2026-09-14_134800-uiatlasrect-valid-false-null-pointer-blocks-uv-export.md) | validated | UIAtlasRect 即使有 PixelSize，valid=false／Pointer null／unit UV 時不可 ReadPixels；改標 screen-isolated |
| [2026-09-14_113500-pua-icon-glyph-may-live-in-separate-icons-font.md](2026-09-14_113500-pua-icon-glyph-may-live-in-separate-icons-font.md) | validated | PUA icon 的來源可能是獨立 Icons font；用 cmap 驗證，不要把 body font 名稱當成 glyph source |
| [2026-09-14_111500-unity-inline-icon-may-be-private-use-font-glyph.md](2026-09-14_111500-unity-inline-icon-may-be-private-use-font-glyph.md) | validated | Sprite 清單沒有小圖示時，檢查 `UIText` Private Use Area codepoint 與 font glyph UV；勿誤配相似 PNG |
| [2026-09-14_101121-compact-xml-attribute-may-have-sibling-overrides.md](2026-09-14_101121-compact-xml-attribute-may-have-sibling-overrides.md) | validated | Compact XML attribute 可能與 sibling elements 共同組成完整集合；三邊界計數後合併，勿推測補值 |
| [2026-09-14_082500-unity-atlas-manifest-after-frida-sprite-name.md](2026-09-14_082500-unity-atlas-manifest-after-frida-sprite-name.md) | validated | Frida SpriteName 後建 manifest／hash 直查；custom `UIAtlasRect` 以 runtime UV + render-thread ReadPixels 匯出；MSE 僅 fallback |
| [2026-09-10_084100-session-scoped-c2s-command-synthesis-vs-wire-replay.md](2026-09-10_084100-session-scoped-c2s-command-synthesis-vs-wire-replay.md) | validated | Session-scoped C2S 命令字串需動態合成；勿重播舊 desk/deal wire；RESULT→NEXT、post-bet deal、zlib S2C |
| [2026-09-09_172000-c2s-socket-write-may-length-prefix-encrypt-data.md](2026-09-09_172000-c2s-socket-write-may-length-prefix-encrypt-data.md) | validated | EncryptData 密文送出前可能再加 C2S 長度前綴（短 `u8`、長 `FF`+u32be），不是 raw AES |
| [2026-09-09_170600-frida-socket-send-may-be-tls-not-encrypt-data.md](2026-09-09_170600-frida-socket-send-may-be-tls-not-encrypt-data.md) | validated | Frida `send()` 可能是 TLS record（`17 03 03`），不是 EncryptData；schema 要 hook 明文入口 |
| [2026-09-09_161500-il2cpp-c2s-protocol-may-be-cli-command-templates-in-metadata.md](2026-09-09_161500-il2cpp-c2s-protocol-may-be-cli-command-templates-in-metadata.md) | validated | IL2CPP C2S 協定可能是 metadata 字串表裡的 CLI 命令模板（`VERB -x{0}`），先查表再反編譯 |
| [2026-09-09_112800-unity-ui-identity-from-loaded-objects-not-screenshot.md](2026-09-09_112800-unity-ui-identity-from-loaded-objects-not-screenshot.md) | validated | 畫面 UI 身分來自已載入物件，不是截圖或 hash cache |
| [2026-09-09_094510-cleardata-spawn-delay-thread-attach.md](2026-09-09_094510-cleardata-spawn-delay-thread-attach.md) | validated | `pm clear` spawn 要延遲 `il2cpp_thread_attach`，否則 domain 可見仍會 abort |
| [2026-09-08_171200-slot-play-rules-compare-cabinets-without-rng.md](2026-09-08_171200-slot-play-rules-compare-cabinets-without-rng.md) | validated | 每個 cabinet 用固定 play-rules 欄位比較玩法，不含 RNG／數字賠表 |
| [2026-09-08_165800-slot-spin-fixtures-pair-json-manifest-and-reel-crop.md](2026-09-08_165800-slot-spin-fixtures-pair-json-manifest-and-reel-crop.md) | validated | 每轉用 sampleId 綁定完整座標 JSON、reels-only crop 與 manifest validator |
| [2026-09-08_162200-symbol-dto-id-may-be-one-char-strip-not-resource-name.md](2026-09-08_162200-symbol-dto-id-may-be-one-char-strip-not-resource-name.md) | validated | parsed symbol ID 可能是 1 字元 strip code，不是 resource 名 |
| [2026-09-08_154800-wrapper-extras-may-be-ctor-invoke-clone-not-parseall.md](2026-09-08_154800-wrapper-extras-may-be-ctor-invoke-clone-not-parseall.md) | validated | wrapper 在 Parse 外可能只有 ctor/Invoke/Clone，不是 nested ParseAll |
| [2026-09-08_154000-nested-dto-may-fill-via-ctor-without-parse.md](2026-09-08_154000-nested-dto-may-fill-via-ctor-without-parse.md) | validated | 無 Parse* 的巢狀 DTO 可能只靠 ctor + field store |
| [2026-09-08_153400-nested-dtos-may-have-own-parse-beside-wrapper.md](2026-09-08_153400-nested-dtos-may-have-own-parse-beside-wrapper.md) | validated | 巢狀 DTO 可有自己的 Parse/ParseAll，在 wrapper Parse 前／後 |
| [2026-09-08_152200-nested-dto-ctors-may-sit-before-after-parse-not-apply.md](2026-09-08_152200-nested-dto-ctors-may-sit-before-after-parse-not-apply.md) | validated | 巢狀 DTO ctor 可能在 Parse 前／後，不在 Process* apply |
| [2026-09-08_151000-parse-may-construct-wrapper-not-nested-dtos.md](2026-09-08_151000-parse-may-construct-wrapper-not-nested-dtos.md) | validated | Parse 可能只 new 事件 wrapper，巢狀 DTO ctor 不必出現 |
| [2026-09-08_150200-parse-may-store-dto-fields-without-setters.md](2026-09-08_150200-parse-may-store-dto-fields-without-setters.md) | validated | Parse 填 DTO 可能直接 store 欄位，不必呼叫 set_* |
| [2026-09-08_144800-parse-may-convert-xml-via-enum-parse-without-get-value.md](2026-09-08_144800-parse-may-convert-xml-via-enum-parse-without-get-value.md) | validated | Parse 可能用 Enum.Parse/Int64.TryParse 填值，不必經過 get_Value |
| [2026-09-08_144000-nested-element-attribute-may-not-share-load-tree-xattribute.md](2026-09-08_144000-nested-element-attribute-may-not-share-load-tree-xattribute.md) | validated | 子 Element 的 Attribute 不必與 Load 樹共用 XAttribute |
| [2026-09-08_143200-elements-iterator-current-may-be-nested-xelement-ctor.md](2026-09-08_143200-elements-iterator-current-may-be-nested-xelement-ctor.md) | validated | Elements iterator 的 Current 可能是巢狀 XElement ctor |
| [2026-09-08_142800-parse-xcontainer-element-retval-may-be-nested-ctor-not-load-tree.md](2026-09-08_142800-parse-xcontainer-element-retval-may-be-nested-ctor-not-load-tree.md) | validated | Parse 的 XContainer.Element 回傳可能是巢狀 ctor，不是 Load 樹 |
| [2026-09-08_141000-parse-xelement-args-may-navigate-via-xcontainer-element.md](2026-09-08_141000-parse-xelement-args-may-navigate-via-xcontainer-element.md) | validated | Parse 參數上可能走 XContainer.Element/Elements，不是 get_Value |
| [2026-09-08_140200-parse-wrapper-attribute-may-share-load-tree-xattribute.md](2026-09-08_140200-parse-wrapper-attribute-may-share-load-tree-xattribute.md) | validated | Parse wrapper 的 Attribute 可與 Load 樹共用 XAttribute |
| [2026-09-07_143800-unity-feature-art-lives-in-unitycache-not-apk.md](2026-09-07_143800-unity-feature-art-lives-in-unitycache-not-apk.md) | validated | 功能美術常在 UnityCache `__data`，不在 APK |
| [2026-09-07_144800-unity-game-session-may-be-custom-tcp-not-tls443.md](2026-09-07_144800-unity-game-session-may-be-custom-tcp-not-tls443.md) | validated | 業務 session 常是非 443 自訂 TCP，不是只 MITM HTTPS |
| [2026-09-07_163400-il2cpp-sendpacket-arg-class-is-the-opcode.md](2026-09-07_163400-il2cpp-sendpacket-arg-class-is-the-opcode.md) | validated | `SendPacket` 記 packet class 名，不要 dump EncryptData 字串 |
| [2026-09-07_170500-parseresult-arg-class-can-be-xdocument-when-c2s-is-not-xml.md](2026-09-07_170500-parseresult-arg-class-can-be-xdocument-when-c2s-is-not-xml.md) | validated | ParseResult arg1 可為 XDocument，與 C2S first-char 無關 |
| [2026-09-07_172200-slot-s2c-may-apply-via-processspin-gameaction-not-parseresult.md](2026-09-07_172200-slot-s2c-may-apply-via-processspin-gameaction-not-parseresult.md) | validated | 旋轉 S2C 可能走 ProcessSpin / GameAction[]，不是下注封包的 ParseResult |
| [2026-09-07_175500-leave-live-table-may-send-offers-then-leave-then-menu-layout.md](2026-09-07_175500-leave-live-table-may-send-offers-then-leave-then-menu-layout.md) | validated | 離桌可能先 offers、再 leave、再 menu-layout |
| [2026-09-08_083000-same-packet-class-encryptdata-length-can-vary.md](2026-09-08_083000-same-packet-class-encryptdata-length-can-vary.md) | validated | 同一 packet class 的 EncryptData 長度可隨桌／下注／featured vs grid 漂移 |
| [2026-09-08_094000-inspect-live-cryptor-object-before-key-recovery.md](2026-09-08_094000-inspect-live-cryptor-object-before-key-recovery.md) | validated | 先解析 interface field 的 live cryptor class 與 pre-encrypt packet shape |
| [2026-09-08_112200-live-cipher-mode-from-backing-enum-not-string-table.md](2026-09-08_112200-live-cipher-mode-from-backing-enum-not-string-table.md) | validated | Live mode／padding 讀 algorithm backing enum 名，不是字串表 |
| [2026-09-08_112201-client-il2cpp-may-embed-unused-server-factory-types.md](2026-09-08_112201-client-il2cpp-may-embed-unused-server-factory-types.md) | validated | Client 內嵌的 Server.* factory 可能從未被 live 呼叫 |
| [2026-09-08_130500-xmlreader-create-first-arg-not-nearby-stream-ctors.md](2026-09-08_130500-xmlreader-create-first-arg-not-nearby-stream-ctors.md) | validated | XmlReader.Create 第一參數類型勝過同窗口 MemoryStream／GetString |
| [2026-09-08_130800-same-thread-dt-window-after-decrypt-not-global-live.md](2026-09-08_130800-same-thread-dt-window-after-decrypt-not-global-live.md) | validated | Decrypt 後同 thread 短 dt 才算 hop，不是全域 LIVE |
| [2026-09-08_131500-il2cpp-object-identity-uses-return-register-not-interceptor-retval.md](2026-09-08_131500-il2cpp-object-identity-uses-return-register-not-interceptor-retval.md) | validated | IL2CPP 物件 identity 用 return register，不是 Interceptor retval |
| [2026-09-08_135800-xname-get-substring-this-may-not-be-xmlreader-name.md](2026-09-08_135800-xname-get-substring-this-may-not-be-xmlreader-name.md) | validated | XName.Get 的 Substring.this 不必是 XmlReader/XName getters |
| [2026-09-08_135500-xname-get-substring-this-may-not-be-decrypt-getstring.md](2026-09-08_135500-xname-get-substring-this-may-not-be-decrypt-getstring.md) | validated | XName.Get 的 Substring.this 不必是 Decrypt GetString |
| [2026-09-08_135200-xname-get-string-may-be-substring-not-getstring.md](2026-09-08_135200-xname-get-string-may-be-substring-not-getstring.md) | validated | XName.Get 的 String 可能是 Substring，不是 Decrypt GetString |
| [2026-09-08_134800-xname-get-string-may-not-be-decrypt-getstring.md](2026-09-08_134800-xname-get-string-may-not-be-decrypt-getstring.md) | validated | XName.Get 的 String 不必是 Decrypt GetString 物件 |
| [2026-09-08_134500-ctor-xname-object-may-not-equal-load-element-get-name.md](2026-09-08_134500-ctor-xname-object-may-not-equal-load-element-get-name.md) | validated | ctor XName 物件不必等於 Load Element/get_Name |
| [2026-09-08_134200-skipnotify-child-xelement-may-be-another-ctor-not-clonenode.md](2026-09-08_134200-skipnotify-child-xelement-may-be-another-ctor-not-clonenode.md) | validated | SkipNotify 子 XElement 可能是另一個 ctor，不是 CloneNode/Load |
| [2026-09-08_134000-xelement-xname-fill-may-use-skipnotify-not-public-add.md](2026-09-08_134000-xelement-xname-fill-may-use-skipnotify-not-public-add.md) | validated | XElement(XName) 填充可能走 SkipNotify，不是 public Add |
| [2026-09-08_133000-parse-xelement-args-may-be-ctor-copies-not-load-tree.md](2026-09-08_133000-parse-xelement-args-may-be-ctor-copies-not-load-tree.md) | validated | Parse 的 XElement 可能是 ctor 複本，不是 Load 樹節點 |

2026-10-26 抽象化覆核：近期候選改以參數／生命週期／資料契約方法表述；報告工具邊界條目因缺獨立重用證據改回 candidate。檔名保留相容，方法見 [IL2CPP 契約驗證](../../../../analysis/unity/workflows/il2cpp-runtime-contract-validation.md)。

| [2026-11-06_160000-runtime-layout-copy-identity-and-view-topology.md](2026-11-06_160000-runtime-layout-copy-identity-and-view-topology.md) | candidate | 同版欄位布局、保留 ID 的副本與獨立 view 格位映射。 |

- [從前段事件找回回放差額](2026-11-10_084400-replay-predecessor-rewards-before-reconciling.md) · candidate

- [在轉場的第一個可見畫格驗收](2026-11-10_090700-validate-first-revealed-frame.md) · candidate

- [依同版指令核對原生控制代碼寬度](2026-11-10_145400-verify-native-handle-width-before-release.md) · candidate
