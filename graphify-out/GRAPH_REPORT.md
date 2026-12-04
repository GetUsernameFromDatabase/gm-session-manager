# Graph Report - gm-session-manager  (2026-12-04)

## Corpus Check
- 459 files · ~803,078 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 67 file(s) not represented in the graph (top: .templ 53, (none) 4, .css 4)

## Summary
- 6013 nodes · 31666 edges · 216 communities (149 shown, 67 thin omitted)
- Extraction: 92% EXTRACTED · 8% INFERRED · 0% AMBIGUOUS · INFERRED: 2402 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `a51cdcf5`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- ParseSheet
- context.Context
- takehome_test.go
- createProvider
- report
- SheetView
- combobox.js
- database/sql.NullInt64
- IfElse
- encoding/json.RawMessage
- select.js
- Condition
- Sheet
- Spell
- floating_ui_dom.js
- Viewer
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- ParseArmorTraining
- buildMigratedDB
- notes.js
- CustomMod
- popover.js
- github.com/a-h/templ.Attributes
- Project Rules (CLAUDE.md, README)
- Queries
- CombatantView
- TestBringBackAccept
- app.js
- tabbable.js
- useDismiss
- nullID
- TextData
- command.js
- dialog.js
- planSwitch
- ParseAidedd
- tooltip.js
- handoff
- Layout
- SourcePriority
- planExtras
- composite.js
- viewerCtx
- DownloadFiveTools
- vendorjs/main.go
- alert_templ.go
- newTestEnv
- testing.T
- floating_focus_manager.js
- Release Workflow
- useListNavigation
- ParseWikidot
- shadcn-templ Config
- ParseEffects
- golangci-lint Config
- net/http/httptest.ResponseRecorder
- IfElse
- radiogroup.js
- Values Go and JS share
- mirror
- Weapon
- sqlc Config
- github.com/gin-gonic/gin.Context
- App
- Claude Settings
- Command
- use_transition_status.js
- playwright
- ftPrerequisite
- .facetOpts
- checkbox.js
- DecodeData
- switch.js
- app
- tabs.js
- portal.js
- useClick
- ParseWiki
- useFocus
- mark_others.js
- storeSource
- Lint and Release Rules
- redirect.go
- github.com/gin-gonic/gin.HandlerFunc
- useTypeahead
- Player
- Validator Rule
- Go Module
- fields.js
- live.js
- internal_backdrop.js
- SourceIssue
- mounted
- newPlayerEnv
- Store
- cert.go
- time.Time
- Slugify
- ftBook
- Book
- BlockEditor
- Merge
- ItemData
- Client
- buildReview
- vars
- net.IP
- tooltip_templ.go
- looseString
- pause_windows.go
- normalize_test.go
- task
- Before/after pairs
- env
- jsconfig.json
- open5e.go
- .submitSteps
- TakeHomeFile
- CompendiumKind
- IMPORT_LINK_ROW
- IMPORT_LINK_FIELD
- .Entry
- .characterLook
- run.sh
- subclassPanels
- run
- CampaignSources
- main
- shared.d.ts
- CMD_FIELD
- CONSOLE_LEVELS
- CONSOLE_MSG
- CONSOLE_PAGE
- CONSOLE_SIZE
- ASIError
- KEY
- MAX_STEP_BYTES
- MAX_STEPS
- MSG
- ROUTES
- SAFE_SCHEMES
- WIKILINK
- countWriter
- IMPORT_FILTER_ALL
- IMPORT_FILTER_CATEGORY
- IMPORT_FILTER_NONE
- IMPORT_FILTER_STATUS
- IMPORT_ROWS_FIELD
- IMPORT_STATUS_ANY
- IMPORT_STATUS_BROKEN
- IMPORT_STATUS_TICKED
- IMPORT_STATUS_UNTICKED
- profFocus
- sourceUsedError
- Browser check
- dev:changed
- release.sh
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- IMPORT_CAT_SOURCE
- dev:build
- tabs_templ.go
- build.sh
- before
- dev:generate
- lint
- experiments
- use_collapsible_panel.js
- .equipmentChoices
- tasks
- github.com/a-h/templ.Component
- lint.sh
- planBringBack
- run:before
- collapsible.js
- IMPORT_CAT_TARGET
- dev:migrations
- run
- run:test-player
- sourceUsers
- .reports
- db/CLAUDE.md
- IMPORT_STATUS_SHARED
- PlanSourceSwitch
- IMPORT_NOT_SAVED
- prepare
- run:player
- run:test
- setup
- setup.sh
- start.sh
- core/CLAUDE.md

