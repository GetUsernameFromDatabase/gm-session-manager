# Graph Report - gm-session-manager  (2026-12-10)

## Corpus Check
- 476 files · ~829,019 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 68 file(s) not represented in the graph (top: .templ 54, (none) 4, .css 4)

## Summary
- 6213 nodes · 33065 edges · 240 communities (172 shown, 68 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 2359 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `b69d2a86`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- combobox_templ.go
- context.Context
- TestTaughtPicked
- createProvider
- Client
- SheetView
- combobox.js
- database/sql.NullInt64
- ftPrerequisite
- ftRec
- select.js
- Store
- Sheet
- CountEntriesBySourceRow
- floating_ui_dom.js
- perm.go
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- CompendiumView
- Merge
- notes.js
- WizardView
- popover.js
- github.com/a-h/templ.Attributes
- Project Rules (CLAUDE.md, README)
- handoff
- CombatantView
- TestBringBackAccept
- app.js
- tabbable.js
- useDismiss
- NullID
- takehome_test.go
- command.js
- dialog.js
- planSwitch
- ParseAidedd
- tooltip.js
- CampaignSources
- Input
- CompendiumEntry
- Spell
- composite.js
- viewerCtx
- mirror
- vendorjs/main.go
- connListener
- newTestEnv
- testing.T
- floating_focus_manager.js
- Release Workflow
- useListNavigation
- ParseWikidot
- shadcn-templ Config
- ParseArmorTraining
- golangci-lint Config
- Entry
- buildReview
- radiogroup.js
- NameDesc
- .reports
- Sheet
- sqlc Config
- github.com/gin-gonic/gin.Context
- report
- Claude Settings
- Command
- use_transition_status.js
- playwright
- NullID
- DecodeData
- checkbox.js
- DownloadFiveTools
- switch.js
- app
- tabs.js
- portal.js
- useClick
- ParseWiki
- useFocus
- mark_others.js
- run
- Lint and Release Rules
- Attachment
- Badge
- useTypeahead
- Player
- Validator Rule
- Go Module
- fields.js
- live.js
- internal_backdrop.js
- Slugify
- mounted
- newPlayerEnv
- net.IP
- .data
- NewClient
- pause_windows.go
- ftBook
- notes.js
- BlockEditor
- errBodyWriter
- Input
- newValidator
- popover_templ.go
- .source
- ParseEffects
- vars
- NewUserError
- compendiumSummary
- Hub
- Button
- net/http/httptest.ResponseRecorder
- task
- Before/after pairs
- env
- jsconfig.json
- open5e.go
- ASIError
- TakeHomeFile
- cert.go
- IMPORT_LINK_ROW
- IMPORT_LINK_FIELD
- tabs_templ.go
- .Entry
- Note
- CompendiumKind
- run.sh
- MAX_SUB_BLOCKS
- cert.go
- toast_templ.go
- main
- ftNamed
- shared.d.ts
- CMD_FIELD
- CONSOLE_LEVELS
- CONSOLE_MSG
- CONSOLE_PAGE
- CONSOLE_SIZE
- App
- KEY
- MAX_STEP_BYTES
- MAX_STEPS
- MSG
- ROUTES
- SAFE_SCHEMES
- WIKILINK
- Item
- IMPORT_FILTER_ALL
- IMPORT_FILTER_CATEGORY
- IMPORT_FILTER_NONE
- IMPORT_FILTER_STATUS
- IMPORT_ROWS_FIELD
- IMPORT_STATUS_ANY
- IMPORT_STATUS_BROKEN
- IMPORT_STATUS_TICKED
- IMPORT_STATUS_UNTICKED
- ImagePage
- reqLog
- github.com/gin-gonic/gin.HandlerFunc
- Browser check
- dev:changed
- release.sh
- fmt
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- Book
- CoreTraits
- IMPORT_CAT_SOURCE
- deathFix
- dev:build
- DownloadOpen5e
- build.sh
- before
- ImportView
- .deleteUnused
- dev:generate
- lint
- experiments
- update_test.go
- use_collapsible_panel.js
- alert_templ.go
- tasks
- Campaign
- lint.sh
- seed
- .pick
- run:before
- collapsible.js
- IMPORT_CAT_TARGET
- fmt.sh
- dev:migrations
- gofiles.sh
- .renderCompendium
- rosterCard
- CustomMod
- Topic
- Pending
- ftItemData
- sourcesEnv
- db/CLAUDE.md
- looseString
- IMPORT_STATUS_SHARED
- KindFacets
- BuilderPickItems
- .facetLineOf
- facetKinds
- Character
- assetETags
- IMPORT_NOT_SAVED
- run:player
- run:test
- setup
- setup.sh
- start.sh
- countWriter
- core/CLAUDE.md
- sourceUsedError
- .facetOpts

## God Nodes (most connected - your core abstractions)
1. `Path()` - 370 edges
2. `newTestEnv()` - 226 edges
3. `Button()` - 150 edges
4. `Sheet` - 146 edges
5. `CN()` - 123 edges
6. `NullID()` - 114 edges
7. `SheetView` - 107 edges
8. `Queries` - 106 edges
9. `CompendiumKind` - 76 edges
10. `IfElse()` - 69 edges

## Surprising Connections (you probably didn't know these)
- `The timer` --references--> `install()`  [INFERRED]
  deploy/README.md → cmd/vendorjs/main.go
- `graphify skill trigger` --semantically_similar_to--> `graphify Usage Rules`  [INFERRED] [semantically similar]
  .claude/CLAUDE.md → CLAUDE.md
- `TestPlanNotes()` --calls--> `note`  [INFERRED]
  internal/web/home_files_merge_test.go → cmd/seed/main.go
- `rewriteZip()` --calls--> `writeFile()`  [INFERRED]
  internal/export/takehome_test.go → deploy/update_test.go
- `TestReadStarterRefusals()` --calls--> `writeFile()`  [INFERRED]
  internal/export/takehome_test.go → deploy/update_test.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Server-side visibility enforcement** — claude_server_side_visibility, claude_permissions_table, claude_note_block_visibility, claude_table_driven_tests [EXTRACTED 1.00]
- **Device identity and admin access model** — claude_session_tokens, claude_admin_rule, claude_identity_rule, claude_sessions_vs_game_sessions, readme_gm_other_device [INFERRED 0.85]
- **Command to live-view patch pipeline** — claude_commands_not_sheets, claude_minimal_ws_patches, claude_live_views, claude_ui_conventions [INFERRED 0.85]

## Communities (240 total, 68 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.14
Nodes (63): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+55 more)

