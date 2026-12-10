# Graph Report - gm-session-manager  (2026-12-10)

## Corpus Check
- 476 files · ~828,807 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 68 file(s) not represented in the graph (top: .templ 54, (none) 4, .css 4)

## Summary
- 6210 nodes · 33003 edges · 225 communities (157 shown, 68 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 2356 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `b40ba1e2`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- ImportView
- context.Context
- ParseSheet
- createProvider
- Client
- SheetView
- combobox.js
- database/sql.NullInt64
- ftPrerequisite
- encoding/json.RawMessage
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
- Input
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
- booksUsed
- ParseAidedd
- tooltip.js
- CampaignSources
- Input
- Queries
- Sheet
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
- Store
- buildReview
- radiogroup.js
- run
- .reports
- parseHP
- sqlc Config
- github.com/gin-gonic/gin.Context
- report
- Claude Settings
- Command
- use_transition_status.js
- playwright
- LinkTarget
- writer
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
- Store
- Lint and Release Rules
- io.Reader
- Button
- useTypeahead
- Player
- Validator Rule
- Go Module
- fields.js
- live.js
- internal_backdrop.js
- Sum
- mounted
- newPlayerEnv
- net.IP
- starterEnv
- .resolvePick
- pause_windows.go
- ftBook
- notes.js
- BlockEditor
- errBodyWriter
- Input
- config.go
- popover_templ.go
- TestSourceSwitchKeepsEdits
- normalize_test.go
- vars
- NewUserError
- compendiumSummary
- .feedbackDir
- Layout
- parseMastery
- task
- Before/after pairs
- env
- jsconfig.json
- open5e.go
- ASIError
- Queries
- cert.go
- IMPORT_LINK_ROW
- IMPORT_LINK_FIELD
- tabs_templ.go
- .Entry
- names
- CompendiumKind
- run.sh
- MAX_SUB_BLOCKS
- serveSplit
- .MaxUses
- main
- buildMigratedDB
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
- Path
- ListSharedWithRow
- Browser check
- dev:changed
- release.sh
- fmt
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- Book
- IMPORT_CAT_SOURCE
- deathFix
- dev:build
- build.sh
- before
- ImportView
- dev:generate
- lint
- experiments
- update_test.go
- use_collapsible_panel.js
- HomeFileReview
- tasks
- lint.sh
- seed
- run:before
- collapsible.js
- IMPORT_CAT_TARGET
- fmt.sh
- dev:migrations
- gofiles.sh
- .renderCompendium
- parseMod
- db/CLAUDE.md
- looseString
- IMPORT_STATUS_SHARED
- KindFacets
- Character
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
2. `newTestEnv()` - 225 edges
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
- `Gotchas` --references--> `TestPagesRender()`  [INFERRED]
  internal/web/CLAUDE.md → internal/web/pages_test.go
- `graphify skill trigger` --semantically_similar_to--> `graphify Usage Rules`  [INFERRED] [semantically similar]
  .claude/CLAUDE.md → CLAUDE.md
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

## Communities (225 total, 68 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.14
Nodes (66): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+58 more)

