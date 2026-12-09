# Graph Report - gm-session-manager  (2026-12-10)

## Corpus Check
- 474 files · ~820,523 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 68 file(s) not represented in the graph (top: .templ 54, (none) 4, .css 4)

## Summary
- 6146 nodes · 32559 edges · 233 communities (169 shown, 64 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 2319 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `632330af`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- tooltip_templ.go
- context.Context
- NewUserError
- createProvider
- Hub
- SheetView
- combobox.js
- database/sql.NullInt64
- ftPrerequisite
- encoding/json.RawMessage
- select.js
- Who
- Sheet
- combobox_templ.go
- floating_ui_dom.js
- perm.go
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- CompendiumView
- HomeFileReview
- notes.js
- IfElse
- popover.js
- github.com/a-h/templ.Attributes
- Project Rules (CLAUDE.md, README)
- CompendiumEntry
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
- handoff
- Input
- .homeFileAccept
- Attachment
- composite.js
- viewerCtx
- CampaignSources
- vendorjs/main.go
- HomeFileReview
- newTestEnv
- testing.T
- floating_focus_manager.js
- Release Workflow
- useListNavigation
- ParseWikidot
- shadcn-templ Config
- ParseArmorTraining
- golangci-lint Config
- run
- Encounter
- radiogroup.js
- Campaign
- Book
- .characterLook
- sqlc Config
- github.com/gin-gonic/gin.Context
- report
- Claude Settings
- Command
- use_transition_status.js
- playwright
- .editEntity
- pause_windows.go
- checkbox.js
- storeSource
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
- redirect.go
- Button
- useTypeahead
- Player
- Validator Rule
- Go Module
- fields.js
- live.js
- internal_backdrop.js
- State
- mounted
- newPlayerEnv
- CompendiumKind
- starterEnv
- net/http/httptest.ResponseRecorder
- Slugify
- ftBook
- notes.js
- BlockEditor
- time.Time
- select_templ.go
- .q
- .reports
- .source
- writer
- vars
- applyCondOps
- facetOption
- .resolvePick
- CN
- TakeHomeFile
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
- Campaign
- facetPicked
- run.sh
- MAX_SUB_BLOCKS
- Userf
- github.com/gin-gonic/gin.HandlerFunc
- main
- popover_templ.go
- shared.d.ts
- CMD_FIELD
- CONSOLE_LEVELS
- CONSOLE_MSG
- CONSOLE_PAGE
- CONSOLE_SIZE
- .pick
- KEY
- MAX_STEP_BYTES
- MAX_STEPS
- MSG
- ROUTES
- SAFE_SCHEMES
- WIKILINK
- ClassData
- IMPORT_FILTER_ALL
- IMPORT_FILTER_CATEGORY
- IMPORT_FILTER_NONE
- IMPORT_FILTER_STATUS
- IMPORT_ROWS_FIELD
- IMPORT_STATUS_ANY
- IMPORT_STATUS_BROKEN
- IMPORT_STATUS_TICKED
- IMPORT_STATUS_UNTICKED
- blockMenu
- .renderCompendium
- Pending
- Browser check
- dev:changed
- release.sh
- fmt
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- Book
- sourceUsers
- IMPORT_CAT_SOURCE
- alert_templ.go
- dev:build
- .blockFor
- build.sh
- before
- ImportView
- ParseFiveTools
- dev:generate
- lint
- experiments
- update_test.go
- use_collapsible_panel.js
- PendingRequests
- tasks
- sourcesEnv
- lint.sh
- seed
- RosterCharacter
- run:before
- collapsible.js
- IMPORT_CAT_TARGET
- fmt.sh
- dev:migrations
- gofiles.sh
- ReadPicks
- errBodyWriter
- CustomMod
- describe
- EffectFieldsURL
- buildMigratedDB
- Kind
- db/CLAUDE.md
- looseString
- IMPORT_STATUS_SHARED
- Character
- IMPORT_NOT_SAVED
- run:player
- run:test
- setup
- setup.sh
- start.sh
- core/CLAUDE.md
- .facetOpts

## God Nodes (most connected - your core abstractions)
1. `Path()` - 367 edges
2. `newTestEnv()` - 224 edges
3. `Button()` - 150 edges
4. `Sheet` - 146 edges
5. `CN()` - 123 edges
6. `SheetView` - 107 edges
7. `Queries` - 101 edges
8. `NullID()` - 101 edges
9. `CompendiumKind` - 76 edges
10. `IfElse()` - 69 edges

## Surprising Connections (you probably didn't know these)
- `The timer` --references--> `install()`  [INFERRED]
  deploy/README.md → cmd/vendorjs/main.go
- `graphify skill trigger` --semantically_similar_to--> `graphify Usage Rules`  [INFERRED] [semantically similar]
  .claude/CLAUDE.md → CLAUDE.md
- `rewriteZip()` --calls--> `writeFile()`  [INFERRED]
  internal/export/takehome_test.go → deploy/update_test.go
- `TestReadStarterRefusals()` --calls--> `writeFile()`  [INFERRED]
  internal/export/takehome_test.go → deploy/update_test.go
- `internal/compendium` --references--> `SpellData`  [INFERRED]
  internal/compendium/CLAUDE.md → internal/compendium/entry.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Server-side visibility enforcement** — claude_server_side_visibility, claude_permissions_table, claude_note_block_visibility, claude_table_driven_tests [EXTRACTED 1.00]
- **Device identity and admin access model** — claude_session_tokens, claude_admin_rule, claude_identity_rule, claude_sessions_vs_game_sessions, readme_gm_other_device [INFERRED 0.85]
- **Command to live-view patch pipeline** — claude_commands_not_sheets, claude_minimal_ws_patches, claude_live_views, claude_ui_conventions [INFERRED 0.85]

## Communities (233 total, 64 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.14
Nodes (65): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+57 more)