### Community 1 - "combobox_templ.go"
Cohesion: 0.08
Nodes (47): Align, ChipProps, ChipsInputProps, ChipsProps, ContentProps, ctxKey, ctxState, EmptyProps (+39 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (93): keepAwake(), SortSources(), writeOrder(), ListImageCharactersRow, ListImageEntitiesRow, LevelUp, SearchReadableBlocksRow, CreateCombatantParams (+85 more)

### Community 3 - "TestTaughtPicked"
Cohesion: 0.67
Nodes (3): TestTaughtPicked(), taughtPicked(), taughtRules()

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "Client"
Cohesion: 0.08
Nodes (15): countingHandler, fakeHandler, Handler, message, patchMessage, stateHandler, viewPatch, Client (+7 more)

### Community 6 - "SheetView"
Cohesion: 0.05
Nodes (94): Variant, Card(), Content(), Description(), Header(), Title(), TriggerFor(), ConditionTip() (+86 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "database/sql.NullInt64"
Cohesion: 0.02
Nodes (69): GetImageRow, ListImagesRow, Condition, CreateConditionParams, ListCombatantsRow, ListHomeCharactersRow, ImageVersion(), ImageLook (+61 more)

### Community 9 - "ftPrerequisite"
Cohesion: 0.22
Nodes (8): ftClassFeature, ftClassRefs, ftCode(), ftWeaponVariant(), TestFiveToolsWeaponVariant(), keepReferencedFeatures(), featuresSearchText(), ftFeatureKey()

### Community 10 - "ftRec"
Cohesion: 0.22
Nodes (11): ftRec, ftCopyTargets(), ftDecode(), copyIndex(), copyTargets(), ftMod(), ftName(), ftReplaceText() (+3 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "Store"
Cohesion: 0.08
Nodes (43): copySource(), importOnce(), newStore(), TestHomebrew(), TestImportIsIdempotent(), TestImportRefusesHomebrewKey(), TestMonsterImageBinding(), TestNormalizedShapes() (+35 more)

### Community 13 - "Sheet"
Cohesion: 0.07
Nodes (19): Part, Skill, parseMastery(), TestCustomMods(), TestModifier(), TestWeaponKind(), magicParts(), skillByKey() (+11 more)

### Community 14 - "CountEntriesBySourceRow"
Cohesion: 0.11
Nodes (20): sortedKeys(), undated(), CountEntriesBySourceRow, CountSharedBySourceRow, CompendiumSource, lostDot(), sourceCountLink(), emptySourceKeys() (+12 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "perm.go"
Cohesion: 0.03
Nodes (71): ListCharacterNamesRow, GetBlockRow, Visibility, internal/perm, Fields, NewLook(), ParseFields(), VisibleEntity() (+63 more)

### Community 17 - "use_hover.js"
Cohesion: 0.09
Nodes (41): applySafePolygonPointerEventsMutation(), clearSafePolygonPointerEventsMutation(), createHoverInteraction(), emitClosed(), getDelay(), getRestMs(), hasIntersectingEdge(), isClickLikeOpenEvent() (+33 more)

### Community 18 - "floating_ui_core.js"
Cohesion: 0.13
Nodes (37): arrowMiddleware(), getLogicalSide(), hideMiddleware(), isRtlAt(), roundByDPR(), useAnchorPositioning(), getOffsetData(), middleware() (+29 more)

### Community 19 - "scroll_lock.js"
Cohesion: 0.11
Nodes (15): anchoredPopupScrollLock(), AnimationFrame, getViewportScroller(), hasInsetScrollbars(), isOverflowElement(), isPageScrollLocked(), preventScrollInsetScrollbars(), cleanup() (+7 more)

### Community 20 - "CompendiumView"
Cohesion: 0.11
Nodes (22): ListHomebrewLinksRow, ListSharedWithRow, CompendiumURL(), TestHrefKeepsPicksOfSelectedKinds(), CompendiumBrowse(), compendiumClear(), compendiumFilterCount(), compendiumQState() (+14 more)

### Community 21 - "Merge"
Cohesion: 0.27
Nodes (12): sheetMap, finish(), GroupDiff, GroupKeys(), GroupLabel(), Merge(), signature(), TakeBuild() (+4 more)

### Community 22 - "notes.js"
Cohesion: 0.12
Nodes (22): nodeActions(), openWeb(), closeMenu(), imagesIn(), imageSrc(), isGM(), isImage(), KEEP_IMAGES (+14 more)

### Community 23 - "WizardView"
Cohesion: 0.10
Nodes (36): Footer(), initialValue(), Item(), RadioGroup(), state(), DirectionAttributes(), homeFileGroup(), homeFileSource() (+28 more)

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (195): Props, Props, Size, ActionProps, ContentProps, DescriptionProps, FooterProps, HeaderProps (+187 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "handoff"
Cohesion: 0.23
Nodes (3): closeServers(), removeFile(), handoff

### Community 28 - "CombatantView"
Cohesion: 0.08
Nodes (44): Defenses, addCombatantForm(), addCombatants(), beingBadge(), combatantChip(), combatantName(), combatantRow(), conditionDialog() (+36 more)

### Community 29 - "TestBringBackAccept"
Cohesion: 0.14
Nodes (22): TakeHome, testEnv, mentionDoc(), newExtrasEnv(), TestBringBackAcceptExtras(), TestBringBackAcceptFiles(), TestBringBackStaleExtras(), TestNewCharacterFromGM() (+14 more)

### Community 30 - "app.js"
Cohesion: 0.07
Nodes (31): addSharedHeads(), checkLink(), checkLinks(), clearDisplay(), clearSourceSelection(), commandChoices(), commandHint(), commandState() (+23 more)

### Community 31 - "tabbable.js"
Cohesion: 0.14
Nodes (28): activeElement(), appendCandidates(), appendMatchingElements(), contains(), disableFocusInside(), enableFocusInside(), focusable(), getComposedChildren() (+20 more)

### Community 32 - "useDismiss"
Cohesion: 0.19
Nodes (25): contains(), getTarget(), isLastTraversableNode(), normalizeBubbles(), useDismiss(), addTargetEventListenerOnce(), close(), closeOnEscapeKeyDown() (+17 more)

### Community 33 - "NullID"
Cohesion: 0.11
Nodes (37): TestMonsterAtZeroHPUnaffected(), acBonusForm(), effectFix, newEffectFix(), notes(), TestAllyEffects(), TestConcentrationCascade(), TestEffectModRows() (+29 more)

### Community 34 - "takehome_test.go"
Cohesion: 0.14
Nodes (33): ReadTakeHome(), effectsTakeHome(), plainTakeHome(), rewriteZip(), sampleBringBack(), sampleFallback(), sampleNewCharacter(), sampleStarter() (+25 more)

### Community 35 - "command.js"
Cohesion: 0.18
Nodes (24): activateItem(), commandScore(), commandScoreInner(), filterItems(), findNextSibling(), findPreviousSibling(), formatInput(), getSelectedItem() (+16 more)

### Community 36 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 37 - "planSwitch"
Cohesion: 0.07
Nodes (23): featureSwitch, ftRaceAbility(), Pin, featureNames(), SubclassRef, SwitchFeature, SwitchPlan, PlanSourceSwitch() (+15 more)

### Community 38 - "ParseAidedd"
Cohesion: 0.20
Nodes (19): abilityMod(), ParseAidedd(), statLabel(), textLines(), firstInt(), TestParseAidedd(), ParsePlainPage(), attr() (+11 more)

### Community 39 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 40 - "CampaignSources"
Cohesion: 0.15
Nodes (15): Action(), campaignSourceRow(), CampaignSources(), CampaignSourcesLive(), sourceGroupButton(), CampaignSourcesView, sourceRowTitle(), FiveToolsProgress() (+7 more)

### Community 41 - "Input"
Cohesion: 0.07
Nodes (75): ctxKey, ctxState, Props, Dialog(), Close(), CloseFor(), Content(), Description() (+67 more)

### Community 42 - "CompendiumEntry"
Cohesion: 0.08
Nodes (33): Decode(), SpellData, CompendiumEntry, TestSlotMaxima(), ClassInfo, ClassLevel, CasterLevel(), SlotMaxima() (+25 more)

### Community 43 - "Spell"
Cohesion: 0.07
Nodes (31): ListSubclassesOfRow, FreeCast(), SwapFeatSpell(), ClassFeature, LevelUpPlan, Spell, spellFromRow(), addClassSpells() (+23 more)

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.24
Nodes (7): TopicKind, CanAddSources(), NotFoundIsNil(), liveKey, liveKind, liveView, viewerCtx

### Community 46 - "mirror"
Cohesion: 0.32
Nodes (5): bookWriter, mirror, downloadBook(), filterDoc(), filterSource()

### Community 47 - "vendorjs/main.go"
Cohesion: 0.11
Nodes (30): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+22 more)

### Community 48 - "connListener"
Cohesion: 0.25
Nodes (5): newConnListener(), route(), SplitTLS(), connListener, peekedConn

### Community 49 - "newTestEnv"
Cohesion: 0.03
Nodes (170): TestRealSource(), Import(), TestUpgradeSheet(), ParseSheet(), TestMarkdown(), Path(), TestPath(), TestPathPanicsOnWrongIDCount() (+162 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (156): TestNamesMatchGo(), Defense, TestDecode(), TestFiveToolsBooks(), feature(), RemoveSourceDir(), TestRemoveSourceDir(), serveOpen5e() (+148 more)

### Community 51 - "floating_focus_manager.js"
Cohesion: 0.23
Nodes (17): addPreviouslyFocusedElement(), clearDisconnectedPreviouslyFocusedElements(), createFocusGuard(), enqueueFocus(), getEventType(), getFirstTabbableElement(), getFloatingFocusElement(), getPreviouslyFocusedElement() (+9 more)

### Community 52 - "Release Workflow"
Cohesion: 0.10
Nodes (19): GH_TOKEN, VERSION, jobs, release, name, permissions, contents, tags (+11 more)

### Community 53 - "useListNavigation"
Cohesion: 0.24
Nodes (12): doSwitch(), isCrossOrientationCloseKey(), isCrossOrientationOpenKey(), isMainOrientationKey(), isMainOrientationToEndKey(), isVirtualClick(), isVirtualPointerEvent(), useListNavigation() (+4 more)

### Community 54 - "ParseWikidot"
Cohesion: 0.11
Nodes (27): block, ClassFeature, ClassData, dnd5eFeatures(), TestFiveToolsClassLevelUp(), TestFiveToolsCoreTraitsShapes(), withCoreTraits(), cellAt() (+19 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseArmorTraining"
Cohesion: 0.13
Nodes (12): ftProfTexts(), ftSkillNames(), armorGrants(), ArmorKindNamed(), armorKinds(), armorOnly(), armorSourceKey(), ArmorTrainingText() (+4 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - "Entry"
Cohesion: 0.13
Nodes (21): Entry, Site, Source, sourceFormat, parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets() (+13 more)

### Community 59 - "buildReview"
Cohesion: 0.15
Nodes (19): buildReview(), categoryKey(), cell(), columnOverview(), guessMapping(), headerScore(), httpHost(), isHTTPLink() (+11 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "NameDesc"
Cohesion: 0.10
Nodes (31): Cantrips(), firstTable(), LevelSpells(), OptionPrerequisite(), Options(), TestOptions(), NameDesc, AddResistance() (+23 more)

### Community 62 - ".reports"
Cohesion: 0.22
Nodes (16): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+8 more)

### Community 63 - "Sheet"
Cohesion: 0.07
Nodes (23): SetupSnapshot, TestResistances(), ArmorEffect(), addedRemoved(), describe(), diffNames(), itemNames(), orNone() (+15 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "github.com/gin-gonic/gin.Context"
Cohesion: 0.02
Nodes (51): FromContext(), ValidKind(), ReadPicks(), TestReadPicks(), PageSourceKey(), SiteByKey(), Campaign, Entity (+43 more)

### Community 66 - "report"
Cohesion: 0.08
Nodes (23): Links, pmMark, pmNode, writer, applyMarks(), escape(), Markdown(), plain() (+15 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "Command"
Cohesion: 0.07
Nodes (49): Amount, CondOpKind, Effects, userText, parseFeature(), parseProf(), parseProfSet(), parseSet() (+41 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - "NullID"
Cohesion: 0.04
Nodes (70): HomebrewOwner, SaveHomebrew(), SeedHabitats(), targetColumns(), Queries, Character, GetNewCharacterByTokenRow, EffectMods() (+62 more)

### Community 72 - "DecodeData"
Cohesion: 0.09
Nodes (27): internal/compendium, SkillChoice(), TestSkillChoice(), DecodeData(), AbilityKeys(), SkillKeys(), Spellbook(), TestSpellbook() (+19 more)

### Community 73 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 74 - "DownloadFiveTools"
Cohesion: 0.29
Nodes (10): DownloadFiveTools(), RemoveFiveTools(), readDoc(), serveMirror(), TestDownloadFiveTools(), TestDownloadFiveToolsFailureLeavesNothing(), TestDownloadFiveToolsReplacesFolder(), TestDownloadLinksReprints() (+2 more)

### Community 75 - "switch.js"
Cohesion: 0.31
Nodes (5): forwardClick(), inputOf(), requestCheckedChange(), setup(), sync()

### Community 76 - "app"
Cohesion: 0.11
Nodes (17): env_file, environment, image, logging, network_mode, restart, user, volumes (+9 more)

### Community 77 - "tabs.js"
Cohesion: 0.56
Nodes (8): activationDirection(), activeValue(), destroy(), init(), isDisabled(), partsOf(), requestValueChange(), setActiveTab()

### Community 78 - "portal.js"
Cohesion: 0.39
Nodes (6): containerFor(), createOutsideGuards(), onFocus(), remove(), render(), setFocusManagerState()

### Community 79 - "useClick"
Cohesion: 0.39
Nodes (5): useClick(), getNextOpen(), onClick(), onMouseDown(), setOpenWithTouchDelay()

### Community 80 - "ParseWiki"
Cohesion: 0.21
Nodes (9): wikiLink(), wikiText(), CompendiumRefs(), ParseWiki(), ReplaceCompendiumLinks(), TestParseWiki(), WikiLinks(), WikiLink (+1 more)

### Community 81 - "useFocus"
Cohesion: 0.43
Nodes (6): isInsideEnabledTrigger(), matchesFocusVisible(), useFocus(), onBlur(), onFocus(), resetBlockedFocus()

### Community 82 - "mark_others.js"
Cohesion: 0.52
Nodes (6): applyAttributeToOthers(), buildKeepSet(), collectOutsideElements(), correctElements(), markOthers(), unwrapHost()

### Community 83 - "run"
Cohesion: 0.03
Nodes (78): fixture, tokens, loopbackHostOnly(), main(), parseFlags(), run(), TestLoopbackHostOnly(), TestParseFlags() (+70 more)

### Community 85 - "Attachment"
Cohesion: 0.06
Nodes (13): Attachment, csvSource(), parseCSV(), TestGuessMapping(), saveSniffed(), joinPath(), DisplaySrc(), JoinQRSrc() (+5 more)

### Community 86 - "Badge"
Cohesion: 0.04
Nodes (81): Props, Variant, SearchCompendiumRow, Signed(), Badge(), badgeClasses(), Content(), DisableTrigger() (+73 more)

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.08
Nodes (38): Player(), TestCanAddSources(), TestCanRemoveCondition(), BenchmarkCompendiumFacets(), BenchmarkCompendiumList(), BenchmarkCompendiumSearch(), BenchmarkEncounterState(), BenchmarkImportReview() (+30 more)

### Community 96 - "fields.js"
Cohesion: 0.26
Nodes (14): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+6 more)

### Community 98 - "live.js"
Cohesion: 0.33
Nodes (4): bindings(), reload(), roots(), within()

### Community 100 - "Slugify"
Cohesion: 0.11
Nodes (22): ItemData, TextData, Slugify(), AddFeat(), builderVariant(), compendiumWeapon(), TestCompendiumWeapon(), textMarkdown() (+14 more)

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.06
Nodes (52): eventually(), testEnv, phoneGet(), phoneUpload(), TestAtHomeNoteRules(), TestBringBack(), TestHandoffExpiresAndReplaces(), TestHandoffNoNetwork() (+44 more)

### Community 103 - "net.IP"
Cohesion: 0.27
Nodes (5): LANAddresses(), PreferDefaultRoute(), preferFirst(), TestPreferFirst(), handoffIPs()

### Community 104 - ".data"
Cohesion: 0.10
Nodes (26): ftMonster, ftSpellcasting, habitatsFrom(), FiveToolsImages(), ftCell(), ftFeatIncrease(), ftTable(), TestFiveToolsCell() (+18 more)

### Community 105 - "NewClient"
Cohesion: 0.20
Nodes (21): New(), NewClient(), drain(), TestApprovedSurvivesDisconnect(), TestCatchUp(), TestCloseSessionAndCharacter(), TestCompendiumReachesEveryCampaign(), TestDeviceAnnouncements() (+13 more)

### Community 107 - "ftBook"
Cohesion: 0.17
Nodes (17): ftBook, each(), ftBaseKey(), ftCastingTime(), ftMergeAbility(), ftOverwrite(), ftParts(), ftPrerequisite() (+9 more)

### Community 108 - "notes.js"
Cohesion: 0.09
Nodes (9): ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, json(), links(), randomID(), sync() (+1 more)

### Community 111 - "errBodyWriter"
Cohesion: 0.43
Nodes (3): errorText(), TestErrorText(), errBodyWriter

### Community 112 - "Input"
Cohesion: 0.04
Nodes (88): ImageCategory, Description(), Field(), Label(), Input(), Content(), Group(), initialValue() (+80 more)

### Community 114 - "popover_templ.go"
Cohesion: 0.10
Nodes (30): Content(), Description(), Header(), Popover(), state(), Title(), Trigger(), triggerID() (+22 more)

### Community 115 - ".source"
Cohesion: 0.06
Nodes (32): TestFetchFiveToolsPage(), FetchPage(), ParsePageURL(), TestParsePageURL(), UpsertCompendiumEntryParams, Gotchas, internal/web, Tests (+24 more)

### Community 116 - "ParseEffects"
Cohesion: 0.13
Nodes (11): LevelUpChoice, TestArmorGrants(), armorCondition(), columnInts(), ParseEffects(), parseProfs(), TestParseEffects(), TestParseProfs() (+3 more)

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - "NewUserError"
Cohesion: 0.05
Nodes (30): Combatant, Encounter, RevertSheet(), TestRevertSheet(), EncounterStatus, combatantRow(), uniqueName(), FormInt() (+22 more)

### Community 119 - "compendiumSummary"
Cohesion: 0.28
Nodes (6): hrefQuery(), TestCompendiumSummary(), TestFacetOptsKeepStalePick(), TestKindOptionsAll(), compendiumSummary(), facetOption

### Community 123 - "Hub"
Cohesion: 0.16
Nodes (4): ClientInfo, goneDevice, Hub, isDevice()

### Community 124 - "Button"
Cohesion: 0.05
Nodes (104): What to check, ListEntryCopiesRow, ListMonstersByNameRow, Habitat, Field, UI conventions, Button(), Checkbox() (+96 more)

### Community 125 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.25
Nodes (7): heroInitiative(), lastID(), refusal(), npc, seeder, seedError, brokenWriter

### Community 127 - "task"
Cohesion: 0.22
Nodes (11): cmds, desc, env, cmds, desc, env, task, APP (+3 more)

### Community 130 - "Before/after pairs"
Cohesion: 0.33
Nodes (5): After, Before/after pairs, Rules, Taking a pair: one script, The "before" instance (once per batch)

### Community 131 - "env"
Cohesion: 0.26
Nodes (15): BIN, DATA_DIR, MARKERS, MODE, NOREBUILD, PORT, PREPARE, RESTART_ARGS (+7 more)

### Community 132 - "jsconfig.json"
Cohesion: 0.33
Nodes (5): compilerOptions, module, target, exclude, include

### Community 133 - "open5e.go"
Cohesion: 0.12
Nodes (19): fixture, fixtures, normalizer, o5eProperty, TestOpen5eHabitats(), TestOpen5eMastery(), TestUnflattenTable(), actionRank() (+11 more)

### Community 135 - "TakeHomeFile"
Cohesion: 0.04
Nodes (47): Character, CharacterFile, TakeHomeFile, readLimited(), Userf(), parseCharacterFile(), checkFileContent(), checkFileSources() (+39 more)

### Community 136 - "cert.go"
Cohesion: 0.29
Nodes (9): Fingerprint(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname(), TestKeyFileIsPrivate(), TestLoadOrCreateCert() (+1 more)

### Community 139 - "tabs_templ.go"
Cohesion: 0.12
Nodes (34): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+26 more)

### Community 140 - ".Entry"
Cohesion: 0.10
Nodes (26): MonsterAction, addEntry(), setStat(), MonsterData, TestTokensReadAsLabels(), HomebrewInput, HomebrewInputFor(), InputForEntry() (+18 more)

### Community 141 - "Note"
Cohesion: 0.12
Nodes (9): Note, NoteKind, note, CreateNoteAtParams, CreateNoteParams, ListReadableNotesParams, RenameNoteParams, noteForm (+1 more)

### Community 142 - "CompendiumKind"
Cohesion: 0.05
Nodes (25): dataFor(), ListHomebrewByOwnerRow, ListHomebrewRow, CompendiumKind, CountSharedByKindParams, CountSharedByKindRow, FindCampaignHomebrewByHashParams, GetCompendiumEntryByNameParams (+17 more)

### Community 143 - "run.sh"
Cohesion: 0.49
Nodes (9): alive(), claim(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged() (+1 more)

### Community 145 - "cert.go"
Cohesion: 0.15
Nodes (4): generate(), serveSplit(), TestSplitTLS(), TestSplitTLSSilentConn()

### Community 147 - "toast_templ.go"
Cohesion: 0.17
Nodes (8): Toast(), Toaster(), toastIcon(), toastListItem(), Toast(), Props, ToasterProps, Type

### Community 148 - "main"
Cohesion: 0.14
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 150 - "ftNamed"
Cohesion: 0.15
Nodes (15): ftClass, ftCopyRef, ftDistance, ftEntry, ftFeat, ftNamed, ftRace, ftSpell (+7 more)

### Community 157 - "App"
Cohesion: 0.20
Nodes (5): App, saveSettings(), appState, fiveToolsJob, settings

### Community 165 - "Item"
Cohesion: 0.23
Nodes (7): findItem(), parseArmor(), parseWeapon(), SaveWeapon(), TestGearCommands(), ensureItem(), Item

### Community 175 - "ImagePage"
Cohesion: 0.09
Nodes (32): ListEntityFieldBacklinksRow, ListBacklinksRow, Entity, Look, attrString(), generateSVG(), getIconContent(), Props (+24 more)

### Community 176 - "reqLog"
Cohesion: 0.16
Nodes (7): TestKeepsBodyNewCharacter(), TestKeepsBodyBringBack(), keepsBody(), sentText(), TestSentText(), reqEntry, reqLog

### Community 177 - "github.com/gin-gonic/gin.HandlerFunc"
Cohesion: 0.16
Nodes (5): IsLoopback(), TestIsLoopback(), RequireAdmin(), sameOriginOnly(), useValidateTag()

### Community 178 - "Browser check"
Cohesion: 0.33
Nodes (5): Browser check, Roles, Saved states, The test instance, You are alone

### Community 179 - "dev:changed"
Cohesion: 0.40
Nodes (5): cmds, method, sources, exclude, dev:changed

### Community 180 - "release.sh"
Cohesion: 0.83
Nodes (3): die(), newer(), release.sh script

### Community 181 - "fmt"
Cohesion: 0.50
Nodes (4): cmds, desc, silent, fmt

### Community 182 - "systemd-units.sh"
Cohesion: 0.83
Nodes (3): die(), render(), systemd-units.sh script

### Community 184 - "Book"
Cohesion: 0.13
Nodes (21): rawBook, bookGroup(), fetchBooks(), FiveTools2024Set(), FiveToolsBooks(), Book, ImportedFiveTools(), normalizeBooks() (+13 more)

### Community 185 - "CoreTraits"
Cohesion: 0.19
Nodes (10): EquipmentItem, CoreTraits(), EquipmentOptions(), EquipmentOption, TestCoreTraits(), TestEquipmentOptions(), TestFiveToolsClasses(), applyEquipment() (+2 more)

### Community 187 - "deathFix"
Cohesion: 0.29
Nodes (7): DeathSaves, deathFix(), effectFix, TestDeathClearsConditions(), TestQuickFormCritAtZeroHP(), TestTrackerCritAtZeroHP(), TestTrackerRefusesWhileDead()

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 189 - "DownloadOpen5e"
Cohesion: 0.17
Nodes (9): fetchJSON(), replaceDir(), DownloadOpen5e(), open5eFiles(), TestDownloadOpen5eUnknownDoc(), fetch(), fiveToolsKey(), TestNetErrMsg() (+1 more)

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 192 - "ImportView"
Cohesion: 0.19
Nodes (8): reviewForm(), importFiles(), TestCSVImportsEvictDeletesFiles(), TestCSVImportsPersist(), TestCSVImportsSetCell(), ImportPending, csvImport, csvImports

### Community 193 - ".deleteUnused"
Cohesion: 0.23
Nodes (5): ListAttachmentFilesRow, attachmentRefs(), fresh(), inCampaign(), FileUse

### Community 194 - "dev:generate"
Cohesion: 0.29
Nodes (7): cmd, if, cmds, generates, internal, sources, dev:generate

### Community 195 - "lint"
Cohesion: 0.50
Nodes (4): cmds, desc, silent, lint

### Community 197 - "update_test.go"
Cohesion: 0.22
Nodes (13): openBrowser(), TestUpdateHandsOverToMain(), normalize(), TestNormalize(), commitAll(), git(), newCheckout(), readFile() (+5 more)

### Community 198 - "use_collapsible_panel.js"
Cohesion: 0.53
Nodes (8): close(), getAnimationType(), getDimensions(), measureWithoutLayoutStyles(), mount(), open(), setDimensions(), statusOf()

### Community 199 - "alert_templ.go"
Cohesion: 0.09
Nodes (22): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+14 more)

### Community 200 - "tasks"
Cohesion: 0.08
Nodes (24): cmds, cmds, desc, cmds, desc, cmds, internal, cmds (+16 more)

### Community 201 - "Campaign"
Cohesion: 0.20
Nodes (7): Campaign(), CharacterFileName(), fileSlug(), NewCharacterFile(), writeFile(), TestCampaignExcludesOwnerBlocks(), TestCampaignSkipsMissingAttachment()

### Community 203 - "seed"
Cohesion: 0.67
Nodes (3): cmds, desc, seed

### Community 204 - ".pick"
Cohesion: 0.27
Nodes (9): newDisplayFixture(), TestDisplayFollowsImage(), TestDisplayLiveState(), TestDisplayPick(), TestDisplayPublic(), loadSettings(), TestSettingsFile(), DisplayURL() (+1 more)

### Community 205 - "run:before"
Cohesion: 0.67
Nodes (3): cmds, desc, run:before

### Community 206 - "collapsible.js"
Cohesion: 0.52
Nodes (6): apply(), isTrigger(), panelFor(), setOpen(), toggle(), triggerOf()

### Community 209 - "dev:migrations"
Cohesion: 0.50
Nodes (4): cmds, method, sources, dev:migrations

### Community 211 - ".renderCompendium"
Cohesion: 0.20
Nodes (5): CountCompendiumRow, browsePageSize(), TestBrowsePageSize(), ImportNotice, CopyKey()

### Community 212 - "rosterCard"
Cohesion: 0.32
Nodes (9): deviceRow(), rosterCard(), devicesWhere(), Roster, agoTime(), deviceLabel(), rosterHP(), Device (+1 more)

### Community 213 - "CustomMod"
Cohesion: 0.11
Nodes (20): FeatureEffects, findMod(), newMod(), parseFeatureSet(), parseMod(), parseUses(), SaveFeature(), UsesLabel() (+12 more)

### Community 215 - "Topic"
Cohesion: 0.22
Nodes (5): heldTopics, event, Topic, noteTopics(), parseLiveKey()

### Community 216 - "Pending"
Cohesion: 0.24
Nodes (4): PendingState, randomID(), Pending, PendingKind

### Community 217 - "ftItemData"
Cohesion: 0.24
Nodes (9): ArmorData, ftItem, o5eArmor, ftArmor(), ftBonus(), ftItemData(), TestFiveToolsItemMastery(), armorData() (+1 more)

### Community 218 - "sourcesEnv"
Cohesion: 0.28
Nodes (7): testEnv, sourcesEnv(), TestCampaignSourcePicks(), TestCampaignSourcesSet(), TestCompendiumAddresses(), TestSourceOverlap(), TestSubclassPickBySlug()

### Community 220 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 222 - "KindFacets"
Cohesion: 0.32
Nodes (3): FacetDefs(), Picks, KindFacets()

### Community 223 - "BuilderPickItems"
Cohesion: 0.43
Nodes (3): BuilderPickItems(), pickURL(), BuilderPick

### Community 224 - ".facetLineOf"
Cohesion: 0.33
Nodes (4): TestFacetGroupsClear(), TestFacetGroupsNoClearWhenNothingPicked(), facetGroup, facetLine

### Community 225 - "facetKinds"
Cohesion: 0.40
Nodes (6): renderFragment(), TestCompendiumBrowseHasShell(), TestCompendiumSearchSlots(), facetBodyID(), facetKinds(), facetPickedID()

### Community 226 - "Character"
Cohesion: 0.03
Nodes (101): ftModOp, HomeManifest, TakeHomeBaseCharacter, TakeHomeCampaign, TakeHomeFallback, TakeHomeLevelUp, TakeHomeManifest, ListCharacterImagesRow (+93 more)

### Community 232 - "run:player"
Cohesion: 0.67
Nodes (3): cmds, desc, run:player

### Community 233 - "run:test"
Cohesion: 0.67
Nodes (3): cmds, desc, run:test

### Community 234 - "setup"
Cohesion: 0.67
Nodes (3): cmds, desc, setup

### Community 244 - ".facetOpts"
Cohesion: 0.16
Nodes (18): facetCond, FacetMatch, Facet, CountFacetValuesRow, testFacet(), TestFacetDomainsHaveColors(), TestFacetOptions(), TestFacetTallyWords() (+10 more)

## Knowledge Gaps
- **46 isolated node(s):** `npx`, `@playwright/mcp`, `DATA_DIR`, `gm-session-manager`, `testEnv` (+41 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 625 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **68 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Path()` connect `newTestEnv` to `compendium_templ.go`, `combobox_templ.go`, `SheetView`, `TakeHomeFile`, `database/sql.NullInt64`, `tabs_templ.go`, `Store`, `perm.go`, `WizardView`, `github.com/a-h/templ.Attributes`, `CombatantView`, `TestBringBackAccept`, `NullID`, `takehome_test.go`, `CampaignSources`, `Input`, `Spell`, `ImagePage`, `testing.T`, `deathFix`, `.reports`, `ImportView`, `.deleteUnused`, `report`, `github.com/gin-gonic/gin.Context`, `NullID`, `alert_templ.go`, `Campaign`, `.pick`, `ParseWiki`, `rosterCard`, `Attachment`, `Badge`, `Player`, `sourcesEnv`, `BuilderPickItems`, `newPlayerEnv`, `Input`, `popover_templ.go`, `.source`, `NewUserError`, `Button`, `net/http/httptest.ResponseRecorder`?**
  _High betweenness centrality (0.064) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _46 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.14340898116851764 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `newTestEnv`, `.source`, `Command`, `notes.js`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `combobox_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.08220211161387632 - nodes in this community are weakly interconnected._
- **Why does `routePath()` connect `notes.js` to `testing.T`, `notes.js`, `BlockEditor`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._