### Community 1 - "ImportView"
Cohesion: 0.17
Nodes (15): ImageCategory, categoryRow(), columnOverview(), ImportCategoriesPart(), importCategoryList(), importFilterBar(), ImportReview(), importStep() (+7 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (94): keepAwake(), ListImageCharactersRow, ListImageEntitiesRow, LevelUp, SearchReadableBlocksRow, CreateCombatantParams, EntityKind, heldCollected() (+86 more)

### Community 3 - "ParseSheet"
Cohesion: 0.06
Nodes (58): Import(), ParseSheet(), homeTableSheet(), joinHabitats(), TestCompendiumHabitatFilter(), TestEntryBackKeepsFilters(), TestHabitatCopies(), TestHabitatsMatchSchema() (+50 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "Client"
Cohesion: 0.04
Nodes (48): heldTopics, ClientInfo, countingHandler, event, fakeHandler, goneDevice, Handler, message (+40 more)

### Community 6 - "SheetView"
Cohesion: 0.04
Nodes (138): UsesLabel(), Coins, Slot, Signed(), Button(), Variant, Card(), Content() (+130 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "database/sql.NullInt64"
Cohesion: 0.02
Nodes (65): GetImageRow, ListImagesRow, Attachment, Note, NoteBlock, ListHomeCharactersRow, ImageVersion(), nullID() (+57 more)

### Community 9 - "ftPrerequisite"
Cohesion: 0.11
Nodes (17): ArmorData, ftClassFeature, ftClassRefs, ftItem, o5eArmor, ftArmor(), ftBonus(), ftCode() (+9 more)

### Community 10 - "encoding/json.RawMessage"
Cohesion: 0.06
Nodes (44): ftClass, ftCopyRef, ftEntry, ftFeat, ftModOp, ftMonster, ftNamed, ftRace (+36 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "Store"
Cohesion: 0.11
Nodes (29): copySource(), importOnce(), newStore(), TestHomebrew(), TestImportIsIdempotent(), TestImportRefusesHomebrewKey(), TestMonsterImageBinding(), TestNormalizedShapes() (+21 more)

### Community 13 - "Sheet"
Cohesion: 0.12
Nodes (10): Part, TestModifier(), magicParts(), TestDualWield(), damageLabel(), Weapon, Modifier(), ProficiencyAt() (+2 more)

### Community 14 - "CountEntriesBySourceRow"
Cohesion: 0.12
Nodes (18): CountEntriesBySourceRow, CountSharedBySourceRow, CompendiumSource, lostDot(), sourceCountLink(), emptySourceKeys(), entryCountClass(), entryCountText() (+10 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "perm.go"
Cohesion: 0.04
Nodes (64): ListCharacterNamesRow, GetBlockRow, Visibility, internal/perm, NewLook(), VisibleEntity(), VisibleLooks(), BlockVisibilities() (+56 more)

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
Cohesion: 0.12
Nodes (20): ListHomebrewLinksRow, TestFacetGroupsNoClearWhenNothingPicked(), TestHrefKeepsPicksOfSelectedKinds(), CompendiumBrowse(), compendiumClear(), compendiumFilterCount(), compendiumQState(), CompendiumResults() (+12 more)

### Community 21 - "Merge"
Cohesion: 0.21
Nodes (15): sheetMap, addedRemoved(), describe(), diffNames(), finish(), GroupDiff, itemNames(), Merge() (+7 more)

### Community 22 - "notes.js"
Cohesion: 0.14
Nodes (21): nodeActions(), openWeb(), closeMenu(), imagesIn(), imageSrc(), isGM(), isImage(), KEEP_IMAGES (+13 more)

### Community 23 - "Input"
Cohesion: 0.06
Nodes (72): Props, What to check, SpellColumn(), UI conventions, Checkbox(), initialChecked(), Input(), Input() (+64 more)

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (202): Props, Props, Variant, Props, Size, ActionProps, ContentProps, DescriptionProps (+194 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "handoff"
Cohesion: 0.23
Nodes (3): closeServers(), removeFile(), handoff

### Community 28 - "CombatantView"
Cohesion: 0.09
Nodes (41): Defenses, beingBadge(), combatantChip(), combatantName(), combatantRow(), conditionDialog(), conditionList(), downBadge() (+33 more)

### Community 29 - "TestBringBackAccept"
Cohesion: 0.13
Nodes (24): TakeHome, testEnv, mentionDoc(), newExtrasEnv(), TestBringBackAcceptExtras(), TestBringBackAcceptFiles(), TestBringBackStaleExtras(), TestNewCharacterFromGM() (+16 more)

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
Cohesion: 0.10
Nodes (38): TestMonsterAtZeroHPUnaffected(), acBonusForm(), effectFix, newEffectFix(), notes(), TestAllyEffects(), TestConcentrationCascade(), TestEffectModRows() (+30 more)

### Community 34 - "takehome_test.go"
Cohesion: 0.15
Nodes (28): readLimited(), ReadTakeHome(), effectsTakeHome(), plainTakeHome(), rewriteZip(), sampleBringBack(), sampleFallback(), sampleNewCharacter() (+20 more)

### Community 35 - "command.js"
Cohesion: 0.18
Nodes (24): activateItem(), commandScore(), commandScoreInner(), filterItems(), findNextSibling(), findPreviousSibling(), formatInput(), getSelectedItem() (+16 more)

### Community 36 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 37 - "booksUsed"
Cohesion: 0.14
Nodes (8): parseFeature(), parseFeatureSet(), parseUses(), Pin, sameSlug(), booksUsed(), TestBooksUsed(), BookUse

### Community 38 - "ParseAidedd"
Cohesion: 0.20
Nodes (19): abilityMod(), ParseAidedd(), statLabel(), textLines(), firstInt(), TestParseAidedd(), ParsePlainPage(), attr() (+11 more)

### Community 39 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 40 - "CampaignSources"
Cohesion: 0.09
Nodes (26): campaignSourceRow(), CampaignSources(), CampaignSourcesLive(), sourceGroupButton(), CampaignSourcesView, sourceRowTitle(), CampaignOverview(), CampaignRoster() (+18 more)

### Community 41 - "Input"
Cohesion: 0.06
Nodes (64): ActionProps, DescriptionProps, Props, TitleProps, Variant, ContentProps, ctxKey, ctxState (+56 more)

### Community 42 - "Queries"
Cohesion: 0.04
Nodes (63): EquipmentItem, featureSwitch, LevelUpChoice, EquipmentOption, Decode(), ItemData, FiveToolsImages(), bindFiveToolsImages() (+55 more)

### Community 43 - "Sheet"
Cohesion: 0.03
Nodes (107): FeatureEffects, internal/compendium, Cantrips(), CoreTraits(), EquipmentOptions(), firstTable(), LevelSpells(), OptionPrerequisite() (+99 more)

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.13
Nodes (11): IsLoopback(), TestIsLoopback(), CanAddSources(), TestCanAddSources(), NotFoundIsNil(), parseLiveKey(), sameOriginOnly(), liveKey (+3 more)

### Community 46 - "mirror"
Cohesion: 0.36
Nodes (4): bookWriter, mirror, downloadBook(), filterDoc()

### Community 47 - "vendorjs/main.go"
Cohesion: 0.11
Nodes (30): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+22 more)

### Community 48 - "connListener"
Cohesion: 0.25
Nodes (5): newConnListener(), route(), SplitTLS(), connListener, peekedConn

### Community 49 - "newTestEnv"
Cohesion: 0.02
Nodes (119): ParsePageURL(), TestParsePageURL(), ParseFields(), testEnv, activeFight(), TestCombatantNamesFollowSource(), TestConditionExpiresOnTurn(), TestDeleteActiveCombatant() (+111 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (191): TestNamesMatchGo(), Defense, constantTimeEqual(), credentialsMatch(), TestCredentialsMatch(), TestDecode(), TestCoreTraits(), TestSkillChoice() (+183 more)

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
Cohesion: 0.10
Nodes (30): block, ClassFeature, ClassData, dnd5eFeatures(), TestFiveToolsCoreTraitsShapes(), withCoreTraits(), pageSource(), PageSourceKey() (+22 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseArmorTraining"
Cohesion: 0.13
Nodes (12): ftProfTexts(), ftSkillNames(), armorGrants(), ArmorKindNamed(), armorKinds(), armorOnly(), armorSourceKey(), ArmorTrainingText() (+4 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - "Store"
Cohesion: 0.06
Nodes (39): fixture, tokens, Site, TestTokens(), Manager, NewPlayerManager(), hashToken(), newToken() (+31 more)

### Community 59 - "buildReview"
Cohesion: 0.12
Nodes (24): buildReview(), categoryKey(), cell(), columnOverview(), guessMapping(), headerScore(), httpHost(), importCategories() (+16 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "run"
Cohesion: 0.15
Nodes (12): loopbackHostOnly(), main(), parseFlags(), run(), TestLoopbackHostOnly(), TestParseFlags(), serve(), bookFolder() (+4 more)

### Community 62 - ".reports"
Cohesion: 0.22
Nodes (16): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+8 more)

### Community 63 - "parseHP"
Cohesion: 0.21
Nodes (9): Amount, userText, CritDamage(), Damage(), parseDamage(), parseHP(), parseRevive(), Set() (+1 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "github.com/gin-gonic/gin.Context"
Cohesion: 0.02
Nodes (63): HomebrewOwner, isCleared(), TestMiddlewareIdentity(), TestPlayerManager(), Identity, FromContext(), HomebrewInput, InputForEntry() (+55 more)

### Community 66 - "report"
Cohesion: 0.17
Nodes (12): folderName(), mdCell(), oneLine(), parseConsole(), saveScreenshot(), slugify(), TestFolderName(), TestMarkdownCell() (+4 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "Command"
Cohesion: 0.10
Nodes (37): CondOpKind, Effects, parseProf(), parseProfSet(), parseSet(), parseSpell(), setIn(), parseCoin() (+29 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - "LinkTarget"
Cohesion: 0.22
Nodes (11): linkTarget, linkTargets(), targetColumns(), LinkTarget, saveFieldLinks(), linkTarget(), docLinks(), linkInCampaign() (+3 more)

### Community 72 - "writer"
Cohesion: 0.27
Nodes (9): Links, pmMark, pmNode, writer, TestMarkdown(), applyMarks(), escape(), Markdown() (+1 more)

### Community 73 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 74 - "DownloadFiveTools"
Cohesion: 0.10
Nodes (28): readBook(), TestFiveToolsCopyTargets(), TestImportFiveToolsBook(), DownloadFiveTools(), fetchJSON(), RemoveFiveTools(), replaceDir(), readDoc() (+20 more)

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
Cohesion: 0.30
Nodes (8): CompendiumRefs(), ParseWiki(), ReplaceCompendiumLinks(), TestParseWiki(), TestReplaceCompendiumLinks(), WikiLinks(), WikiLink, WikiPart

### Community 81 - "useFocus"
Cohesion: 0.43
Nodes (6): isInsideEnabledTrigger(), matchesFocusVisible(), useFocus(), onBlur(), onFocus(), resetBlockedFocus()

### Community 82 - "mark_others.js"
Cohesion: 0.52
Nodes (6): applyAttributeToOthers(), buildKeepSet(), collectOutsideElements(), correctElements(), markOthers(), unwrapHost()

### Community 83 - "Store"
Cohesion: 0.07
Nodes (36): main(), run(), migration, newFixture(), TestLoginAdminRefusedWithoutCredentials(), TestOnlyHashIsStored(), TestRequireAdmin(), TestResolveDeletedCharacter() (+28 more)

### Community 85 - "io.Reader"
Cohesion: 0.17
Nodes (6): csvSource(), parseCSV(), TestGuessMapping(), saveSniffed(), capReader, hookReader

### Community 86 - "Button"
Cohesion: 0.05
Nodes (72): ListEntryCopiesRow, ListMonstersByNameRow, SearchCompendiumRow, Habitat, Empty(), CompendiumPath(), ctxCampaign(), EntryHref() (+64 more)

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.07
Nodes (42): Player(), TestCanRemoveCondition(), BenchmarkCompendiumFacets(), BenchmarkCompendiumList(), BenchmarkEncounterState(), BenchmarkImportReview(), BenchmarkSheetState(), Gotchas (+34 more)

### Community 96 - "fields.js"
Cohesion: 0.18
Nodes (14): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+6 more)

### Community 98 - "live.js"
Cohesion: 0.33
Nodes (4): bindings(), reload(), roots(), within()

### Community 100 - "Sum"
Cohesion: 0.20
Nodes (6): Skill, TestCustomMods(), skillByKey(), Sum(), TestUpgradeSheet(), TestWithEffects()

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.05
Nodes (58): heroInitiative(), lastID(), refusal(), ListHomeStartersRow, eventually(), testEnv, phoneGet(), phoneUpload() (+50 more)

### Community 103 - "net.IP"
Cohesion: 0.27
Nodes (5): LANAddresses(), PreferDefaultRoute(), preferFirst(), TestPreferFirst(), handoffIPs()

### Community 104 - "starterEnv"
Cohesion: 0.30
Nodes (10): testEnv, pickerTicks(), serveStarterSets(), starterEnv(), TestImportsTickFromCampaignOnly(), TestPartialDownloadTicks(), TestPickerKeepsJobTicks(), TestSourcesCardStarterSets() (+2 more)

### Community 105 - ".resolvePick"
Cohesion: 0.29
Nodes (3): DisplaySrc(), displayFile, displayPick

### Community 107 - "ftBook"
Cohesion: 0.11
Nodes (33): ftBook, ftDistance, each(), ftAmount(), ftBaseKey(), ftCastingTime(), ftCell(), ftDuration() (+25 more)

### Community 108 - "notes.js"
Cohesion: 0.11
Nodes (8): ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, json(), links(), randomID(), sync()

### Community 111 - "errBodyWriter"
Cohesion: 0.43
Nodes (3): errorText(), TestErrorText(), errBodyWriter

### Community 112 - "Input"
Cohesion: 0.05
Nodes (75): Uses, Description(), Field(), Group(), Label(), Content(), Group(), initialValue() (+67 more)

### Community 113 - "config.go"
Cohesion: 0.22
Nodes (12): Config, lookupFunc, describe(), fromLookup(), Load(), newValidator(), Player(), lookupMap() (+4 more)

### Community 114 - "popover_templ.go"
Cohesion: 0.19
Nodes (12): Description(), state(), triggerID(), Align, ContentProps, ctxKey, ctxState, DescriptionProps (+4 more)

### Community 115 - "TestSourceSwitchKeepsEdits"
Cohesion: 0.33
Nodes (6): UpsertCompendiumEntryParams, classCopy(), testEnv, TestRunCommandUsesCurrentSheet(), TestSourceCommandPermissions(), TestSourceSwitchKeepsEdits()

### Community 116 - "normalize_test.go"
Cohesion: 0.33
Nodes (3): openBrowser(), normalize(), TestNormalize()

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - "NewUserError"
Cohesion: 0.03
Nodes (62): Combatant, Condition, Encounter, CreateConditionParams, ListCombatantsRow, EffectMods(), TestValidateEffectMods(), ValidateEffectMods() (+54 more)

### Community 119 - "compendiumSummary"
Cohesion: 0.23
Nodes (8): hrefQuery(), TestCompendiumSummary(), TestFacetGroupsClear(), TestFacetOptsKeepStalePick(), TestKindOptionsAll(), compendiumSummary(), facetGroup, facetOption

### Community 123 - ".feedbackDir"
Cohesion: 0.29
Nodes (3): firstLine(), mdLinkText(), unreadReport

### Community 124 - "Layout"
Cohesion: 0.05
Nodes (95): Badge(), Content(), Description(), Empty(), Header(), Media(), Title(), Scripts() (+87 more)

### Community 125 - "parseMastery"
Cohesion: 0.40
Nodes (4): parseMastery(), TestWeaponKind(), WeaponKind(), TestMastersWithBase()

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
Cohesion: 0.10
Nodes (30): Entry, fixture, fixtures, normalizer, o5eProperty, Source, sourceFormat, TestOpen5eHabitats() (+22 more)

### Community 135 - "Queries"
Cohesion: 0.03
Nodes (100): HomeManifest, TakeHomeCampaign, TakeHomeFallback, TakeHomeLevelUp, TakeHomeManifest, Character, GetNewCharacterByTokenRow, Campaign() (+92 more)

### Community 136 - "cert.go"
Cohesion: 0.16
Nodes (9): Fingerprint(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname(), TestKeyFileIsPrivate(), TestLoadOrCreateCert() (+1 more)

### Community 139 - "tabs_templ.go"
Cohesion: 0.08
Nodes (46): Title(), Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses() (+38 more)

### Community 140 - ".Entry"
Cohesion: 0.11
Nodes (21): MonsterAction, addEntry(), setStat(), MonsterData, ValidKind(), HomebrewInputFor(), abilityKey(), actionsText() (+13 more)

### Community 141 - "names"
Cohesion: 0.33
Nodes (6): ftRaceAbility(), SwitchFeature, SwitchPlan, names(), TestPlanSourceSwitch(), SourcePreviewView

### Community 142 - "CompendiumKind"
Cohesion: 0.05
Nodes (27): dataFor(), ListHomebrewByOwnerRow, ListHomebrewRow, CompendiumKind, CountSharedByKindParams, CountSharedByKindRow, FindCampaignHomebrewByHashParams, GetCompendiumEntryByNameParams (+19 more)

### Community 143 - "run.sh"
Cohesion: 0.49
Nodes (9): alive(), claim(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged() (+1 more)

### Community 145 - "serveSplit"
Cohesion: 0.40
Nodes (4): generate(), serveSplit(), TestSplitTLS(), TestSplitTLSSilentConn()

### Community 148 - "main"
Cohesion: 0.14
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 150 - "buildMigratedDB"
Cohesion: 0.50
Nodes (3): TestMain(), buildMigratedDB(), TestMain()

### Community 157 - "App"
Cohesion: 0.07
Nodes (22): indexAbilityName(), SpellMods(), checkMods(), modPairs(), TestSpellMods(), TestSpellModsSlot(), newDisplayFixture(), TestDisplayFollowsImage() (+14 more)

### Community 165 - "Item"
Cohesion: 0.24
Nodes (7): findItem(), parseArmor(), parseWeapon(), SaveWeapon(), TestGearCommands(), ensureItem(), Item

### Community 175 - "Path"
Cohesion: 0.04
Nodes (62): ListEntityFieldBacklinksRow, ListBacklinksRow, Entity, Field, Fields, Look, Path(), TestDisplayPublic() (+54 more)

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
Cohesion: 0.15
Nodes (21): rawBook, bookGroup(), fetchBooks(), FiveTools2024Set(), FiveToolsBooks(), Book, ImportedFiveTools(), normalizeBooks() (+13 more)

### Community 187 - "deathFix"
Cohesion: 0.29
Nodes (7): DeathSaves, deathFix(), effectFix, TestDeathClearsConditions(), TestQuickFormCritAtZeroHP(), TestTrackerCritAtZeroHP(), TestTrackerRefusesWhileDead()

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 192 - "ImportView"
Cohesion: 0.25
Nodes (7): importFiles(), TestCSVImportsEvictDeletesFiles(), TestCSVImportsPersist(), TestCSVImportsSetCell(), ImportPending, csvImport, csvImports

### Community 194 - "dev:generate"
Cohesion: 0.29
Nodes (7): cmd, if, cmds, generates, internal, sources, dev:generate

### Community 195 - "lint"
Cohesion: 0.50
Nodes (4): cmds, desc, silent, lint

### Community 197 - "update_test.go"
Cohesion: 0.44
Nodes (10): TestUpdateHandsOverToMain(), commitAll(), git(), newCheckout(), readFile(), requireTools(), TestUpdateTagsAndRollsBack(), updateCmd() (+2 more)

### Community 198 - "use_collapsible_panel.js"
Cohesion: 0.53
Nodes (8): close(), getAnimationType(), getDimensions(), measureWithoutLayoutStyles(), mount(), open(), setDimensions(), statusOf()

### Community 199 - "HomeFileReview"
Cohesion: 0.10
Nodes (22): attrString(), generateSVG(), getIconContent(), Props, Icon(), initialValue(), Item(), RadioGroup() (+14 more)

### Community 200 - "tasks"
Cohesion: 0.08
Nodes (24): cmds, cmds, desc, cmds, desc, cmds, internal, cmds (+16 more)

### Community 203 - "seed"
Cohesion: 0.67
Nodes (3): cmds, desc, seed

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
Cohesion: 0.24
Nodes (6): CountCompendiumRow, browsePageSize(), TestBrowsePageSize(), CompendiumURL(), ImportNotice, CopyKey()

### Community 213 - "parseMod"
Cohesion: 0.50
Nodes (4): findMod(), newMod(), parseMod(), IsModTarget()

### Community 220 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 222 - "KindFacets"
Cohesion: 0.16
Nodes (10): FacetDefs(), Picks, KindFacets(), renderFragment(), TestCompendiumBrowseHasShell(), TestCompendiumSearchSlots(), facetBodyID(), facetKeys() (+2 more)

### Community 226 - "Character"
Cohesion: 0.04
Nodes (78): ListCharacterImagesRow, EffectPreset, Character, EffectEnd, NoteKind, TakeHomeBlock, TakeHomeBlockFile, TakeHomeCondition (+70 more)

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

- **Why does `Path()` connect `Path` to `compendium_templ.go`, `ImportView`, `ParseSheet`, `SheetView`, `Queries`, `database/sql.NullInt64`, `tabs_templ.go`, `Store`, `perm.go`, `Input`, `github.com/a-h/templ.Attributes`, `CombatantView`, `TestBringBackAccept`, `App`, `NullID`, `CampaignSources`, `Input`, `Sheet`, `newTestEnv`, `testing.T`, `deathFix`, `.reports`, `github.com/gin-gonic/gin.Context`, `HomeFileReview`, `writer`, `ParseWiki`, `io.Reader`, `Button`, `Player`, `newPlayerEnv`, `starterEnv`, `.resolvePick`, `Input`, `TestSourceSwitchKeepsEdits`, `NewUserError`, `Layout`?**
  _High betweenness centrality (0.056) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _46 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.14079519569269 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `Player`, `Command`, `notes.js`, `Path`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `context.Context` be split into smaller, more focused modules?**
  _Cohesion score 0.008256490282309547 - nodes in this community are weakly interconnected._
- **Why does `routePath()` connect `notes.js` to `testing.T`, `notes.js`, `BlockEditor`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._