### Community 1 - "tooltip_templ.go"
Cohesion: 0.08
Nodes (45): SearchCompendiumRow, Content(), DisableTrigger(), state(), Tooltip(), Trigger(), ConditionTip(), WithCampaign() (+37 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (93): keepAwake(), sortedKeys(), SortSources(), undated(), writeOrder(), ListImageCharactersRow, CountSharedBySourceRow, ListImageEntitiesRow (+85 more)

### Community 3 - "NewUserError"
Cohesion: 0.06
Nodes (35): ListSubclassesOfRow, LevelUpPlan, NewUserError(), TestHandlerErrors(), addClassSpells(), spellNeed(), TestSubclassPanels(), TestSpellNeed() (+27 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "Hub"
Cohesion: 0.10
Nodes (27): ClientInfo, goneDevice, message, Client, Hub, isDevice(), New(), NewClient() (+19 more)

### Community 6 - "SheetView"
Cohesion: 0.04
Nodes (110): UsesLabel(), Slot, Signed(), Button(), Variant, Action(), Card(), Content() (+102 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "database/sql.NullInt64"
Cohesion: 0.02
Nodes (62): ListImagesRow, Condition, CreateConditionParams, ListHomeCharactersRow, EffectEnd, EncounterStatus, rollFor(), TestMalformedEffectSkipped() (+54 more)

### Community 9 - "ftPrerequisite"
Cohesion: 0.12
Nodes (16): ArmorData, ftClassFeature, ftClassRefs, o5eArmor, ftArmor(), ftBonus(), ftCode(), ftItemData() (+8 more)

### Community 10 - "encoding/json.RawMessage"
Cohesion: 0.07
Nodes (45): ftClass, ftEntry, ftFeat, ftItem, ftModOp, ftMonster, ftNamed, ftRace (+37 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "Who"
Cohesion: 0.08
Nodes (9): Note, App, Deps, Who, setAudience(), SwitcherResults(), LinkItem, ListReadableNotesParams (+1 more)

### Community 13 - "Sheet"
Cohesion: 0.05
Nodes (21): LevelUpChoice, Part, Skill, TestCustomMods(), TestModifier(), magicParts(), skillByKey(), Sum() (+13 more)

### Community 14 - "combobox_templ.go"
Cohesion: 0.06
Nodes (64): Align, ChipProps, ChipsInputProps, ChipsProps, ContentProps, ctxKey, ctxState, EmptyProps (+56 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "perm.go"
Cohesion: 0.05
Nodes (63): ListCharacterNamesRow, Visibility, internal/perm, NewLook(), VisibleEntity(), VisibleLooks(), BlockVisibilities(), CanAddEffect() (+55 more)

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
Cohesion: 0.13
Nodes (17): ListHomebrewLinksRow, ListSharedWithRow, CompendiumURL(), TestHrefKeepsPicksOfSelectedKinds(), CompendiumBrowse(), compendiumClear(), compendiumFilterCount(), compendiumQState() (+9 more)

### Community 21 - "HomeFileReview"
Cohesion: 0.14
Nodes (23): sheetMap, finish(), GroupDiff, GroupKeys(), GroupLabel(), Merge(), signature(), TakeBuild() (+15 more)

### Community 22 - "notes.js"
Cohesion: 0.11
Nodes (24): nodeActions(), openWeb(), closeMenu(), imagesIn(), imageSrc(), isGM(), isImage(), KEEP_IMAGES (+16 more)

### Community 23 - "IfElse"
Cohesion: 0.08
Nodes (51): SpellColumn(), Footer(), Checkbox(), Label(), initialValue(), Item(), RadioGroup(), state() (+43 more)

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (147): Props, Props, Size, ActionProps, ContentProps, DescriptionProps, FooterProps, HeaderProps (+139 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "CompendiumEntry"
Cohesion: 0.06
Nodes (27): internal/compendium, SkillChoice(), TestSkillChoice(), DecodeData(), CompendiumEntry, AbilityKeys(), SkillKeys(), SourceRef (+19 more)

### Community 28 - "CombatantView"
Cohesion: 0.09
Nodes (43): Props, Variant, Badge(), badgeClasses(), addCombatantForm(), addCombatants(), beingBadge(), combatantChip() (+35 more)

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
Cohesion: 0.08
Nodes (42): DeathSaves, passTurn(), stepTurn(), TestCombatantNamesFollowSource(), TestEncounterTransitions(), TestMonsterPortrait(), NoteHeld(), NullID() (+34 more)

### Community 34 - "takehome_test.go"
Cohesion: 0.27
Nodes (23): ReadTakeHome(), plainTakeHome(), rewriteZip(), sampleBringBack(), sampleFallback(), sampleNewCharacter(), sampleStarter(), sampleTakeHome() (+15 more)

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

### Community 40 - "handoff"
Cohesion: 0.18
Nodes (5): IsLoopback(), TestIsLoopback(), closeServers(), removeFile(), handoff

### Community 41 - "Input"
Cohesion: 0.07
Nodes (71): ContentProps, ctxKey, ctxState, DescriptionProps, FooterProps, HeaderProps, OverlayProps, PortalProps (+63 more)

### Community 42 - ".homeFileAccept"
Cohesion: 0.18
Nodes (6): noteTopics(), replaceLevelUps(), TestHomeFilesCap(), TestHomeFilesClaim(), homeFile, homeFiles

### Community 43 - "Attachment"
Cohesion: 0.10
Nodes (8): Attachment, csvSource(), parseCSV(), TestGuessMapping(), saveSniffed(), CreateAttachmentParams, capReader, hookReader

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.21
Nodes (7): CanAddSources(), NotFoundIsNil(), parseLiveKey(), liveKey, liveKind, liveView, viewerCtx

### Community 46 - "CampaignSources"
Cohesion: 0.14
Nodes (18): campaignSourceRow(), CampaignSources(), CampaignSourcesLive(), sourceGroupButton(), CampaignSourcesView, sourceRowTitle(), CompendiumBase(), FiveToolsProgress() (+10 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.11
Nodes (30): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+22 more)

### Community 48 - "HomeFileReview"
Cohesion: 0.21
Nodes (5): formField(), HomeFilePage(), HomeFileReview(), HomeFileView, joinNames()

### Community 49 - "newTestEnv"
Cohesion: 0.03
Nodes (150): TestRealSource(), Import(), GetImageRow, TestUpgradeSheet(), ParseSheet(), TestMarkdown(), ImageVersion(), Path() (+142 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (161): TestNamesMatchGo(), TestDecode(), parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets(), TestFiveToolsEdition(), TestFiveToolsMagicVariants() (+153 more)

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
Cohesion: 0.13
Nodes (23): block, TestFiveToolsCoreTraitsShapes(), withCoreTraits(), cellAt(), classTable(), featuresUnder(), ParseWikidot(), slotCaster() (+15 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseArmorTraining"
Cohesion: 0.13
Nodes (12): ftProfTexts(), ftSkillNames(), armorGrants(), ArmorKindNamed(), armorKinds(), armorOnly(), armorSourceKey(), ArmorTrainingText() (+4 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - "run"
Cohesion: 0.05
Nodes (45): fixture, tokens, loopbackHostOnly(), main(), parseFlags(), run(), TestLoopbackHostOnly(), TestParseFlags() (+37 more)

### Community 59 - "Encounter"
Cohesion: 0.09
Nodes (14): Combatant, Encounter, ListCombatantsRow, combatantRow(), uniqueName(), FormInt(), combatantKind(), combatantLink() (+6 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "Campaign"
Cohesion: 0.08
Nodes (19): Site, ReadPicks(), TestReadPicks(), FiveTools2024Set(), TestFiveTools2024Set(), fiveToolsPage(), Page, pageSource() (+11 more)

### Community 62 - "Book"
Cohesion: 0.20
Nodes (12): bookWriter, mirror, downloadBook(), fetchJSON(), filterDoc(), filterSource(), replaceDir(), TestMirrorGetMissingFile() (+4 more)

### Community 63 - ".characterLook"
Cohesion: 0.20
Nodes (4): SetCharacterCurrentImageParams, ToggleCharacterImageRevealedParams, UnlinkCharacterImageParams, lookOps

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "github.com/gin-gonic/gin.Context"
Cohesion: 0.03
Nodes (11): Handlers, CollectHeld(), IsHTMX(), Redirect(), downloadNames(), homebrewTabURL(), ensureCategory(), securityHeaders() (+3 more)

### Community 66 - "report"
Cohesion: 0.06
Nodes (25): isCleared(), TestMiddlewareIdentity(), Identity, FromContext(), browserName(), firstLine(), folderName(), mdCell() (+17 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "Command"
Cohesion: 0.04
Nodes (73): Amount, CondOpKind, Effects, userText, findMod(), newMod(), parseFeature(), parseMod() (+65 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - ".editEntity"
Cohesion: 0.09
Nodes (13): targetColumns(), Entity, LinkTarget, Fields, ParseFields(), entityTopics(), saveFieldLinks(), linkTarget() (+5 more)

### Community 73 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 74 - "storeSource"
Cohesion: 0.22
Nodes (12): Source, sourceFormat, TestStoreSourceRollsBackOnAfterSave(), formatOf(), Report, ImportProgress(), importSource(), readSource() (+4 more)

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

### Community 83 - "Store"
Cohesion: 0.06
Nodes (63): main(), run(), linkTarget, migration, copySource(), importOnce(), newStore(), TestHomebrew() (+55 more)

### Community 85 - "redirect.go"
Cohesion: 0.25
Nodes (5): newConnListener(), route(), SplitTLS(), connListener, peekedConn

### Community 86 - "Button"
Cohesion: 0.04
Nodes (123): What to check, SeedHabitats(), ListEntryCopiesRow, ListMonstersByNameRow, Habitat, UI conventions, Kbd(), Scripts() (+115 more)

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.07
Nodes (43): Player(), TestCanAddSources(), BenchmarkCompendiumFacets(), BenchmarkCompendiumList(), BenchmarkCompendiumSearch(), BenchmarkEncounterState(), BenchmarkImportReview(), BenchmarkSheetState() (+35 more)

### Community 96 - "fields.js"
Cohesion: 0.25
Nodes (13): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+5 more)

### Community 98 - "live.js"
Cohesion: 0.33
Nodes (4): bindings(), reload(), roots(), within()

### Community 100 - "State"
Cohesion: 0.07
Nodes (15): heldTopics, countingHandler, event, fakeHandler, Handler, patchMessage, stateHandler, viewPatch (+7 more)

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.07
Nodes (50): eventually(), testEnv, phoneGet(), phoneUpload(), TestAtHomeNoteRules(), TestBringBack(), TestHandoffExpiresAndReplaces(), TestHandoffNoNetwork() (+42 more)

### Community 103 - "CompendiumKind"
Cohesion: 0.06
Nodes (21): dataFor(), ListHomebrewByOwnerRow, ListHomebrewRow, CompendiumKind, CountSharedByKindParams, CountSharedByKindRow, ListCompendiumByKindParams, ListCompendiumByKindRow (+13 more)

### Community 104 - "starterEnv"
Cohesion: 0.30
Nodes (10): testEnv, pickerTicks(), serveStarterSets(), starterEnv(), TestImportsTickFromCampaignOnly(), TestPartialDownloadTicks(), TestPickerKeepsJobTicks(), TestSourcesCardStarterSets() (+2 more)

### Community 105 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.22
Nodes (8): heroInitiative(), lastID(), refusal(), TestMadeAtHomeTokenAtTable(), npc, seeder, seedError, brokenWriter

### Community 106 - "Slugify"
Cohesion: 0.04
Nodes (88): Cantrips(), CoreTraits(), firstTable(), LevelSpells(), OptionPrerequisite(), Options(), TestCoreTraits(), TestOptions() (+80 more)

### Community 107 - "ftBook"
Cohesion: 0.19
Nodes (15): ftBook, ftDistance, each(), ftAmount(), ftBaseKey(), ftCastingTime(), ftDuration(), ftParts() (+7 more)

### Community 108 - "notes.js"
Cohesion: 0.10
Nodes (8): ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, json(), links(), randomID(), sync()

### Community 111 - "time.Time"
Cohesion: 0.06
Nodes (19): ListHomeStartersRow, TestKeepsBodyNewCharacter(), TestKeepsBodyBringBack(), keepsBody(), sentText(), TestSentText(), App, ImportPending (+11 more)

### Community 112 - "select_templ.go"
Cohesion: 0.05
Nodes (68): ImageCategory, Content(), Group(), initialValue(), Item(), itemLabel(), Label(), Select() (+60 more)

### Community 113 - ".q"
Cohesion: 0.09
Nodes (29): TestSourceDeleteMany(), testEnv, mustJSON(), pendingSecret(), TestBlockDocGone(), TestClaimNeedsApproval(), TestCollabConflict(), TestCommandBuilder() (+21 more)

### Community 114 - ".reports"
Cohesion: 0.22
Nodes (16): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+8 more)

### Community 115 - ".source"
Cohesion: 0.14
Nodes (15): UpsertCompendiumEntryParams, testEnv, TestEntryAlsoInAndCrossRefs(), TestFiveToolsGMOnly(), TestFiveToolsImportRunning(), TestFiveToolsRemove(), TestSourceDeleteUsed(), TestSourceOrder() (+7 more)

### Community 116 - "writer"
Cohesion: 0.31
Nodes (8): Links, pmMark, pmNode, writer, applyMarks(), escape(), Markdown(), plain()

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - "applyCondOps"
Cohesion: 0.09
Nodes (20): Defense, Character, Defenses, ParseDefenses(), EndsConcentration(), TestEndsConcentration(), applyCondOps(), changeCharacterTx() (+12 more)

### Community 119 - "facetOption"
Cohesion: 0.16
Nodes (11): hrefQuery(), TestCompendiumSummary(), TestFacetGroupsClear(), TestFacetGroupsNoClearWhenNothingPicked(), TestFacetOptsKeepStalePick(), TestKindOptionsAll(), compendiumSummary(), facetLineChips() (+3 more)

### Community 123 - ".resolvePick"
Cohesion: 0.15
Nodes (5): joinPath(), DisplaySrc(), JoinQRSrc(), displayFile, displayPick

### Community 124 - "CN"
Cohesion: 0.05
Nodes (70): ContentProps, DescriptionProps, HeaderProps, MediaProps, MediaVariant, Props, TitleProps, Entity (+62 more)

### Community 125 - "TakeHomeFile"
Cohesion: 0.13
Nodes (16): CharacterFile, TakeHomeFile, readLimited(), parseCharacterFile(), checkFileContent(), fileSheets(), applyRenames(), tableSources() (+8 more)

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
Cohesion: 0.13
Nodes (20): Entry, fixture, fixtures, normalizer, o5eProperty, TestOpen5eHabitats(), TestOpen5eMastery(), TestUnflattenTable() (+12 more)

### Community 135 - "Queries"
Cohesion: 0.04
Nodes (67): HomeManifest, TakeHomeCampaign, TakeHomeManifest, Queries, Character, GetNewCharacterByTokenRow, Campaign(), CharacterFileName() (+59 more)

### Community 136 - "cert.go"
Cohesion: 0.11
Nodes (18): Fingerprint(), generate(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname(), TestKeyFileIsPrivate() (+10 more)

### Community 139 - "tabs_templ.go"
Cohesion: 0.09
Nodes (48): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+40 more)

### Community 140 - ".Entry"
Cohesion: 0.08
Nodes (30): HomebrewOwner, MonsterAction, addEntry(), setStat(), MonsterData, ValidKind(), TestTokensReadAsLabels(), HomebrewInput (+22 more)

### Community 141 - "Campaign"
Cohesion: 0.08
Nodes (15): ListAttachmentFilesRow, Campaign, attachmentRefs(), fresh(), inCampaign(), formIntQuery(), lanHostname(), shortHost() (+7 more)

### Community 142 - "facetPicked"
Cohesion: 0.24
Nodes (10): renderFragment(), TestCompendiumBrowseHasShell(), TestCompendiumSearchSlots(), facetBody(), facetPicked(), facetSlots(), facetBodyID(), facetKeys() (+2 more)

### Community 143 - "run.sh"
Cohesion: 0.49
Nodes (9): alive(), claim(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged() (+1 more)

### Community 145 - "Userf"
Cohesion: 0.09
Nodes (11): UserError, Userf(), cloneHomeCampaign(), homeName(), newHomeIDMaps(), TestHomeName(), formErrors(), nextStep() (+3 more)

### Community 147 - "github.com/gin-gonic/gin.HandlerFunc"
Cohesion: 0.18
Nodes (5): RequireAdmin(), assetETags(), immutableAsset(), sameOriginOnly(), useValidateTag()

### Community 148 - "main"
Cohesion: 0.14
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 150 - "popover_templ.go"
Cohesion: 0.13
Nodes (23): Field, Description(), Header(), state(), Title(), Trigger(), triggerID(), combatCondition() (+15 more)

### Community 157 - ".pick"
Cohesion: 0.14
Nodes (14): newDisplayFixture(), TestDisplayFollowsImage(), TestDisplayLiveState(), TestDisplayPick(), TestDisplayPublic(), loadSettings(), saveSettings(), TestSettingsFile() (+6 more)

### Community 165 - "ClassData"
Cohesion: 0.12
Nodes (15): ClassFeature, EquipmentItem, EquipmentOptions(), EquipmentOption, TestEquipmentOptions(), ClassData, dnd5eFeatures(), feature() (+7 more)

### Community 175 - "blockMenu"
Cohesion: 0.17
Nodes (20): ListEntityFieldBacklinksRow, ListBacklinksRow, EntityDetail(), entityForm(), EntityPage(), npcMentions(), EntityView, OrderedFieldKeys() (+12 more)

### Community 176 - ".renderCompendium"
Cohesion: 0.24
Nodes (4): CountCompendiumRow, browsePageSize(), TestBrowsePageSize(), CopyKey()

### Community 177 - "Pending"
Cohesion: 0.16
Nodes (4): PendingState, randomID(), Pending, PendingKind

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
Cohesion: 0.17
Nodes (19): rawBook, bookGroup(), fetchBooks(), FiveToolsBooks(), Book, ImportedFiveTools(), normalizeBooks(), readBooks() (+11 more)

### Community 185 - "sourceUsers"
Cohesion: 0.38
Nodes (4): RemoveSourceDir(), TestRemoveSourceDir(), sourceInUseMsg(), sourceUsers()

### Community 187 - "alert_templ.go"
Cohesion: 0.19
Nodes (14): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+6 more)

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 189 - ".blockFor"
Cohesion: 0.31
Nodes (3): GetBlockRow, blockAccessLevel, stepsPayload

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 192 - "ImportView"
Cohesion: 0.09
Nodes (28): imageSource(), nullString(), buildReview(), categoryKey(), cell(), columnOverview(), guessMapping(), headerScore() (+20 more)

### Community 193 - "ParseFiveTools"
Cohesion: 0.12
Nodes (20): ftCopyRef, ftRec, habitatsFrom(), FiveToolsImages(), ftCopyTargets(), ftDecode(), ftRecords(), TestFiveToolsCopy() (+12 more)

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

### Community 199 - "PendingRequests"
Cohesion: 0.38
Nodes (9): campaignLink(), PendingRequests(), PendingGroup, bringBackCard(), newCharacterCard(), RejectURL(), BringBackNotice, NewCharacterNotice (+1 more)

### Community 200 - "tasks"
Cohesion: 0.08
Nodes (24): cmds, cmds, desc, cmds, desc, cmds, internal, cmds (+16 more)

### Community 201 - "sourcesEnv"
Cohesion: 0.28
Nodes (7): testEnv, sourcesEnv(), TestCampaignSourcePicks(), TestCampaignSourcesSet(), TestCompendiumAddresses(), TestSourceOverlap(), TestSubclassPickBySlug()

### Community 203 - "seed"
Cohesion: 0.67
Nodes (3): cmds, desc, seed

### Community 204 - "RosterCharacter"
Cohesion: 0.39
Nodes (5): devicesWhere(), deviceLabel(), rosterHP(), Device, RosterCharacter

### Community 205 - "run:before"
Cohesion: 0.67
Nodes (3): cmds, desc, run:before

### Community 206 - "collapsible.js"
Cohesion: 0.52
Nodes (6): apply(), isTrigger(), panelFor(), setOpen(), toggle(), triggerOf()

### Community 209 - "dev:migrations"
Cohesion: 0.50
Nodes (4): cmds, method, sources, dev:migrations

### Community 211 - "ReadPicks"
Cohesion: 0.32
Nodes (3): FacetDefs(), Picks, KindFacets()

### Community 212 - "errBodyWriter"
Cohesion: 0.43
Nodes (3): errorText(), TestErrorText(), errBodyWriter

### Community 213 - "CustomMod"
Cohesion: 0.07
Nodes (32): FeatureEffects, TestArmorGrants(), parseFeatureSet(), parseUses(), AddFeat(), armorCondition(), columnInts(), ParseEffects() (+24 more)

### Community 215 - "describe"
Cohesion: 0.29
Nodes (7): addedRemoved(), describe(), diffNames(), itemNames(), orNone(), spellNames(), wornName()

### Community 216 - "EffectFieldsURL"
Cohesion: 0.33
Nodes (4): EffectFieldsURL(), EffectID(), effectQuery(), EffectTarget

### Community 217 - "buildMigratedDB"
Cohesion: 0.50
Nodes (3): TestMain(), buildMigratedDB(), TestMain()

### Community 218 - "Kind"
Cohesion: 0.33
Nodes (4): Kind, ManifestKind(), checkFileSources(), TestCheckFileSources()

### Community 220 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 226 - "Character"
Cohesion: 0.05
Nodes (51): ListCharacterImagesRow, NoteBlock, NoteKind, TakeHomeBlock, TakeHomeBlockFile, TakeHomeEntry, TakeHomeNote, attachmentNeeded() (+43 more)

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 624 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **64 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Path()` connect `newTestEnv` to `compendium_templ.go`, `tooltip_templ.go`, `NewUserError`, `SheetView`, `Queries`, `tabs_templ.go`, `Who`, `Campaign`, `combobox_templ.go`, `perm.go`, `Userf`, `popover_templ.go`, `IfElse`, `github.com/a-h/templ.Attributes`, `CombatantView`, `TestBringBackAccept`, `.pick`, `NullID`, `Input`, `.homeFileAccept`, `Attachment`, `CampaignSources`, `blockMenu`, `HomeFileReview`, `testing.T`, `Encounter`, `Campaign`, `ImportView`, `github.com/gin-gonic/gin.Context`, `PendingRequests`, `sourcesEnv`, `ParseWiki`, `Store`, `Button`, `Player`, `EffectFieldsURL`, `newPlayerEnv`, `starterEnv`, `net/http/httptest.ResponseRecorder`, `select_templ.go`, `.q`, `.reports`, `.source`, `writer`, `.resolvePick`, `CN`?**
  _High betweenness centrality (0.052) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _46 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.141395201017003 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `Player`, `newTestEnv`, `Command`, `notes.js`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **Should `tooltip_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07686274509803921 - nodes in this community are weakly interconnected._
- **Why does `routePath()` connect `notes.js` to `testing.T`, `notes.js`, `BlockEditor`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._