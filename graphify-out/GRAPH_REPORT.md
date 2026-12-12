# Graph Report - gm-session-manager  (2026-12-12)

## Corpus Check
- 475 files · ~826,915 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 67 file(s) not represented in the graph (top: .templ 53, (none) 4, .css 4)

## Summary
- 6200 nodes · 33026 edges · 236 communities (170 shown, 66 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 2346 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1640ad84`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- Condition
- context.Context
- popover_templ.go
- createProvider
- Campaign
- SheetView
- combobox.js
- database/sql.NullInt64
- ftPrerequisite
- Button
- select.js
- Command
- GetImageRow
- SourcePriority
- floating_ui_dom.js
- Viewer
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- CompendiumView
- mirror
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
- IfElse
- storeSource
- Attachment
- composite.js
- viewerCtx
- encoding/json.RawMessage
- vendorjs/main.go
- facetPicked
- newTestEnv
- testing.T
- floating_focus_manager.js
- Release Workflow
- useListNavigation
- ParseWikidot
- shadcn-templ Config
- ParseArmorTraining
- golangci-lint Config
- .facetOpts
- .startRequest
- radiogroup.js
- Sheet
- .reports
- CustomMod
- sqlc Config
- github.com/gin-gonic/gin.Context
- report
- Claude Settings
- parseHP
- use_transition_status.js
- playwright
- .editEntity
- CompendiumEntry
- checkbox.js
- scoped
- switch.js
- app
- tabs.js
- portal.js
- useClick
- ParseWiki
- useFocus
- mark_others.js
- config.go
- Lint and Release Rules
- .renderCompendium
- Queries
- useTypeahead
- Player
- Validator Rule
- Go Module
- fields.js
- live.js
- internal_backdrop.js
- WornArmor
- mounted
- newPlayerEnv
- .q
- Who
- NewClient
- State
- ftBook
- notes.js
- BlockEditor
- errBodyWriter
- Input
- starterEnv
- monsterBody
- Hub
- findItem
- vars
- ListSharedWithRow
- condCommand
- CompendiumKind
- tooltip_templ.go
- net/http/httptest.ResponseRecorder
- task
- parseProf
- Before/after pairs
- env
- jsconfig.json
- open5e.go
- ReadPicks
- Userf
- cert.go
- IMPORT_LINK_ROW
- IMPORT_LINK_FIELD
- tabs_templ.go
- .Entry
- sourceUsers
- looseString
- run.sh
- MAX_SUB_BLOCKS
- parseRevive
- ASIError
- main
- shared.d.ts
- CMD_FIELD
- CONSOLE_LEVELS
- CONSOLE_MSG
- CONSOLE_PAGE
- CONSOLE_SIZE
- KEY
- MAX_STEP_BYTES
- MAX_STEPS
- MSG
- ROUTES
- SAFE_SCHEMES
- WIKILINK
- Store
- IMPORT_FILTER_ALL
- IMPORT_FILTER_CATEGORY
- IMPORT_FILTER_NONE
- IMPORT_FILTER_STATUS
- IMPORT_ROWS_FIELD
- IMPORT_STATUS_ANY
- IMPORT_STATUS_BROKEN
- IMPORT_STATUS_TICKED
- IMPORT_STATUS_UNTICKED
- .source
- App
- EntityView
- Browser check
- dev:changed
- release.sh
- fmt
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- Book
- IMPORT_CAT_SOURCE
- dev:build
- github.com/gin-gonic/gin.HandlerFunc
- build.sh
- before
- net/url.Values
- github.com/a-h/templ.Component
- dev:generate
- Visibility
- experiments
- update_test.go
- use_collapsible_panel.js
- Encounter
- tasks
- planBringBack
- lint.sh
- seed
- .resolvePick
- run:before
- collapsible.js
- IMPORT_CAT_TARGET
- fmt.sh
- dev:migrations
- gofiles.sh
- writer
- parseMod
- Pending
- .deleteUnused
- alert_templ.go
- db/CLAUDE.md
- IMPORT_STATUS_SHARED
- takehome.go
- GetImageRow
- IMPORT_NOT_SAVED
- BuilderPickItems
- run:player
- run:test
- SourceIssue
- setup.sh
- start.sh
- countWriter
- core/CLAUDE.md
- sourceUsedError
- parseMastery
- deploy:update
- lastTopLevelColon
- prepare
- release
- run
- run:test-player

## God Nodes (most connected - your core abstractions)
1. `Path()` - 370 edges
2. `newTestEnv()` - 223 edges
3. `Button()` - 150 edges
4. `Sheet` - 141 edges
5. `CN()` - 122 edges
6. `NullID()` - 114 edges
7. `SheetView` - 107 edges
8. `Queries` - 102 edges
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

## Communities (236 total, 66 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.14
Nodes (64): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+56 more)

### Community 1 - "Condition"
Cohesion: 0.07
Nodes (21): Defense, Condition, CreateConditionParams, ParseDefenses(), TestMalformedEffectSkipped(), slugsOf(), combatantDefenses(), effectName() (+13 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (94): keepAwake(), ListImageCharactersRow, CountSharedBySourceRow, ListImageEntitiesRow, CompendiumSource, LevelUp, SearchReadableBlocksRow, CreateCombatantParams (+86 more)

### Community 3 - "popover_templ.go"
Cohesion: 0.11
Nodes (27): Content(), Description(), Header(), Popover(), state(), Title(), Trigger(), triggerID() (+19 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "Campaign"
Cohesion: 0.07
Nodes (27): What to check, Campaign, compendiumBack(), compendiumPath(), pathCampaign(), viewerCampaign(), fiveToolsBack(), netErrMsg() (+19 more)

### Community 6 - "SheetView"
Cohesion: 0.04
Nodes (96): Coins, Slot, Signed(), Variant, Action(), Card(), Content(), Description() (+88 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "database/sql.NullInt64"
Cohesion: 0.02
Nodes (58): ListImagesRow, Note, NoteBlock, ListHomeCharactersRow, EncounterStatus, NoteKind, nullID(), imageSource() (+50 more)

### Community 9 - "ftPrerequisite"
Cohesion: 0.11
Nodes (17): ArmorData, ftClassFeature, ftClassRefs, ftItem, o5eArmor, ftArmor(), ftBonus(), ftCode() (+9 more)

### Community 10 - "Button"
Cohesion: 0.07
Nodes (68): ContentProps, ctxKey, ctxState, DescriptionProps, FooterProps, HeaderProps, OverlayProps, PortalProps (+60 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "Command"
Cohesion: 0.18
Nodes (10): Effects, parseFeature(), parseSet(), parseSpell(), Command, Env, NewCommand(), SizeNamed() (+2 more)

### Community 13 - "GetImageRow"
Cohesion: 0.14
Nodes (6): CanReadImage(), ImageLook, TestCanReadImage(), ensureCategory(), seenBy(), imageGate

### Community 14 - "SourcePriority"
Cohesion: 0.18
Nodes (18): CountEntriesBySourceRow, Empty(), lostDot(), sourceCountLink(), SourcePriority(), SourcePriorityLive(), entryCountClass(), entryCountText() (+10 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "Viewer"
Cohesion: 0.07
Nodes (40): ListCombatantsRow, internal/perm, NewLook(), VisibleEntity(), VisibleLooks(), CanAddEffect(), CanChangeSubclass(), CanCharacter() (+32 more)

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
Cohesion: 0.14
Nodes (17): ListHomebrewLinksRow, TestCompendiumSummary(), TestHrefKeepsPicksOfSelectedKinds(), CompendiumBrowse(), compendiumClear(), compendiumFilterCount(), compendiumQState(), CompendiumResults() (+9 more)

### Community 21 - "mirror"
Cohesion: 0.16
Nodes (15): bookWriter, mirror, bookFolder(), CleanDownloads(), downloadBook(), fetchJSON(), filterDoc(), filterSource() (+7 more)

### Community 22 - "notes.js"
Cohesion: 0.12
Nodes (22): nodeActions(), openWeb(), closeMenu(), imagesIn(), imageSrc(), isGM(), isImage(), KEEP_IMAGES (+14 more)

### Community 23 - "WizardView"
Cohesion: 0.09
Nodes (45): Props, SpellColumn(), Checkbox(), initialChecked(), Label(), ctxCampaign(), FiveToolsPicker(), CheckField() (+37 more)

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (170): Props, Size, ActionProps, ContentProps, DescriptionProps, FooterProps, HeaderProps, Props (+162 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "handoff"
Cohesion: 0.23
Nodes (3): closeServers(), removeFile(), handoff

### Community 28 - "CombatantView"
Cohesion: 0.10
Nodes (38): Props, Variant, Badge(), badgeClasses(), addCombatantForm(), addCombatants(), beingBadge(), combatantChip() (+30 more)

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
Cohesion: 0.06
Nodes (60): DeathSaves, passTurn(), stepTurn(), TestCombatantNamesFollowSource(), TestEncounterTransitions(), TestMonsterPortrait(), NoteHeld(), NullID() (+52 more)

### Community 34 - "takehome_test.go"
Cohesion: 0.12
Nodes (32): TakeHomeFile, readLimited(), ReadTakeHome(), effectsTakeHome(), plainTakeHome(), rewriteZip(), sampleBringBack(), sampleFallback() (+24 more)

### Community 35 - "command.js"
Cohesion: 0.18
Nodes (24): activateItem(), commandScore(), commandScoreInner(), filterItems(), findNextSibling(), findPreviousSibling(), formatInput(), getSelectedItem() (+16 more)

### Community 36 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 37 - "planSwitch"
Cohesion: 0.09
Nodes (16): featureSwitch, ftRaceAbility(), Pin, featureNames(), SubclassRef, SwitchFeature, SwitchPlan, PlanSourceSwitch() (+8 more)

### Community 38 - "ParseAidedd"
Cohesion: 0.20
Nodes (19): abilityMod(), ParseAidedd(), statLabel(), textLines(), firstInt(), TestParseAidedd(), ParsePlainPage(), attr() (+11 more)

### Community 39 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 40 - "CampaignSources"
Cohesion: 0.11
Nodes (22): Separator(), campaignSourceRow(), CampaignSources(), CampaignSourcesLive(), sourceGroupButton(), CampaignSourcesView, sourceRowTitle(), CompendiumBase() (+14 more)

### Community 41 - "IfElse"
Cohesion: 0.05
Nodes (101): SeedHabitats(), ListEntryCopiesRow, ListMonstersByNameRow, Habitat, UI conventions, Content(), Description(), Empty() (+93 more)

### Community 42 - "storeSource"
Cohesion: 0.10
Nodes (25): Source, sourceFormat, TestStoreSourceRollsBackOnAfterSave(), FiveToolsImages(), parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets() (+17 more)

### Community 43 - "Attachment"
Cohesion: 0.10
Nodes (8): Attachment, csvSource(), parseCSV(), TestGuessMapping(), saveSniffed(), CreateAttachmentParams, capReader, hookReader

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.21
Nodes (7): CanAddSources(), NotFoundIsNil(), parseLiveKey(), liveKey, liveKind, liveView, viewerCtx

### Community 46 - "encoding/json.RawMessage"
Cohesion: 0.07
Nodes (44): ftClass, ftCopyRef, ftEntry, ftFeat, ftModOp, ftMonster, ftNamed, ftRace (+36 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.11
Nodes (30): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+22 more)

### Community 48 - "facetPicked"
Cohesion: 0.12
Nodes (20): FacetDefs(), KindFacets(), hrefQuery(), renderFragment(), TestCompendiumBrowseHasShell(), TestCompendiumSearchSlots(), TestFacetGroupsClear(), TestFacetGroupsNoClearWhenNothingPicked() (+12 more)

### Community 49 - "newTestEnv"
Cohesion: 0.03
Nodes (133): TestRealSource(), Import(), TestUpgradeSheet(), ParseSheet(), TestMarkdown(), ImageVersion(), Path(), TestPath() (+125 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (150): TestNamesMatchGo(), TestDecode(), TestFiveToolsBooks(), serveOpen5e(), TestDownloadOpen5e(), TestDownloadOpen5eBadName(), TestDownloadOpen5eFailureKeepsOld(), writeSRD() (+142 more)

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
Cohesion: 0.07
Nodes (35): block, ClassFeature, Site, CoreTraits(), TestCoreTraits(), ClassData, TestFiveToolsCoreTraitsShapes(), fiveToolsPage() (+27 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseArmorTraining"
Cohesion: 0.27
Nodes (9): ftProfTexts(), ftSkillNames(), armorGrants(), ArmorKindNamed(), armorKinds(), ArmorTrainingText(), ParseArmorTraining(), TestArmorTrainingTextReadsBack() (+1 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - ".facetOpts"
Cohesion: 0.14
Nodes (19): facetCond, FacetMatch, Facet, CountFacetValuesRow, testFacet(), TestFacetDomainsHaveColors(), TestFacetOptions(), TestFacetTallyWords() (+11 more)

### Community 59 - ".startRequest"
Cohesion: 0.18
Nodes (6): formIntQuery(), lanHostname(), shortHost(), userAgentSummary(), TestShortHost(), visitorOnly()

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "Sheet"
Cohesion: 0.03
Nodes (112): LevelUpChoice, internal/compendium, Cantrips(), firstTable(), LevelSpells(), OptionPrerequisite(), Options(), TestOptions() (+104 more)

### Community 62 - ".reports"
Cohesion: 0.16
Nodes (20): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+12 more)

### Community 63 - "CustomMod"
Cohesion: 0.03
Nodes (53): FeatureEffects, Part, Skill, ItemData, TestArmorGrants(), parseFeatureSet(), parseUses(), TestCustomMods() (+45 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "github.com/gin-gonic/gin.Context"
Cohesion: 0.03
Nodes (19): FromContext(), CollectHeld(), Redirect(), browserName(), TestUserAgent(), homebrewTabURL(), deviceKey(), sessionKey() (+11 more)

### Community 66 - "report"
Cohesion: 0.09
Nodes (16): firstLine(), folderName(), mdCell(), mdLinkText(), oneLine(), parseConsole(), reportNames(), saveScreenshot() (+8 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "parseHP"
Cohesion: 0.23
Nodes (10): Amount, parseCoin(), CritDamage(), Damage(), parseDamage(), parseHP(), parseTemp(), Set() (+2 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - ".editEntity"
Cohesion: 0.09
Nodes (12): Entity, LinkTarget, Fields, ParseFields(), entityTopics(), saveFieldLinks(), linkTarget(), SetEntityCurrentImageParams (+4 more)

### Community 72 - "CompendiumEntry"
Cohesion: 0.07
Nodes (19): SkillChoice(), TestSkillChoice(), DecodeData(), CompendiumEntry, hbEntry(), hbRow(), TestPlanHomebrew(), classSkillPick() (+11 more)

### Community 73 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 74 - "scoped"
Cohesion: 0.22
Nodes (14): parseInspiration(), parseShield(), parseDeathSave(), parseMaxHP(), init(), parseSource(), parseHitDie(), parsePact() (+6 more)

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
Nodes (10): wikiLink(), wikiText(), CompendiumRefs(), ParseWiki(), ReplaceCompendiumLinks(), TestParseWiki(), TestReplaceCompendiumLinks(), WikiLinks() (+2 more)

### Community 81 - "useFocus"
Cohesion: 0.43
Nodes (6): isInsideEnabledTrigger(), matchesFocusVisible(), useFocus(), onBlur(), onFocus(), resetBlockedFocus()

### Community 82 - "mark_others.js"
Cohesion: 0.52
Nodes (6): applyAttributeToOthers(), buildKeepSet(), collectOutsideElements(), correctElements(), markOthers(), unwrapHost()

### Community 83 - "config.go"
Cohesion: 0.18
Nodes (14): parseFlags(), TestParseFlags(), Config, lookupFunc, describe(), fromLookup(), Load(), newValidator() (+6 more)

### Community 85 - ".renderCompendium"
Cohesion: 0.19
Nodes (6): CountCompendiumRow, browsePageSize(), TestBrowsePageSize(), CompendiumURL(), ImportNotice, CopyKey()

### Community 86 - "Queries"
Cohesion: 0.04
Nodes (60): Queries, Character, GetNewCharacterByTokenRow, SourceRef, EndsConcentration(), TestEndsConcentration(), NewUserError(), linkEntityLook() (+52 more)

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.07
Nodes (39): Player(), TestCanAddSources(), TestCanRemoveCondition(), BenchmarkCompendiumFacets(), BenchmarkCompendiumList(), BenchmarkEncounterState(), BenchmarkImportReview(), BenchmarkSheetState() (+31 more)

### Community 96 - "fields.js"
Cohesion: 0.26
Nodes (14): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+6 more)

### Community 98 - "live.js"
Cohesion: 0.32
Nodes (5): bindings(), keepState(), reload(), roots(), within()

### Community 100 - "WornArmor"
Cohesion: 0.16
Nodes (11): EquipmentItem, EquipmentOptions(), EquipmentOption, TestEquipmentOptions(), TestFiveToolsClasses(), ArmorEffect(), WornArmor, applyEquipment() (+3 more)

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.07
Nodes (51): TestDeleteRestoreImport(), eventually(), testEnv, phoneGet(), phoneUpload(), TestAtHomeNoteRules(), TestBringBack(), TestHandoffExpiresAndReplaces() (+43 more)

### Community 103 - ".q"
Cohesion: 0.08
Nodes (31): internal/web, Tests, testEnv, mustJSON(), pendingSecret(), TestBlockDocGone(), TestClaimNeedsApproval(), TestCollabConflict() (+23 more)

### Community 104 - "Who"
Cohesion: 0.12
Nodes (6): Handlers, App, Who, downloadNames(), SwitcherResults(), LinkItem

### Community 105 - "NewClient"
Cohesion: 0.21
Nodes (21): New(), NewClient(), drain(), TestApprovedSurvivesDisconnect(), TestCatchUp(), TestCloseSessionAndCharacter(), TestCompendiumReachesEveryCampaign(), TestDeviceAnnouncements() (+13 more)

### Community 106 - "State"
Cohesion: 0.08
Nodes (15): heldTopics, countingHandler, event, fakeHandler, patchMessage, stateHandler, viewPatch, Topic (+7 more)

### Community 107 - "ftBook"
Cohesion: 0.12
Nodes (25): ftBook, ftDistance, ftRec, each(), ftAmount(), ftBaseKey(), ftCastingTime(), ftCopyTargets() (+17 more)

### Community 108 - "notes.js"
Cohesion: 0.09
Nodes (9): ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, json(), links(), randomID(), sync() (+1 more)

### Community 111 - "errBodyWriter"
Cohesion: 0.43
Nodes (3): errorText(), TestErrorText(), errBodyWriter

### Community 112 - "Input"
Cohesion: 0.04
Nodes (80): ImageCategory, Defenses, CanUsePreset(), TestCanUsePreset(), Content(), Group(), initialValue(), Item() (+72 more)

### Community 113 - "starterEnv"
Cohesion: 0.29
Nodes (10): testEnv, pickerTicks(), serveStarterSets(), starterEnv(), TestImportsTickFromCampaignOnly(), TestPartialDownloadTicks(), TestPickerKeepsJobTicks(), TestSourcesCardStarterSets() (+2 more)

### Community 114 - "monsterBody"
Cohesion: 0.14
Nodes (26): Markdown(), classBadges(), rowBadges(), TestRowFigure(), alignmentColor(), compendiumFindURL(), crText(), levelsText() (+18 more)

### Community 115 - "Hub"
Cohesion: 0.14
Nodes (7): ClientInfo, goneDevice, Handler, message, Client, Hub, isDevice()

### Community 116 - "findItem"
Cohesion: 0.29
Nodes (6): findItem(), parseArmor(), parseItem(), parseWeapon(), SaveWeapon(), ensureItem()

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 119 - "condCommand"
Cohesion: 0.25
Nodes (9): CondOpKind, CondOp, condCommand(), conditionSlug(), parseConcentrate(), parseCondition(), parseExhaustion(), parseToggle() (+1 more)

### Community 123 - "CompendiumKind"
Cohesion: 0.06
Nodes (21): dataFor(), ListHomebrewByOwnerRow, ListHomebrewRow, CompendiumKind, CountSharedByKindParams, CountSharedByKindRow, ListCompendiumByKindParams, ListCompendiumByKindRow (+13 more)

### Community 124 - "tooltip_templ.go"
Cohesion: 0.11
Nodes (34): SearchCompendiumRow, Content(), DisableTrigger(), state(), Tooltip(), Trigger(), ConditionTip(), importRows() (+26 more)

### Community 125 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.06
Nodes (42): fixture, tokens, loopbackHostOnly(), main(), run(), TestLoopbackHostOnly(), heroInitiative(), lastID() (+34 more)

### Community 127 - "task"
Cohesion: 0.22
Nodes (11): cmds, desc, env, cmds, desc, env, task, APP (+3 more)

### Community 128 - "parseProf"
Cohesion: 0.25
Nodes (4): armorSourceKey(), parseProf(), parseProfSet(), setIn()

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
Nodes (22): Entry, fixture, fixtures, normalizer, o5eProperty, TestOpen5eHabitats(), TestOpen5eMastery(), TestUnflattenTable() (+14 more)

### Community 134 - "ReadPicks"
Cohesion: 0.38
Nodes (3): Picks, ReadPicks(), TestReadPicks()

### Community 135 - "Userf"
Cohesion: 0.06
Nodes (35): CharacterFile, TakeHomeSource, UserError, Userf(), parseCharacterFile(), checkFileContent(), cloneHomeCampaign(), fileSheets() (+27 more)

### Community 136 - "cert.go"
Cohesion: 0.06
Nodes (24): keepAwake(), Fingerprint(), generate(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname() (+16 more)

### Community 139 - "tabs_templ.go"
Cohesion: 0.12
Nodes (34): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+26 more)

### Community 140 - ".Entry"
Cohesion: 0.09
Nodes (29): HomebrewOwner, MonsterAction, addEntry(), setStat(), MonsterData, ValidKind(), TestTokensReadAsLabels(), HomebrewInput (+21 more)

### Community 141 - "sourceUsers"
Cohesion: 0.38
Nodes (4): RemoveSourceDir(), TestRemoveSourceDir(), sourceInUseMsg(), sourceUsers()

### Community 142 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 143 - "run.sh"
Cohesion: 0.49
Nodes (9): alive(), claim(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged() (+1 more)

### Community 148 - "main"
Cohesion: 0.14
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 165 - "Store"
Cohesion: 0.04
Nodes (75): linkTarget, migration, TestMain(), copySource(), importOnce(), newStore(), TestHomebrew(), TestImportIsIdempotent() (+67 more)

### Community 175 - ".source"
Cohesion: 0.10
Nodes (21): TestFetchFiveToolsPage(), FetchPage(), ParsePageURL(), TestParsePageURL(), UpsertCompendiumEntryParams, testEnv, TestEntryAlsoInAndCrossRefs(), TestFiveToolsGMOnly() (+13 more)

### Community 176 - "App"
Cohesion: 0.13
Nodes (6): sentText(), TestSentText(), App, fiveToolsJob, reqEntry, reqLog

### Community 177 - "EntityView"
Cohesion: 0.10
Nodes (29): ListEntityFieldBacklinksRow, ListBacklinksRow, Entity, Look, attrString(), generateSVG(), getIconContent(), Props (+21 more)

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
Cohesion: 0.08
Nodes (35): rawBook, bookGroup(), DownloadFiveTools(), fetchBooks(), FiveTools2024Set(), FiveToolsBooks(), Book, ImportedFiveTools() (+27 more)

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 189 - "github.com/gin-gonic/gin.HandlerFunc"
Cohesion: 0.13
Nodes (7): IsLoopback(), TestIsLoopback(), RequireAdmin(), assetETags(), immutableAsset(), sameOriginOnly(), useValidateTag()

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 192 - "net/url.Values"
Cohesion: 0.09
Nodes (27): buildReview(), categoryKey(), cell(), columnOverview(), guessMapping(), headerScore(), httpHost(), isHTTPLink() (+19 more)

### Community 193 - "github.com/a-h/templ.Component"
Cohesion: 0.06
Nodes (81): Field, Combobox(), Content(), Item(), List(), Command(), Group(), Description() (+73 more)

### Community 194 - "dev:generate"
Cohesion: 0.29
Nodes (7): cmd, if, cmds, generates, internal, sources, dev:generate

### Community 195 - "Visibility"
Cohesion: 0.06
Nodes (33): ListCharacterNamesRow, GetBlockRow, Visibility, BlockVisibilities(), CanEditBlock(), CanManageBlock(), CanManageNote(), CanReadAttachment() (+25 more)

### Community 197 - "update_test.go"
Cohesion: 0.22
Nodes (13): openBrowser(), TestUpdateHandsOverToMain(), normalize(), TestNormalize(), commitAll(), git(), newCheckout(), readFile() (+5 more)

### Community 198 - "use_collapsible_panel.js"
Cohesion: 0.53
Nodes (8): close(), getAnimationType(), getDimensions(), measureWithoutLayoutStyles(), mount(), open(), setDimensions(), statusOf()

### Community 199 - "Encounter"
Cohesion: 0.14
Nodes (7): Combatant, Encounter, combatantRow(), uniqueName(), FormInt(), sheetArmorClass(), CreateEncounterParams

### Community 200 - "tasks"
Cohesion: 0.11
Nodes (19): cmds, cmds, desc, cmds, desc, cmds, desc, silent (+11 more)

### Community 201 - "planBringBack"
Cohesion: 0.10
Nodes (30): sheetMap, addedRemoved(), describe(), diffNames(), finish(), GroupDiff, GroupLabel(), itemNames() (+22 more)

### Community 203 - "seed"
Cohesion: 0.67
Nodes (3): cmds, desc, seed

### Community 204 - ".resolvePick"
Cohesion: 0.14
Nodes (8): joinPath(), DisplayPage(), DisplaySrc(), DisplayView, JoinQRSrc(), WS, displayFile, displayPick

### Community 205 - "run:before"
Cohesion: 0.67
Nodes (3): cmds, desc, run:before

### Community 206 - "collapsible.js"
Cohesion: 0.52
Nodes (6): apply(), isTrigger(), panelFor(), setOpen(), toggle(), triggerOf()

### Community 209 - "dev:migrations"
Cohesion: 0.50
Nodes (4): cmds, method, sources, dev:migrations

### Community 212 - "writer"
Cohesion: 0.31
Nodes (8): Links, pmMark, pmNode, writer, applyMarks(), escape(), Markdown(), plain()

### Community 213 - "parseMod"
Cohesion: 0.40
Nodes (5): findMod(), newMod(), parseMod(), IsModTarget(), modRows()

### Community 216 - "Pending"
Cohesion: 0.15
Nodes (4): PendingState, randomID(), Pending, PendingKind

### Community 217 - ".deleteUnused"
Cohesion: 0.23
Nodes (5): ListAttachmentFilesRow, attachmentRefs(), fresh(), inCampaign(), FileUse

### Community 218 - "alert_templ.go"
Cohesion: 0.06
Nodes (45): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+37 more)

### Community 226 - "takehome.go"
Cohesion: 0.03
Nodes (105): HomeManifest, TakeHomeBaseCharacter, TakeHomeCampaign, TakeHomeFallback, TakeHomeLevelUp, TakeHomeManifest, ListCharacterImagesRow, EffectPreset (+97 more)

### Community 227 - "GetImageRow"
Cohesion: 0.09
Nodes (22): GetImageRow, indexAbilityName(), SpellMods(), checkMods(), modPairs(), TestSpellMods(), TestSpellModsSlot(), newDisplayFixture() (+14 more)

### Community 230 - "BuilderPickItems"
Cohesion: 0.31
Nodes (4): Completions(), BuilderPickItems(), pickURL(), BuilderPick

### Community 232 - "run:player"
Cohesion: 0.67
Nodes (3): cmds, desc, run:player

### Community 233 - "run:test"
Cohesion: 0.67
Nodes (3): cmds, desc, run:test

### Community 234 - "SourceIssue"
Cohesion: 0.47
Nodes (4): sourceIssue(), SourceCopy, SourceIssue, sheetRef

### Community 241 - "parseMastery"
Cohesion: 0.40
Nodes (4): parseMastery(), TestWeaponKind(), WeaponKind(), TestMastersWithBase()

### Community 244 - "deploy:update"
Cohesion: 0.50
Nodes (4): cmds, desc, prompt, deploy:update

### Community 245 - "lastTopLevelColon"
Cohesion: 0.67
Nodes (3): lastTopLevelColon(), twImportantToV3(), twImportantToV4()

### Community 250 - "prepare"
Cohesion: 0.67
Nodes (3): cmds, internal, prepare

### Community 251 - "release"
Cohesion: 0.67
Nodes (3): cmds, desc, release

### Community 252 - "run"
Cohesion: 0.67
Nodes (3): cmds, desc, run

### Community 253 - "run:test-player"
Cohesion: 0.67
Nodes (3): cmds, desc, run:test-player

## Knowledge Gaps
- **46 isolated node(s):** `npx`, `@playwright/mcp`, `DATA_DIR`, `gm-session-manager`, `testEnv` (+41 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 628 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **66 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Path()` connect `newTestEnv` to `compendium_templ.go`, `popover_templ.go`, `Campaign`, `SheetView`, `Userf`, `Button`, `tabs_templ.go`, `GetImageRow`, `Viewer`, `WizardView`, `github.com/a-h/templ.Attributes`, `CombatantView`, `TestBringBackAccept`, `NullID`, `Store`, `CampaignSources`, `IfElse`, `Attachment`, `.source`, `EntityView`, `testing.T`, `Sheet`, `.reports`, `net/url.Values`, `github.com/gin-gonic/gin.Context`, `github.com/a-h/templ.Component`, `.resolvePick`, `ParseWiki`, `writer`, `Queries`, `Player`, `.deleteUnused`, `alert_templ.go`, `GetImageRow`, `newPlayerEnv`, `.q`, `BuilderPickItems`, `Who`, `Input`, `starterEnv`, `monsterBody`, `tooltip_templ.go`, `net/http/httptest.ResponseRecorder`?**
  _High betweenness centrality (0.044) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _46 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.14380786429576134 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `newTestEnv`, `scoped`, `notes.js`, `.q`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `Condition` be split into smaller, more focused modules?**
  _Cohesion score 0.07196969696969698 - nodes in this community are weakly interconnected._
- **Why does `routePath()` connect `notes.js` to `testing.T`, `notes.js`, `BlockEditor`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._