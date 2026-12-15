# Graph Report - gm-session-manager  (2026-12-15)

## Corpus Check
- 478 files · ~829,235 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 67 file(s) not represented in the graph (top: .templ 53, (none) 4, .css 4)

## Summary
- 6230 nodes · 33106 edges · 231 communities (165 shown, 66 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 2349 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `da8c7af9`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- EffectEnd
- context.Context
- Condition
- createProvider
- popover_templ.go
- SheetView
- combobox.js
- github.com/a-h/templ.Component
- ftPrerequisite
- Input
- select.js
- Command
- GetImageRow
- CompendiumPath
- floating_ui_dom.js
- .q
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- CompendiumView
- run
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
- names
- ParseAidedd
- tooltip.js
- Campaign
- github.com/a-h/templ.Component
- Parse
- Attachment
- composite.js
- viewerCtx
- encoding/json.RawMessage
- vendorjs/main.go
- CompendiumKind
- newTestEnv
- testing.T
- floating_focus_manager.js
- Release Workflow
- useListNavigation
- NewSheet
- shadcn-templ Config
- ParseArmorTraining
- golangci-lint Config
- .facetOpts
- Topic
- radiogroup.js
- Sheet
- .reports
- Sheet
- sqlc Config
- github.com/gin-gonic/gin.Context
- FromContext
- Claude Settings
- compendiumSummary
- use_transition_status.js
- playwright
- Entity
- Queries
- checkbox.js
- ftItemData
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
- State
- LinkTarget
- useTypeahead
- Player
- Validator Rule
- Go Module
- fields.js
- live.js
- internal_backdrop.js
- Who
- mounted
- newPlayerEnv
- TestTakeHomeDownload
- Site
- NewClient
- Client
- ftBook
- notes.js
- BlockEditor
- rosterCard
- ImportView
- TestLevelUpPushesTracker
- writer
- KindFacets
- Campaign
- vars
- .characterLook
- report
- SourceIssue
- tooltip_templ.go
- net/http/httptest.ResponseRecorder
- task
- ListSharedWithRow
- Before/after pairs
- env
- jsconfig.json
- open5e.go
- viewerCampaign
- NewUserError
- cert.go
- IMPORT_LINK_ROW
- IMPORT_LINK_FIELD
- tabs_templ.go
- .Entry
- Book
- looseString
- run.sh
- MAX_SUB_BLOCKS
- facetPicked
- .facetLineOf
- main
- ftRec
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
- Import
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
- time.Time
- Browser check
- dev:changed
- release.sh
- fmt
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- booksUsed
- IMPORT_CAT_SOURCE
- .fiveToolsView
- dev:build
- gzipWriter
- build.sh
- before
- net/url.Values
- checkTemplate
- dev:generate
- Viewer
- experiments
- update_test.go
- use_collapsible_panel.js
- .combatantHP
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
- refresh.sh
- Pending
- alert_templ.go
- db/CLAUDE.md
- IMPORT_STATUS_SHARED
- .pick
- IMPORT_NOT_SAVED
- run:player
- run:test
- setup.sh
- start.sh
- countWriter
- core/CLAUDE.md
- sourceUsedError
- deploy:update
- prepare
- release
- run
- run:test-player

## God Nodes (most connected - your core abstractions)
1. `Path()` - 369 edges
2. `newTestEnv()` - 224 edges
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

## Communities (231 total, 66 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.14
Nodes (64): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+56 more)