## God Nodes (most connected - your core abstractions)
1. `Path()` - 359 edges
2. `newTestEnv()` - 215 edges
3. `Button()` - 149 edges
4. `Sheet` - 142 edges
5. `CN()` - 121 edges
6. `NullID()` - 100 edges
7. `Queries` - 97 edges
8. `SheetView` - 83 edges
9. `CompendiumKind` - 76 edges
10. `IfElse()` - 69 edges

## Surprising Connections (you probably didn't know these)
- `The timer` --references--> `install()`  [INFERRED]
  deploy/README.md → cmd/vendorjs/main.go
- `graphify skill trigger` --semantically_similar_to--> `graphify Usage Rules`  [INFERRED] [semantically similar]
  .claude/CLAUDE.md → CLAUDE.md
- `internal/compendium` --references--> `SpellData`  [INFERRED]
  internal/compendium/CLAUDE.md → internal/compendium/entry.go
- `internal/compendium` --references--> `DecodeData()`  [INFERRED]
  internal/compendium/CLAUDE.md → internal/compendium/entry.go
- `internal/compendium` --references--> `FiveToolsBooks()`  [INFERRED]
  internal/compendium/CLAUDE.md → internal/compendium/fivetools_books.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Server-side visibility enforcement** — claude_server_side_visibility, claude_permissions_table, claude_note_block_visibility, claude_table_driven_tests [EXTRACTED 1.00]
- **Device identity and admin access model** — claude_session_tokens, claude_admin_rule, claude_identity_rule, claude_sessions_vs_game_sessions, readme_gm_other_device [INFERRED 0.85]
- **Command to live-view patch pipeline** — claude_commands_not_sheets, claude_minimal_ws_patches, claude_live_views, claude_ui_conventions [INFERRED 0.85]

## Communities (216 total, 67 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.15
Nodes (62): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+54 more)