### Community 1 - "EffectEnd"
Cohesion: 0.03
Nodes (88): TakeHomeBaseCharacter, ListCharacterImagesRow, EffectPreset, EffectEnd, NoteKind, TakeHome, TakeHomeBase, TakeHomeBaseLook (+80 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (146): keepAwake(), ListImageCharactersRow, CountSharedBySourceRow, ListImageEntitiesRow, ListImagesRow, CompendiumSource, LevelUp, Note (+138 more)

### Community 3 - "Condition"
Cohesion: 0.04
Nodes (49): Defense, Condition, CreateConditionParams, ListCombatantsRow, TestDefenses(), Defenses, ParseDefenses(), EndsConcentration() (+41 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "popover_templ.go"
Cohesion: 0.08
Nodes (39): Field, UI conventions, Content(), Description(), Header(), Popover(), state(), Title() (+31 more)

### Community 6 - "SheetView"
Cohesion: 0.04
Nodes (113): Props, Size, Slot, Signed(), Button(), Variant, Variants(), Action() (+105 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "github.com/a-h/templ.Component"
Cohesion: 0.05
Nodes (107): ContentProps, ctxKey, ctxState, DescriptionProps, FooterProps, HeaderProps, OverlayProps, PortalProps (+99 more)

### Community 9 - "ftPrerequisite"
Cohesion: 0.22
Nodes (8): ftClassFeature, ftClassRefs, ftCode(), ftWeaponVariant(), TestFiveToolsWeaponVariant(), keepReferencedFeatures(), featuresSearchText(), ftFeatureKey()

### Community 10 - "Input"
Cohesion: 0.07
Nodes (57): Coins, Combobox(), Content(), Item(), List(), Description(), Field(), Label() (+49 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "Command"
Cohesion: 0.04
Nodes (74): Amount, CondOpKind, Effects, userText, Character, findMod(), newMod(), parseFeature() (+66 more)

### Community 13 - "GetImageRow"
Cohesion: 0.13
Nodes (10): GetImageRow, ImageVersion(), formIntQuery(), ensureCategory(), imageItem(), imageSource(), nullString(), TestImageEditorKeepsOtherChanges() (+2 more)

### Community 14 - "CompendiumPath"
Cohesion: 0.06
Nodes (56): CountEntriesBySourceRow, ListEntryCopiesRow, ListMonstersByNameRow, Habitat, Empty(), Body(), Cell(), Head() (+48 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - ".q"
Cohesion: 0.09
Nodes (30): TestSourceDeleteMany(), testEnv, mustJSON(), pendingSecret(), TestBlockDocGone(), TestClaimNeedsApproval(), TestCollabConflict(), TestCommandBuilder() (+22 more)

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
Cohesion: 0.15
Nodes (12): ListHomebrewLinksRow, TestHrefKeepsPicksOfSelectedKinds(), compendiumClear(), compendiumFilterCount(), compendiumQState(), CompendiumSearch(), facetBody(), facetLineChips() (+4 more)

### Community 21 - "run"
Cohesion: 0.05
Nodes (59): fixture, tokens, main(), run(), main(), run(), linkTarget, migration (+51 more)

### Community 22 - "notes.js"
Cohesion: 0.12
Nodes (22): nodeActions(), openWeb(), closeMenu(), imagesIn(), imageSrc(), isGM(), isImage(), KEEP_IMAGES (+14 more)

### Community 23 - "WizardView"
Cohesion: 0.10
Nodes (43): Props, SpellColumn(), Checkbox(), initialChecked(), Label(), initialValue(), Item(), RadioGroup() (+35 more)

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (199): ActionProps, ContentProps, DescriptionProps, FooterProps, HeaderProps, Props, Size, TitleProps (+191 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "handoff"
Cohesion: 0.16
Nodes (3): closeServers(), removeFile(), handoff

### Community 28 - "CombatantView"
Cohesion: 0.08
Nodes (44): Props, Variant, Badge(), badgeClasses(), addCombatantForm(), addCombatants(), beingBadge(), combatantChip() (+36 more)

### Community 29 - "TestBringBackAccept"
Cohesion: 0.14
Nodes (23): TakeHome, testEnv, mentionDoc(), newExtrasEnv(), TestBringBackAcceptExtras(), TestBringBackAcceptFiles(), TestBringBackStaleExtras(), TestNewCharacterFromGM() (+15 more)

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
Nodes (61): DeathSaves, TestCombatantNamesFollowSource(), TestEncounterTransitions(), TestMonsterPortrait(), NullID(), deathFix(), effectFix, TestDeathClearsConditions() (+53 more)

### Community 34 - "takehome_test.go"
Cohesion: 0.19
Nodes (29): ReadTakeHome(), effectsTakeHome(), plainTakeHome(), rewriteZip(), sampleBringBack(), sampleFallback(), sampleNewCharacter(), sampleStarter() (+21 more)

### Community 35 - "command.js"
Cohesion: 0.18
Nodes (24): activateItem(), commandScore(), commandScoreInner(), filterItems(), findNextSibling(), findPreviousSibling(), formatInput(), getSelectedItem() (+16 more)

### Community 36 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 37 - "names"
Cohesion: 0.33
Nodes (6): ftRaceAbility(), SwitchFeature, SwitchPlan, names(), TestPlanSourceSwitch(), SourcePreviewView

### Community 38 - "ParseAidedd"
Cohesion: 0.09
Nodes (36): block, ClassFeature, abilityMod(), ParseAidedd(), statLabel(), textLines(), ClassData, dnd5eFeatures() (+28 more)

### Community 39 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 40 - "Campaign"
Cohesion: 0.09
Nodes (15): ListAttachmentFilesRow, Campaign, attachmentRefs(), fresh(), inCampaign(), TestAttachmentRefs(), lanHostname(), shortHost() (+7 more)

### Community 41 - "github.com/a-h/templ.Component"
Cohesion: 0.03
Nodes (128): ContentProps, DescriptionProps, HeaderProps, MediaProps, MediaVariant, Props, TitleProps, ListEntityFieldBacklinksRow (+120 more)

### Community 42 - "Parse"
Cohesion: 0.07
Nodes (35): feature(), TestArmorTrainingGrantsAndRemoval(), Heal(), Parse(), tokenize(), TestApplyHPMonsterUnaffected(), TestDeadRefusals(), TestDeathSaveFailKills() (+27 more)

### Community 43 - "Attachment"
Cohesion: 0.11
Nodes (7): Attachment, csvSource(), parseCSV(), TestGuessMapping(), saveSniffed(), capReader, hookReader

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.22
Nodes (6): NotFoundIsNil(), parseLiveKey(), liveKey, liveKind, liveView, viewerCtx

### Community 46 - "encoding/json.RawMessage"
Cohesion: 0.07
Nodes (35): ftClass, ftCopyRef, ftEntry, ftFeat, ftModOp, ftMonster, ftNamed, ftRace (+27 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.11
Nodes (30): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+22 more)

### Community 48 - "CompendiumKind"
Cohesion: 0.06
Nodes (23): dataFor(), CountCompendiumRow, ListHomebrewByOwnerRow, ListHomebrewRow, CompendiumKind, CopyKey(), CountSharedByKindParams, CountSharedByKindRow (+15 more)

### Community 49 - "newTestEnv"
Cohesion: 0.03
Nodes (110): TestRealSource(), Import(), ParseSheet(), ParseFields(), BenchmarkCompendiumFacets(), BenchmarkCompendiumList(), BenchmarkCompendiumSearch(), BenchmarkImportReview() (+102 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (146): TestNamesMatchGo(), TestDecode(), CoreTraits(), EquipmentOptions(), TestCoreTraits(), TestEquipmentOptions(), TestSkillChoice(), readBook() (+138 more)

### Community 51 - "floating_focus_manager.js"
Cohesion: 0.23
Nodes (17): addPreviouslyFocusedElement(), clearDisconnectedPreviouslyFocusedElements(), createFocusGuard(), enqueueFocus(), getEventType(), getFirstTabbableElement(), getFloatingFocusElement(), getPreviouslyFocusedElement() (+9 more)

### Community 52 - "Release Workflow"
Cohesion: 0.10
Nodes (19): GH_TOKEN, VERSION, jobs, release, name, permissions, contents, tags (+11 more)

### Community 53 - "useListNavigation"
Cohesion: 0.24
Nodes (12): doSwitch(), isCrossOrientationCloseKey(), isCrossOrientationOpenKey(), isMainOrientationKey(), isMainOrientationToEndKey(), isVirtualClick(), isVirtualPointerEvent(), useListNavigation() (+4 more)

### Community 54 - "NewSheet"
Cohesion: 0.10
Nodes (24): Completions(), TestCompletions(), TestHPRollNeedsAHitDie(), TestLevelUp(), TestLevelUpSubclassAndPools(), TestLevelUpThirdCaster(), TestRepeatedFeature(), NewSheet() (+16 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseArmorTraining"
Cohesion: 0.13
Nodes (12): ftProfTexts(), ftSkillNames(), TestFiveToolsCoreTraitsShapes(), withCoreTraits(), armorGrants(), ArmorKindNamed(), armorKinds(), armorSourceKey() (+4 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - ".facetOpts"
Cohesion: 0.20
Nodes (13): facetCond, FacetMatch, Facet, CountFacetValuesRow, testFacet(), TestFacetDomainsHaveColors(), TestFacetOptions(), TestFacetTallyWords() (+5 more)

### Community 59 - "Topic"
Cohesion: 0.11
Nodes (10): heldTopics, countingHandler, event, fakeHandler, Topic, TopicKind, CanAddSources(), TestCanAddSources() (+2 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "Sheet"
Cohesion: 0.03
Nodes (85): EquipmentItem, internal/compendium, Cantrips(), firstTable(), EquipmentOption, LevelSpells(), OptionPrerequisite(), Options() (+77 more)

### Community 62 - ".reports"
Cohesion: 0.16
Nodes (20): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+12 more)

### Community 63 - "Sheet"
Cohesion: 0.02
Nodes (80): FeatureEffects, LevelUpChoice, Part, Skill, TestArmorGrants(), parseFeatureSet(), parseUses(), AddFeat() (+72 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "github.com/gin-gonic/gin.Context"
Cohesion: 0.04
Nodes (15): CollectHeld(), IsHTMX(), Redirect(), downloadNames(), cloneHomeCampaign(), homeName(), TestHomeName(), homebrewTabURL() (+7 more)

### Community 66 - "FromContext"
Cohesion: 0.09
Nodes (9): Identity, FromContext(), browserName(), parseConsole(), deviceKey(), sessionKey(), Toast(), consoleEntry (+1 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "compendiumSummary"
Cohesion: 0.25
Nodes (7): hrefQuery(), TestCompendiumSummary(), TestFacetGroupsClear(), TestFacetOptsKeepStalePick(), TestKindOptionsAll(), compendiumSummary(), facetOption

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - "Entity"
Cohesion: 0.18
Nodes (6): Entity, entityTopics(), linkEntityLook(), SetEntityCurrentImageParams, ToggleEntityImageRevealedParams, UnlinkEntityImageParams

### Community 72 - "Queries"
Cohesion: 0.04
Nodes (47): HomebrewOwner, featureSwitch, Decode(), ItemData, SaveHomebrew(), SeedHabitats(), Queries, CompendiumEntry (+39 more)

### Community 73 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 74 - "ftItemData"
Cohesion: 0.24
Nodes (9): ArmorData, ftItem, o5eArmor, ftArmor(), ftBonus(), ftItemData(), TestFiveToolsItemMastery(), armorData() (+1 more)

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

### Community 83 - "config.go"
Cohesion: 0.18
Nodes (14): parseFlags(), TestParseFlags(), Config, lookupFunc, describe(), fromLookup(), Load(), newValidator() (+6 more)

### Community 85 - "State"
Cohesion: 0.14
Nodes (10): patchMessage, stateHandler, viewPatch, Diff(), State, manyKeys(), TestDiff(), isRandomID() (+2 more)

### Community 86 - "LinkTarget"
Cohesion: 0.22
Nodes (11): targetColumns(), LinkTarget, saveFieldLinks(), linkTarget(), docLinks(), linkInCampaign(), TestDocLinks(), writeBlockLinks() (+3 more)

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.17
Nodes (19): Player(), BenchmarkEncounterState(), BenchmarkSheetState(), testEnv, Websocket and live views, newLiveFixture(), TestCombatHidesUnrevealedNPC(), TestLiveAffects() (+11 more)

### Community 96 - "fields.js"
Cohesion: 0.26
Nodes (14): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+6 more)

### Community 98 - "live.js"
Cohesion: 0.32
Nodes (5): bindings(), keepState(), reload(), roots(), within()

### Community 100 - "Who"
Cohesion: 0.09
Nodes (6): Handlers, Who, setAudience(), SwitcherResults(), LinkItem, HomebrewView

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.06
Nodes (57): DropMissing(), nonNil(), WriteTakeHome(), TestDeleteRestoreImport(), eventually(), testEnv, phoneGet(), phoneUpload() (+49 more)

### Community 103 - "TestTakeHomeDownload"
Cohesion: 0.20
Nodes (8): TestTakeHomeCarriesMadeAtHomeToken(), hasBlock(), readZip(), TestTakeHomeDialog(), TestTakeHomeDownload(), TestTakeHomeStreamFailure(), TestTakenHomeBadge(), takeHomeSeed

### Community 104 - "Site"
Cohesion: 0.25
Nodes (4): Site, fiveToolsPage(), Page, SiteByKey()

### Community 105 - "NewClient"
Cohesion: 0.21
Nodes (21): New(), NewClient(), drain(), TestApprovedSurvivesDisconnect(), TestCatchUp(), TestCloseSessionAndCharacter(), TestCompendiumReachesEveryCampaign(), TestDeviceAnnouncements() (+13 more)

### Community 106 - "Client"
Cohesion: 0.13
Nodes (8): ClientInfo, goneDevice, Handler, message, TestFiveToolsClassLevelUp(), Client, Hub, isDevice()

### Community 107 - "ftBook"
Cohesion: 0.11
Nodes (32): ftBook, ftDistance, each(), ftAmount(), ftBaseKey(), ftCastingTime(), ftCell(), ftDuration() (+24 more)

### Community 108 - "notes.js"
Cohesion: 0.09
Nodes (9): ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, json(), links(), randomID(), sync() (+1 more)

### Community 111 - "rosterCard"
Cohesion: 0.29
Nodes (10): CampaignRoster(), deviceRow(), rosterCard(), devicesWhere(), Roster, agoTime(), deviceLabel(), rosterHP() (+2 more)

### Community 112 - "ImportView"
Cohesion: 0.13
Nodes (21): ImageCategory, importCategories(), categoryRow(), columnOverview(), ImportCategoriesPart(), importCategoryList(), importFilterBar(), ImportReview() (+13 more)

### Community 113 - "TestLevelUpPushesTracker"
Cohesion: 0.31
Nodes (8): TestLevelUpPushesTracker(), dial(), patchOf(), readUntil(), rosterRefetch(), TestDeviceSeenOnLeave(), TestLiveUpdatesAndKick(), wsMessage

### Community 114 - "writer"
Cohesion: 0.27
Nodes (9): Links, pmMark, pmNode, writer, TestMarkdown(), applyMarks(), escape(), Markdown() (+1 more)

### Community 115 - "KindFacets"
Cohesion: 0.27
Nodes (5): FacetDefs(), Picks, KindFacets(), ReadPicks(), TestReadPicks()

### Community 116 - "Campaign"
Cohesion: 0.24
Nodes (5): Campaign(), CharacterFileName(), fileSlug(), NewCharacterFile(), writeFile()

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - ".characterLook"
Cohesion: 0.25
Nodes (3): SetCharacterCurrentImageParams, ToggleCharacterImageRevealedParams, UnlinkCharacterImageParams

### Community 119 - "report"
Cohesion: 0.10
Nodes (13): firstLine(), folderName(), mdCell(), mdLinkText(), oneLine(), reportNames(), saveScreenshot(), slugify() (+5 more)

### Community 123 - "SourceIssue"
Cohesion: 0.43
Nodes (5): pinnedRefs(), sourceIssue(), SourceCopy, SourceIssue, sheetRef

### Community 124 - "tooltip_templ.go"
Cohesion: 0.05
Nodes (53): SearchCompendiumRow, Content(), DisableTrigger(), state(), Tooltip(), Trigger(), campaignSourceRow(), sourceGroupButton() (+45 more)

### Community 125 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.14
Nodes (14): loopbackHostOnly(), TestLoopbackHostOnly(), heroInitiative(), lastID(), refusal(), isCleared(), serve(), TestMiddlewareIdentity() (+6 more)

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

### Community 134 - "viewerCampaign"
Cohesion: 0.09
Nodes (15): FiveTools2024Set(), TestFiveTools2024Set(), browsePageSize(), compendiumBack(), compendiumPath(), pathCampaign(), viewerCampaign(), fiveToolsBack() (+7 more)

### Community 135 - "NewUserError"
Cohesion: 0.04
Nodes (69): HomeManifest, TakeHomeCampaign, TakeHomeManifest, GetNewCharacterByTokenRow, CharacterFile, HomeIDMaps, Kind, TakeHomeFile (+61 more)

### Community 136 - "cert.go"
Cohesion: 0.06
Nodes (24): keepAwake(), Fingerprint(), generate(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname() (+16 more)

### Community 139 - "tabs_templ.go"
Cohesion: 0.09
Nodes (48): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+40 more)

### Community 140 - ".Entry"
Cohesion: 0.09
Nodes (28): MonsterAction, addEntry(), setStat(), MonsterData, ValidKind(), TestTokensReadAsLabels(), HomebrewInput, HomebrewInputFor() (+20 more)

### Community 141 - "Book"
Cohesion: 0.09
Nodes (29): bookWriter, mirror, rawBook, bookGroup(), downloadBook(), fetchBooks(), fetchJSON(), filterDoc() (+21 more)

### Community 142 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 143 - "run.sh"
Cohesion: 0.49
Nodes (9): alive(), claim(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged() (+1 more)

### Community 145 - "facetPicked"
Cohesion: 0.40
Nodes (6): renderFragment(), TestCompendiumBrowseHasShell(), TestCompendiumSearchSlots(), facetBodyID(), facetKinds(), facetPickedID()

### Community 147 - ".facetLineOf"
Cohesion: 0.27
Nodes (8): TestFacetGroupsNoClearWhenNothingPicked(), TestPicked(), facetOptions(), kindSet(), picked(), toggled(), facetGroup, facetLine

### Community 148 - "main"
Cohesion: 0.14
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 150 - "ftRec"
Cohesion: 0.21
Nodes (13): ftRec, ftCopyTargets(), ftDecode(), ftRecords(), TestFiveToolsCopy(), copyIndex(), copyTargets(), ftMod() (+5 more)

### Community 165 - "Import"
Cohesion: 0.08
Nodes (46): copySource(), importOnce(), newStore(), TestHomebrew(), TestImportIsIdempotent(), TestImportRefusesHomebrewKey(), TestMonsterImageBinding(), TestNormalizedShapes() (+38 more)

### Community 175 - ".source"
Cohesion: 0.13
Nodes (15): UpsertCompendiumEntryParams, testEnv, TestEntryAlsoInAndCrossRefs(), TestFiveToolsGMOnly(), TestFiveToolsImportRunning(), TestFiveToolsRemove(), TestSourceDeleteUsed(), TestSourceOrder() (+7 more)

### Community 176 - "time.Time"
Cohesion: 0.07
Nodes (16): ListHomeStartersRow, App, TestKeepsBodyNewCharacter(), TestKeepsBodyBringBack(), keepsBody(), sentText(), TestSentText(), App (+8 more)

### Community 178 - "Browser check"
Cohesion: 0.29
Nodes (6): Browser check, Roles, Saved states, The test instance, What to check, You are alone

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

### Community 185 - "booksUsed"
Cohesion: 0.25
Nodes (4): Pin, booksUsed(), TestBooksUsed(), BookUse

### Community 187 - ".fiveToolsView"
Cohesion: 0.15
Nodes (13): RemoveFiveTools(), TestRemoveFiveToolsRejectsBadIDs(), RemoveSourceDir(), TestRemoveSourceDir(), sourceInUseMsg(), TestTickSet(), tickBooks(), tickSet() (+5 more)

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 189 - "gzipWriter"
Cohesion: 0.07
Nodes (14): IsLoopback(), TestIsLoopback(), RequireAdmin(), acceptsGzip(), gzipBytes(), gzipResponses(), TestAcceptsGzip(), immutableAsset() (+6 more)

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 192 - "net/url.Values"
Cohesion: 0.10
Nodes (26): buildReview(), categoryKey(), cell(), columnOverview(), guessMapping(), headerScore(), httpHost(), isHTTPLink() (+18 more)

### Community 193 - "checkTemplate"
Cohesion: 0.25
Nodes (5): attrs(), checkTemplate(), idValue(), TestCheckTemplate(), walkElements()

### Community 194 - "dev:generate"
Cohesion: 0.29
Nodes (7): cmd, if, cmds, generates, internal, sources, dev:generate

### Community 195 - "Viewer"
Cohesion: 0.03
Nodes (69): SpellData, ListCharacterNamesRow, GetBlockRow, Visibility, internal/perm, NewLook(), VisibleEntity(), VisibleLooks() (+61 more)

### Community 197 - "update_test.go"
Cohesion: 0.22
Nodes (13): openBrowser(), TestUpdateHandsOverToMain(), normalize(), TestNormalize(), commitAll(), git(), newCheckout(), readFile() (+5 more)

### Community 198 - "use_collapsible_panel.js"
Cohesion: 0.53
Nodes (8): close(), getAnimationType(), getDimensions(), measureWithoutLayoutStyles(), mount(), open(), setDimensions(), statusOf()

### Community 199 - ".combatantHP"
Cohesion: 0.11
Nodes (10): Combatant, Encounter, combatantRow(), uniqueName(), NoteHeld(), FormInt(), concentrationIDs(), damageArgs() (+2 more)

### Community 200 - "tasks"
Cohesion: 0.11
Nodes (19): cmds, cmds, desc, cmds, desc, cmds, desc, silent (+11 more)

### Community 201 - "planBringBack"
Cohesion: 0.13
Nodes (23): sheetMap, finish(), GroupDiff, GroupLabel(), Merge(), signature(), TakeBuild(), takeGroup() (+15 more)

### Community 203 - "seed"
Cohesion: 0.67
Nodes (3): cmds, desc, seed

### Community 204 - ".resolvePick"
Cohesion: 0.15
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

### Community 216 - "Pending"
Cohesion: 0.15
Nodes (4): PendingState, randomID(), Pending, PendingKind

### Community 218 - "alert_templ.go"
Cohesion: 0.07
Nodes (33): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+25 more)

### Community 227 - ".pick"
Cohesion: 0.39
Nodes (5): newDisplayFixture(), TestDisplayFollowsImage(), TestDisplayLiveState(), TestDisplayPick(), displayFixture

### Community 232 - "run:player"
Cohesion: 0.67
Nodes (3): cmds, desc, run:player

### Community 233 - "run:test"
Cohesion: 0.67
Nodes (3): cmds, desc, run:test

### Community 244 - "deploy:update"
Cohesion: 0.50
Nodes (4): cmds, desc, prompt, deploy:update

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 638 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **66 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Path()` connect `github.com/a-h/templ.Component` to `compendium_templ.go`, `Condition`, `popover_templ.go`, `viewerCampaign`, `NewUserError`, `SheetView`, `github.com/a-h/templ.Component`, `Input`, `tabs_templ.go`, `GetImageRow`, `CompendiumPath`, `.q`, `WizardView`, `github.com/a-h/templ.Attributes`, `CombatantView`, `TestBringBackAccept`, `NullID`, `takehome_test.go`, `Import`, `Campaign`, `Attachment`, `.source`, `newTestEnv`, `testing.T`, `NewSheet`, `Sheet`, `.reports`, `net/url.Values`, `github.com/gin-gonic/gin.Context`, `Viewer`, `Entity`, `.combatantHP`, `.resolvePick`, `ParseWiki`, `Player`, `alert_templ.go`, `.pick`, `Who`, `newPlayerEnv`, `TestTakeHomeDownload`, `rosterCard`, `ImportView`, `TestLevelUpPushesTracker`, `writer`, `Campaign`, `report`, `tooltip_templ.go`, `net/http/httptest.ResponseRecorder`?**
  _High betweenness centrality (0.045) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _46 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.1428006781706036 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `newTestEnv`, `Command`, `notes.js`, `github.com/a-h/templ.Component`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `EffectEnd` be split into smaller, more focused modules?**
  _Cohesion score 0.03341523341523341 - nodes in this community are weakly interconnected._
- **Why does `routePath()` connect `notes.js` to `testing.T`, `notes.js`, `BlockEditor`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._