### Community 1 - "ParseSheet"
Cohesion: 0.07
Nodes (53): TestRealSource(), Import(), TestUpgradeSheet(), ParseSheet(), BenchmarkCompendiumFacets(), BenchmarkCompendiumList(), BenchmarkCompendiumSearch(), BenchmarkImportReview() (+45 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (110): keepAwake(), sourceFormat, formatOf(), Report, ImportProgress(), importSource(), readSource(), sortedKeys() (+102 more)

### Community 3 - "takehome_test.go"
Cohesion: 0.07
Nodes (47): HomeManifest, TakeHomeCampaign, TakeHomeFallback, TakeHomeLevelUp, TakeHomeManifest, Campaign(), CharacterFileName(), fileSlug() (+39 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "report"
Cohesion: 0.08
Nodes (23): Links, pmMark, pmNode, writer, applyMarks(), escape(), Markdown(), plain() (+15 more)

### Community 6 - "SheetView"
Cohesion: 0.04
Nodes (106): Signed(), Variant, Action(), Card(), Content(), Description(), Header(), Title() (+98 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "database/sql.NullInt64"
Cohesion: 0.02
Nodes (53): GetImageRow, ListImagesRow, Attachment, NoteBlock, ListHomeCharactersRow, imageSource(), nullString(), saveSniffed() (+45 more)

### Community 9 - "IfElse"
Cohesion: 0.07
Nodes (43): SeedHabitats(), ListEntryCopiesRow, ListMonstersByNameRow, Habitat, IfElse(), inFightSuffix(), classBadges(), commaPrefixed() (+35 more)

### Community 10 - "encoding/json.RawMessage"
Cohesion: 0.08
Nodes (34): ftClass, ftCopyRef, ftEntry, ftFeat, ftModOp, ftMonster, ftNamed, ftRace (+26 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "Condition"
Cohesion: 0.04
Nodes (46): Defense, Combatant, Condition, Encounter, CreateConditionParams, ListCombatantsRow, TestDefenses(), Defenses (+38 more)

### Community 13 - "Sheet"
Cohesion: 0.06
Nodes (27): findItem(), parseItem(), TestCustomMods(), TestResistances(), ArmorEffect(), Sum(), geared(), TestExplainDamage() (+19 more)

### Community 14 - "Spell"
Cohesion: 0.15
Nodes (10): FreeCast(), SwapFeatSpell(), Spell, spellFromRow(), addClassSpells(), takenFeat(), applyPicks(), groupViews() (+2 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "Viewer"
Cohesion: 0.03
Nodes (66): SpellData, ListCharacterNamesRow, GetBlockRow, Visibility, internal/perm, NewLook(), ParseFields(), VisibleEntity() (+58 more)

### Community 17 - "use_hover.js"
Cohesion: 0.09
Nodes (41): applySafePolygonPointerEventsMutation(), clearSafePolygonPointerEventsMutation(), createHoverInteraction(), emitClosed(), getDelay(), getRestMs(), hasIntersectingEdge(), isClickLikeOpenEvent() (+33 more)

### Community 18 - "floating_ui_core.js"
Cohesion: 0.13
Nodes (37): arrowMiddleware(), getLogicalSide(), hideMiddleware(), isRtlAt(), roundByDPR(), useAnchorPositioning(), getOffsetData(), middleware() (+29 more)

### Community 19 - "scroll_lock.js"
Cohesion: 0.11
Nodes (15): anchoredPopupScrollLock(), AnimationFrame, getViewportScroller(), hasInsetScrollbars(), isOverflowElement(), isPageScrollLocked(), preventScrollInsetScrollbars(), cleanup() (+7 more)

### Community 20 - "ParseArmorTraining"
Cohesion: 0.13
Nodes (12): ftProfTexts(), ftSkillNames(), armorGrants(), ArmorKindNamed(), armorKinds(), armorOnly(), armorSourceKey(), ArmorTrainingText() (+4 more)

### Community 21 - "buildMigratedDB"
Cohesion: 0.50
Nodes (3): TestMain(), buildMigratedDB(), TestMain()

### Community 22 - "notes.js"
Cohesion: 0.08
Nodes (28): attachedPicture(), ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, json(), links(), nodeActions() (+20 more)

### Community 23 - "CustomMod"
Cohesion: 0.09
Nodes (22): FeatureEffects, parseFeatureSet(), parseUses(), AddFeat(), SaveFeature(), UsesLabel(), CustomMod, Feature (+14 more)

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (227): Props, Props, Size, ActionProps, ContentProps, DescriptionProps, FooterProps, HeaderProps (+219 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "Queries"
Cohesion: 0.04
Nodes (55): Decode(), targetColumns(), Queries, CompendiumEntry, TestSlotMaxima(), ClassInfo, ClassLevel, CasterLevel() (+47 more)

### Community 28 - "CombatantView"
Cohesion: 0.10
Nodes (37): Props, Variant, Badge(), badgeClasses(), beingBadge(), combatantChip(), combatantName(), combatantRow() (+29 more)

### Community 29 - "TestBringBackAccept"
Cohesion: 0.13
Nodes (24): TakeHome, testEnv, mentionDoc(), newExtrasEnv(), TestBringBackAcceptExtras(), TestBringBackAcceptFiles(), TestBringBackStaleExtras(), TestNewCharacterFromGM() (+16 more)

### Community 30 - "app.js"
Cohesion: 0.07
Nodes (32): addSharedHeads(), checkLink(), checkLinks(), clearDisplay(), clearSourceSelection(), commandChoices(), commandHint(), commandState() (+24 more)

### Community 31 - "tabbable.js"
Cohesion: 0.14
Nodes (28): activeElement(), appendCandidates(), appendMatchingElements(), contains(), disableFocusInside(), enableFocusInside(), focusable(), getComposedChildren() (+20 more)

### Community 32 - "useDismiss"
Cohesion: 0.19
Nodes (25): contains(), getTarget(), isLastTraversableNode(), normalizeBubbles(), useDismiss(), addTargetEventListenerOnce(), close(), closeOnEscapeKeyDown() (+17 more)

### Community 33 - "nullID"
Cohesion: 0.10
Nodes (37): DeathSaves, deathFix(), effectFix, TestDeathClearsConditions(), TestMonsterAtZeroHPUnaffected(), TestQuickFormCritAtZeroHP(), TestTrackerCritAtZeroHP(), TestTrackerRefusesWhileDead() (+29 more)

### Community 34 - "TextData"
Cohesion: 0.10
Nodes (18): TextData, Spellbook(), TestSpellbook(), CountWord(), Squash(), TestText(), compendiumWeapon(), TestCompendiumWeapon() (+10 more)

### Community 35 - "command.js"
Cohesion: 0.18
Nodes (24): activateItem(), commandScore(), commandScoreInner(), filterItems(), findNextSibling(), findPreviousSibling(), formatInput(), getSelectedItem() (+16 more)

### Community 36 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 37 - "planSwitch"
Cohesion: 0.13
Nodes (9): featureSwitch, Pin, featureNames(), SubclassRef, planSwitch(), sameSlug(), booksUsed(), TestBooksUsed() (+1 more)

### Community 38 - "ParseAidedd"
Cohesion: 0.20
Nodes (19): abilityMod(), ParseAidedd(), statLabel(), textLines(), firstInt(), TestParseAidedd(), ParsePlainPage(), attr() (+11 more)

### Community 39 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 40 - "handoff"
Cohesion: 0.23
Nodes (3): closeServers(), removeFile(), handoff

### Community 41 - "Layout"
Cohesion: 0.04
Nodes (100): What to check, ListEntityFieldBacklinksRow, Campaign, ListBacklinksRow, Entity, Fields, Look, Content() (+92 more)

### Community 42 - "SourcePriority"
Cohesion: 0.14
Nodes (22): CountEntriesBySourceRow, CountSharedBySourceRow, CompendiumSource, Empty(), fromTable(), lostDot(), sourceCountLink(), SourcePriority() (+14 more)

### Community 43 - "planExtras"
Cohesion: 0.04
Nodes (72): ListCharacterImagesRow, Note, NoteKind, HomeIDMaps, TakeHomeBaseLook, TakeHomeBlock, TakeHomeBlockFile, TakeHomeEntry (+64 more)

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.21
Nodes (7): CanAddSources(), NotFoundIsNil(), parseLiveKey(), liveKey, liveKind, liveView, viewerCtx

### Community 46 - "DownloadFiveTools"
Cohesion: 0.16
Nodes (20): FiveToolsImages(), parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets(), TestFiveToolsEdition(), TestFiveToolsMagicVariants(), TestParseFiveToolsBook() (+12 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.11
Nodes (30): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+22 more)

### Community 48 - "alert_templ.go"
Cohesion: 0.07
Nodes (35): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+27 more)

### Community 49 - "newTestEnv"
Cohesion: 0.03
Nodes (133): TestMarkdown(), ImageVersion(), Path(), TestPath(), TestPathPanicsOnWrongIDCount(), Gotchas, passTurn(), stepTurn() (+125 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (142): TestUpdateHandsOverToMain(), TestNamesMatchGo(), TestDecode(), ftRaceAbility(), TestFiveToolsBooks(), feature(), serveOpen5e(), TestDownloadOpen5e() (+134 more)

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
Nodes (30): block, ClassFeature, CoreTraits(), TestCoreTraits(), ClassData, dnd5eFeatures(), TestFiveToolsCoreTraitsShapes(), withCoreTraits() (+22 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseEffects"
Cohesion: 0.12
Nodes (13): LevelUpChoice, TestArmorGrants(), armorCondition(), columnInts(), ParseEffects(), parseProfs(), TestParseEffects(), TestParseProfs() (+5 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.07
Nodes (34): fixture, tokens, heroInitiative(), lastID(), main(), refusal(), run(), constantTimeEqual() (+26 more)

### Community 59 - "IfElse"
Cohesion: 0.09
Nodes (46): LevelUpPlan, Label(), homeLabel(), homeSource(), TestHomeSourceMarks(), levelUpForm(), LevelUpPage(), spellBoxes() (+38 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "Values Go and JS share"
Cohesion: 0.09
Nodes (21): testEnv, internal/web, Tests, Values Go and JS share, TestEffectNoteMaxMatchesTag(), TestSourceDeleteMany(), TestEntityFieldLinks(), TestNoRouteLiterals() (+13 more)

### Community 62 - "mirror"
Cohesion: 0.21
Nodes (11): bookWriter, mirror, downloadBook(), fetchJSON(), filterDoc(), replaceDir(), TestMirrorGetMissingFile(), DownloadOpen5e() (+3 more)

### Community 63 - "Weapon"
Cohesion: 0.12
Nodes (10): Part, Skill, TestModifier(), skillByKey(), TestDualWield(), damageLabel(), Weapon, Modifier() (+2 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "github.com/gin-gonic/gin.Context"
Cohesion: 0.02
Nodes (50): FromContext(), Entity, Handlers, CollectHeld(), FormInt(), UserError, Redirect(), Userf() (+42 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "Command"
Cohesion: 0.04
Nodes (80): Amount, CondOpKind, Effects, userText, Character, findMod(), newMod(), parseFeature() (+72 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - "ftPrerequisite"
Cohesion: 0.13
Nodes (15): ArmorData, ftClassFeature, ftClassRefs, ftItem, o5eArmor, ItemData, ftArmor(), ftCode() (+7 more)

### Community 72 - ".facetOpts"
Cohesion: 0.13
Nodes (15): facetCond, FacetMatch, Facet, Picks, ReadPicks(), TestReadPicks(), CountFacetValuesRow, testFacet() (+7 more)

### Community 73 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 74 - "DecodeData"
Cohesion: 0.19
Nodes (12): SkillChoice(), TestSkillChoice(), dataFor(), DecodeData(), SkillKeys(), classSkillPick(), skillChoice(), wizardChoice() (+4 more)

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
Cohesion: 0.22
Nodes (10): wikiLink(), wikiText(), CompendiumRefs(), ParseWiki(), ReplaceCompendiumLinks(), TestParseWiki(), TestReplaceCompendiumLinks(), WikiLinks() (+2 more)

### Community 81 - "useFocus"
Cohesion: 0.43
Nodes (6): isInsideEnabledTrigger(), matchesFocusVisible(), useFocus(), onBlur(), onFocus(), resetBlockedFocus()

### Community 82 - "mark_others.js"
Cohesion: 0.52
Nodes (6): applyAttributeToOthers(), buildKeepSet(), collectOutsideElements(), correctElements(), markOthers(), unwrapHost()

### Community 83 - "storeSource"
Cohesion: 0.13
Nodes (14): Site, Source, TestStoreSourceRollsBackOnAfterSave(), fiveToolsPage(), storeSource(), upsert(), FetchPage(), Page (+6 more)

### Community 85 - "redirect.go"
Cohesion: 0.26
Nodes (5): newConnListener(), route(), SplitTLS(), connListener, peekedConn

### Community 86 - "github.com/gin-gonic/gin.HandlerFunc"
Cohesion: 0.12
Nodes (7): IsLoopback(), TestIsLoopback(), RequireAdmin(), assetETags(), immutableAsset(), sameOriginOnly(), useValidateTag()

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.12
Nodes (26): Player(), TestCanAddSources(), TestCanRemoveCondition(), BenchmarkEncounterState(), BenchmarkSheetState(), Websocket and live views, TestStarterSets(), TestNoteViewAudiences() (+18 more)

### Community 96 - "fields.js"
Cohesion: 0.18
Nodes (14): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+6 more)

### Community 98 - "live.js"
Cohesion: 0.33
Nodes (4): bindings(), reload(), roots(), within()

### Community 100 - "SourceIssue"
Cohesion: 0.31
Nodes (7): pinnedRefs(), sourceIssue(), featKey(), pinFeat(), SourceCopy, SourceIssue, sheetRef

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.06
Nodes (52): eventually(), testEnv, phoneGet(), phoneUpload(), TestAtHomeNoteRules(), TestBringBack(), TestHandoffExpiresAndReplaces(), TestHandoffNoNetwork() (+44 more)

### Community 103 - "Store"
Cohesion: 0.05
Nodes (62): linkTarget, migration, copySource(), importOnce(), newStore(), TestHomebrew(), TestImportIsIdempotent(), TestImportRefusesHomebrewKey() (+54 more)

### Community 104 - "cert.go"
Cohesion: 0.12
Nodes (13): Fingerprint(), generate(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname(), TestKeyFileIsPrivate() (+5 more)

### Community 105 - "time.Time"
Cohesion: 0.05
Nodes (26): ListAttachmentFilesRow, ListHomeStartersRow, attachmentRefs(), fresh(), inCampaign(), errorText(), sentText(), TestErrorText() (+18 more)

### Community 106 - "Slugify"
Cohesion: 0.09
Nodes (35): internal/compendium, Cantrips(), firstTable(), LevelSpells(), OptionPrerequisite(), Options(), TestOptions(), NameDesc (+27 more)

### Community 107 - "ftBook"
Cohesion: 0.12
Nodes (29): ftBook, each(), ftCastingTime(), ftCell(), ftFeatIncrease(), ftParts(), ftPrerequisite(), ftRecords() (+21 more)

### Community 108 - "Book"
Cohesion: 0.11
Nodes (26): rawBook, bookGroup(), fetchBooks(), FiveTools2024Set(), FiveToolsBooks(), Book, ImportedFiveTools(), normalizeBooks() (+18 more)

### Community 109 - "BlockEditor"
Cohesion: 0.27
Nodes (3): BlockEditor, randomID(), routePath()

### Community 111 - "Merge"
Cohesion: 0.57
Nodes (7): sheetMap, finish(), Merge(), signature(), TakeBuild(), takeGroup(), toMap()

### Community 112 - "ItemData"
Cohesion: 0.06
Nodes (42): ImageCategory, Toast(), Toaster(), toastIcon(), toastListItem(), IsHTMX(), importCategories(), firstValue() (+34 more)

### Community 113 - "Client"
Cohesion: 0.05
Nodes (46): heldTopics, ClientInfo, countingHandler, event, fakeHandler, goneDevice, Handler, message (+38 more)

### Community 116 - "buildReview"
Cohesion: 0.08
Nodes (29): buildReview(), categoryKey(), cell(), columnOverview(), csvSource(), guessMapping(), headerScore(), httpHost() (+21 more)

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - "net.IP"
Cohesion: 0.43
Nodes (6): LANAddresses(), PreferDefaultRoute(), preferFirst(), TestPreferFirst(), Deps, handoffIPs()

### Community 119 - "tooltip_templ.go"
Cohesion: 0.32
Nodes (7): DisableTrigger(), state(), ContentProps, ctxKey, ctxState, Props, Side

### Community 123 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 125 - "normalize_test.go"
Cohesion: 0.33
Nodes (3): openBrowser(), normalize(), TestNormalize()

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
Nodes (28): Entry, fixture, fixtures, ftDistance, normalizer, o5eProperty, TestOpen5eHabitats(), TestOpen5eMastery() (+20 more)

### Community 134 - ".submitSteps"
Cohesion: 0.40
Nodes (4): Notes, badStep(), hasUnsafeHref(), unsafeHref()

### Community 135 - "TakeHomeFile"
Cohesion: 0.06
Nodes (38): GetNewCharacterByTokenRow, CharacterFile, TakeHomeFile, TakeHomeSource, parseCharacterFile(), checkFileContent(), checkFileSources(), deleteHomeCharacter() (+30 more)

### Community 136 - "CompendiumKind"
Cohesion: 0.03
Nodes (91): ValidKind(), FacetDefs(), KindFacets(), CountCompendiumRow, ListHomebrewByOwnerRow, ListHomebrewRow, SearchCompendiumRow, CompendiumKind (+83 more)

### Community 140 - ".Entry"
Cohesion: 0.09
Nodes (28): HomebrewOwner, MonsterAction, addEntry(), setStat(), MonsterData, TestTokensReadAsLabels(), HomebrewInput, HomebrewInputFor() (+20 more)

### Community 142 - ".characterLook"
Cohesion: 0.18
Nodes (4): SetCharacterCurrentImageParams, ToggleCharacterImageRevealedParams, UnlinkCharacterImageParams, lookOps

### Community 143 - "run.sh"
Cohesion: 0.56
Nodes (8): alive(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged(), unlock()

### Community 144 - "subclassPanels"
Cohesion: 0.20
Nodes (8): ListSubclassesOfRow, CanChangeSubclass(), TestCanChangeSubclass(), TestSubclassPanels(), subclassIndex(), subclassOptions(), subclassPanels(), ListSubclassesOfParams

### Community 145 - "run"
Cohesion: 0.12
Nodes (21): loopbackHostOnly(), main(), parseFlags(), run(), TestLoopbackHostOnly(), TestParseFlags(), Config, lookupFunc (+13 more)

### Community 147 - "CampaignSources"
Cohesion: 0.16
Nodes (12): campaignSourceRow(), CampaignSources(), CampaignSourcesLive(), sourceGroupButton(), CampaignSourcesView, sourceRowTitle(), ImportNotice, FiveToolsProgress() (+4 more)

### Community 148 - "main"
Cohesion: 0.15
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 178 - "Browser check"
Cohesion: 0.33
Nodes (5): Browser check, Roles, Saved states, The test instance, You are alone

### Community 179 - "dev:changed"
Cohesion: 0.40
Nodes (5): cmds, method, sources, exclude, dev:changed

### Community 180 - "release.sh"
Cohesion: 0.83
Nodes (3): die(), newer(), release.sh script

### Community 182 - "systemd-units.sh"
Cohesion: 0.83
Nodes (3): die(), render(), systemd-units.sh script

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 189 - "tabs_templ.go"
Cohesion: 0.09
Nodes (39): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+31 more)

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 194 - "dev:generate"
Cohesion: 0.29
Nodes (7): cmd, if, cmds, generates, internal, sources, dev:generate

### Community 195 - "lint"
Cohesion: 0.50
Nodes (4): cmds, desc, silent, lint

### Community 198 - "use_collapsible_panel.js"
Cohesion: 0.53
Nodes (8): close(), getAnimationType(), getDimensions(), measureWithoutLayoutStyles(), mount(), open(), setDimensions(), statusOf()

### Community 199 - ".equipmentChoices"
Cohesion: 0.25
Nodes (8): EquipmentItem, EquipmentOptions(), EquipmentOption, TestEquipmentOptions(), TestFiveToolsClasses(), applyEquipment(), EquipmentChoice, gear

### Community 200 - "tasks"
Cohesion: 0.11
Nodes (18): cmds, cmds, desc, cmds, desc, cmds, desc, cmds (+10 more)

### Community 201 - "github.com/a-h/templ.Component"
Cohesion: 0.04
Nodes (184): Field, UI conventions, Button(), Checkbox(), Combobox(), Content(), Item(), List() (+176 more)

### Community 203 - "planBringBack"
Cohesion: 0.14
Nodes (17): GroupDiff, GroupKeys(), GroupLabel(), TestMergeGroupsCoverSheet(), Character, buildSummary(), changeCharacterTx(), groupView() (+9 more)

### Community 205 - "run:before"
Cohesion: 0.67
Nodes (3): cmds, desc, run:before

### Community 206 - "collapsible.js"
Cohesion: 0.52
Nodes (6): apply(), isTrigger(), panelFor(), setOpen(), toggle(), triggerOf()

### Community 209 - "dev:migrations"
Cohesion: 0.50
Nodes (4): cmds, method, sources, dev:migrations

### Community 210 - "run"
Cohesion: 0.67
Nodes (3): cmds, desc, run

### Community 211 - "run:test-player"
Cohesion: 0.67
Nodes (3): cmds, desc, run:test-player

### Community 215 - "sourceUsers"
Cohesion: 0.38
Nodes (4): RemoveSourceDir(), TestRemoveSourceDir(), sourceInUseMsg(), sourceUsers()

### Community 218 - ".reports"
Cohesion: 0.16
Nodes (20): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+12 more)

### Community 225 - "PlanSourceSwitch"
Cohesion: 0.17
Nodes (11): UpsertCompendiumEntryParams, SwitchFeature, SwitchPlan, PlanSourceSwitch(), classCopy(), testEnv, TestRunCommandUsesCurrentSheet(), TestSourceCommandPermissions() (+3 more)

### Community 231 - "prepare"
Cohesion: 0.67
Nodes (3): cmds, internal, prepare

### Community 232 - "run:player"
Cohesion: 0.67
Nodes (3): cmds, desc, run:player

### Community 233 - "run:test"
Cohesion: 0.67
Nodes (3): cmds, desc, run:test

### Community 234 - "setup"
Cohesion: 0.67
Nodes (3): cmds, desc, setup

## Knowledge Gaps
- **44 isolated node(s):** `npx`, `@playwright/mcp`, `DATA_DIR`, `gm-session-manager`, `testEnv` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 611 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **67 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Path()` connect `newTestEnv` to `compendium_templ.go`, `ParseSheet`, `takehome_test.go`, `report`, `SheetView`, `CompendiumKind`, `IfElse`, `Condition`, `Spell`, `Viewer`, `CampaignSources`, `github.com/a-h/templ.Attributes`, `CombatantView`, `TestBringBackAccept`, `nullID`, `Layout`, `planExtras`, `alert_templ.go`, `testing.T`, `net/http/httptest.ResponseRecorder`, `IfElse`, `Values Go and JS share`, `github.com/gin-gonic/gin.Context`, `github.com/a-h/templ.Component`, `ParseWiki`, `Player`, `.reports`, `PlanSourceSwitch`, `newPlayerEnv`, `Store`, `time.Time`, `ItemData`, `buildReview`?**
  _High betweenness centrality (0.056) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.14939244776427663 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `Values Go and JS share` to `newTestEnv`, `Command`, `BlockEditor`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `ParseSheet` be split into smaller, more focused modules?**
  _Cohesion score 0.06936026936026936 - nodes in this community are weakly interconnected._
- **Why does `routePath()` connect `BlockEditor` to `Values Go and JS share`, `notes.js`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._