# Graph Report - gm-session-manager  (2026-12-10)

## Corpus Check
- 476 files · ~828,384 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 68 file(s) not represented in the graph (top: .templ 54, (none) 4, .css 4)

## Summary
- 6208 nodes · 32995 edges · 223 communities (157 shown, 66 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 2356 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `c430c6a7`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- ImportView
- context.Context
- UserError
- createProvider
- NewClient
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
- planBringBack
- notes.js
- WizardView
- popover.js
- github.com/a-h/templ.Attributes
- Project Rules (CLAUDE.md, README)
- DecodeData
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
- Queries
- Sheet
- composite.js
- viewerCtx
- ParseEffects
- vendorjs/main.go
- Client
- newTestEnv
- testing.T
- floating_focus_manager.js
- Release Workflow
- useListNavigation
- ParseWikidot
- shadcn-templ Config
- ParseArmorTraining
- golangci-lint Config
- Session
- buildReview
- radiogroup.js
- Site
- .reports
- TestNewCharacterFromGM
- sqlc Config
- github.com/gin-gonic/gin.Context
- report
- Claude Settings
- Command
- use_transition_status.js
- playwright
- .editEntity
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
- Hub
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
- spellCounts
- starterEnv
- net/http/httptest.ResponseRecorder
- ftBook
- notes.js
- BlockEditor
- time.Time
- Input
- config.go
- popover_templ.go
- .source
- vars
- NewUserError
- compendiumSummary
- Layout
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
- CompendiumKind
- run.sh
- MAX_SUB_BLOCKS
- main
- subclassPanels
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
- entityForm
- ftItemData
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
- alert_templ.go
- tasks
- lint.sh
- seed
- BuilderPickItems
- run:before
- collapsible.js
- IMPORT_CAT_TARGET
- fmt.sh
- dev:migrations
- gofiles.sh
- .renderCompendium
- CustomMod
- .SpellAbilityOf
- SourceIssue
- db/CLAUDE.md
- looseString
- IMPORT_STATUS_SHARED
- facetPicked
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

## Communities (223 total, 66 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.15
Nodes (63): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+55 more)

### Community 1 - "ImportView"
Cohesion: 0.06
Nodes (50): SearchCompendiumRow, ImageCategory, Content(), DisableTrigger(), state(), Tooltip(), Trigger(), importCategories() (+42 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (91): keepAwake(), fetchJSON(), replaceDir(), TestMirrorGetMissingFile(), DownloadOpen5e(), open5eFiles(), TestDownloadOpen5eUnknownDoc(), fetch() (+83 more)

### Community 3 - "UserError"
Cohesion: 0.33
Nodes (4): UserError, formErrors(), fieldError, pickError

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "NewClient"
Cohesion: 0.21
Nodes (21): New(), NewClient(), drain(), TestApprovedSurvivesDisconnect(), TestCatchUp(), TestCloseSessionAndCharacter(), TestCompendiumReachesEveryCampaign(), TestDeviceAnnouncements() (+13 more)

### Community 6 - "SheetView"
Cohesion: 0.04
Nodes (112): Slot, Signed(), Button(), Variant, Action(), Card(), Content(), Description() (+104 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "database/sql.NullInt64"
Cohesion: 0.02
Nodes (50): ListImagesRow, Attachment, NoteBlock, ListHomeCharactersRow, nullID(), imageSource(), nullString(), saveSniffed() (+42 more)

### Community 9 - "ftPrerequisite"
Cohesion: 0.13
Nodes (13): ftClassFeature, ftClassRefs, ftCode(), ftWeaponVariant(), TestFiveToolsWeaponVariant(), keepReferencedFeatures(), featuresSearchText(), ftFeatureKey() (+5 more)

### Community 10 - "encoding/json.RawMessage"
Cohesion: 0.06
Nodes (48): ftClass, ftCopyRef, ftDistance, ftEntry, ftFeat, ftModOp, ftMonster, ftNamed (+40 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "Store"
Cohesion: 0.09
Nodes (41): copySource(), importOnce(), newStore(), TestHomebrew(), TestImportIsIdempotent(), TestImportRefusesHomebrewKey(), TestMonsterImageBinding(), TestNormalizedShapes() (+33 more)

### Community 13 - "Sheet"
Cohesion: 0.08
Nodes (15): Part, Skill, TestCustomMods(), TestModifier(), magicParts(), skillByKey(), Sum(), TestDualWield() (+7 more)

### Community 14 - "CountEntriesBySourceRow"
Cohesion: 0.10
Nodes (21): sortedKeys(), SortSources(), undated(), writeOrder(), CountEntriesBySourceRow, CountSharedBySourceRow, CompendiumSource, lostDot() (+13 more)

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
Cohesion: 0.13
Nodes (17): ListHomebrewLinksRow, ListSharedWithRow, CompendiumURL(), TestHrefKeepsPicksOfSelectedKinds(), CompendiumBrowse(), compendiumClear(), compendiumFilterCount(), compendiumQState() (+9 more)

### Community 21 - "planBringBack"
Cohesion: 0.15
Nodes (21): sheetMap, finish(), GroupDiff, GroupKeys(), GroupLabel(), Merge(), signature(), TakeBuild() (+13 more)

### Community 22 - "notes.js"
Cohesion: 0.14
Nodes (21): nodeActions(), openWeb(), closeMenu(), imagesIn(), imageSrc(), isGM(), isImage(), KEEP_IMAGES (+13 more)

### Community 23 - "WizardView"
Cohesion: 0.10
Nodes (37): attrString(), generateSVG(), getIconContent(), Props, Icon(), initialValue(), Item(), RadioGroup() (+29 more)

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (209): Props, Props, Size, ActionProps, ContentProps, DescriptionProps, FooterProps, HeaderProps (+201 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "DecodeData"
Cohesion: 0.07
Nodes (33): internal/compendium, SkillChoice(), TestSkillChoice(), DecodeData(), TextData, AbilityKeys(), AddFeat(), SkillKeys() (+25 more)

### Community 28 - "CombatantView"
Cohesion: 0.12
Nodes (30): beingBadge(), combatantChip(), combatantName(), combatantRow(), conditionDialog(), conditionList(), downBadge(), Encounter() (+22 more)

### Community 29 - "TestBringBackAccept"
Cohesion: 0.28
Nodes (14): TakeHome, TestNewCharacterTableSources(), testEnv, homeSheet(), TestBringBackAccept(), TestBringBackPlayerUpload(), TestBringBackReject(), TestBringBackSources() (+6 more)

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
Nodes (57): TestCombatantNamesFollowSource(), TestEncounterTransitions(), TestMonsterPortrait(), NullID(), TestMonsterAtZeroHPUnaffected(), acBonusForm(), effectFix, newEffectFix() (+49 more)

### Community 34 - "takehome_test.go"
Cohesion: 0.06
Nodes (50): CharacterFile, Kind, TakeHomeFile, ManifestKind(), readLimited(), ReadTakeHome(), effectsTakeHome(), plainTakeHome() (+42 more)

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
Cohesion: 0.12
Nodes (16): campaignSourceRow(), CampaignSources(), CampaignSourcesLive(), sourceGroupButton(), CampaignSourcesView, sourceRowTitle(), CompendiumBase(), FiveToolsProgress() (+8 more)

### Community 41 - "Input"
Cohesion: 0.08
Nodes (57): ContentProps, ctxKey, ctxState, DescriptionProps, FooterProps, HeaderProps, OverlayProps, PortalProps (+49 more)

### Community 42 - "Queries"
Cohesion: 0.07
Nodes (41): Defense, Decode(), ItemData, SpellData, FiveToolsImages(), bindFiveToolsImages(), Queries, CompendiumEntry (+33 more)

### Community 43 - "Sheet"
Cohesion: 0.05
Nodes (61): Cantrips(), firstTable(), LevelSpells(), OptionPrerequisite(), Options(), TestOptions(), NameDesc, Slugify() (+53 more)

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.11
Nodes (14): CanAddSources(), NotFoundIsNil(), isRandomID(), parseLiveKey(), shapeHash(), TestShapeHashSkipsRandomIDs(), DisplaySrc(), JoinQRSrc() (+6 more)

### Community 46 - "ParseEffects"
Cohesion: 0.07
Nodes (21): LevelUpChoice, TestArmorGrants(), TestSlotMaxima(), armorCondition(), columnInts(), ParseEffects(), parseProfs(), TestParseEffects() (+13 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.11
Nodes (30): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+22 more)

### Community 48 - "Client"
Cohesion: 0.18
Nodes (4): countingHandler, fakeHandler, Client, isDevice()

### Community 49 - "newTestEnv"
Cohesion: 0.03
Nodes (162): TestRealSource(), Import(), TestUpgradeSheet(), ParseSheet(), TestMarkdown(), ImageVersion(), Path(), TestPath() (+154 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (147): TestNamesMatchGo(), TestDecode(), TestFiveToolsBooks(), feature(), serveOpen5e(), TestDownloadOpen5e(), TestDownloadOpen5eBadName(), TestDownloadOpen5eFailureKeepsOld() (+139 more)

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
Nodes (24): block, ClassFeature, ClassData, dnd5eFeatures(), cellAt(), classTable(), featuresUnder(), ParseWikidot() (+16 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseArmorTraining"
Cohesion: 0.16
Nodes (9): armorGrants(), armorKinds(), armorOnly(), armorSourceKey(), ArmorTrainingText(), ParseArmorTraining(), TestArmorTrainingTextReadsBack(), TestParseArmorTraining() (+1 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - "Session"
Cohesion: 0.06
Nodes (22): fixture, tokens, constantTimeEqual(), credentialsMatch(), IsLoopback(), isCleared(), TestCredentialsMatch(), TestIsLoopback() (+14 more)

### Community 59 - "buildReview"
Cohesion: 0.13
Nodes (21): buildReview(), categoryKey(), cell(), columnOverview(), guessMapping(), headerScore(), httpHost(), isHTTPLink() (+13 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "Site"
Cohesion: 0.15
Nodes (11): Site, fiveToolsPage(), TestFetchFiveToolsPage(), FetchPage(), Page, pageSource(), PageSourceKey(), ParsePageURL() (+3 more)

### Community 62 - ".reports"
Cohesion: 0.22
Nodes (16): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+8 more)

### Community 63 - "TestNewCharacterFromGM"
Cohesion: 0.20
Nodes (11): testEnv, mentionDoc(), newExtrasEnv(), TestBringBackAcceptExtras(), TestBringBackAcceptFiles(), TestBringBackStaleExtras(), TestNewCharacterFromGM(), TestNewCharacterFromVisitor() (+3 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "github.com/gin-gonic/gin.Context"
Cohesion: 0.02
Nodes (50): FromContext(), ListAttachmentFilesRow, GetImageRow, Campaign, Handlers, compendiumBack(), compendiumPath(), pathCampaign() (+42 more)

### Community 66 - "report"
Cohesion: 0.11
Nodes (15): firstLine(), folderName(), mdCell(), mdLinkText(), oneLine(), parseConsole(), saveScreenshot(), slugify() (+7 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "Command"
Cohesion: 0.05
Nodes (60): Amount, CondOpKind, Effects, userText, parseFeature(), parseProf(), parseProfSet(), parseSet() (+52 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - ".editEntity"
Cohesion: 0.05
Nodes (28): targetColumns(), Entity, EntityKind, LinkTarget, Fields, ParseFields(), entityTopics(), linkEntityLook() (+20 more)

### Community 72 - "writer"
Cohesion: 0.31
Nodes (8): Links, pmMark, pmNode, writer, applyMarks(), escape(), Markdown(), plain()

### Community 73 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 74 - "DownloadFiveTools"
Cohesion: 0.16
Nodes (20): parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets(), TestFiveToolsEdition(), TestFiveToolsMagicVariants(), TestFiveToolsMagicWeapons(), TestParseFiveToolsBook() (+12 more)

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
Cohesion: 0.05
Nodes (56): loopbackHostOnly(), main(), run(), TestLoopbackHostOnly(), main(), run(), linkTarget, migration (+48 more)

### Community 85 - "Hub"
Cohesion: 0.27
Nodes (3): ClientInfo, goneDevice, Hub

### Community 86 - "Button"
Cohesion: 0.04
Nodes (80): Props, Variant, Props, SeedHabitats(), ListEntryCopiesRow, ListMonstersByNameRow, Habitat, Badge() (+72 more)

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.10
Nodes (32): Player(), TestCanAddSources(), TestCanRemoveCondition(), BenchmarkSheetState(), testEnv, Websocket and live views, watchSheets(), TestStarterSets() (+24 more)

### Community 96 - "fields.js"
Cohesion: 0.18
Nodes (14): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+6 more)

### Community 98 - "live.js"
Cohesion: 0.33
Nodes (4): bindings(), reload(), roots(), within()

### Community 100 - "State"
Cohesion: 0.09
Nodes (14): heldTopics, event, Handler, message, patchMessage, stateHandler, viewPatch, Topic (+6 more)

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.06
Nodes (52): nonNil(), WriteTakeHome(), eventually(), testEnv, phoneGet(), phoneUpload(), TestAtHomeNoteRules(), TestBringBack() (+44 more)

### Community 103 - "spellCounts"
Cohesion: 0.50
Nodes (4): SpellColumn(), TestSpellCounts(), sortedColumns(), spellCounts()

### Community 104 - "starterEnv"
Cohesion: 0.30
Nodes (10): testEnv, pickerTicks(), serveStarterSets(), starterEnv(), TestImportsTickFromCampaignOnly(), TestPartialDownloadTicks(), TestPickerKeepsJobTicks(), TestSourcesCardStarterSets() (+2 more)

### Community 105 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.22
Nodes (8): heroInitiative(), lastID(), refusal(), TestMadeAtHomeTokenAtTable(), npc, seeder, seedError, brokenWriter

### Community 107 - "ftBook"
Cohesion: 0.12
Nodes (30): ftBook, each(), ftBaseKey(), ftCastingTime(), ftCell(), ftFeatIncrease(), ftParts(), ftPrerequisite() (+22 more)

### Community 108 - "notes.js"
Cohesion: 0.11
Nodes (8): ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, json(), links(), randomID(), sync()

### Community 111 - "time.Time"
Cohesion: 0.05
Nodes (29): ListHomeStartersRow, TestKeepsBodyNewCharacter(), TestKeepsBodyBringBack(), errorText(), keepsBody(), sentText(), TestErrorText(), TestSentText() (+21 more)

### Community 112 - "Input"
Cohesion: 0.05
Nodes (83): Coins, Defenses, Field, UI conventions, Footer(), Description(), Field(), Group() (+75 more)

### Community 113 - "config.go"
Cohesion: 0.18
Nodes (14): parseFlags(), TestParseFlags(), Config, lookupFunc, describe(), fromLookup(), Load(), newValidator() (+6 more)

### Community 114 - "popover_templ.go"
Cohesion: 0.11
Nodes (29): Content(), Description(), Header(), Popover(), state(), Title(), Trigger(), triggerID() (+21 more)

### Community 115 - ".source"
Cohesion: 0.07
Nodes (30): UpsertCompendiumEntryParams, Gotchas, internal/web, Notes, Tests, testEnv, TestEntryAlsoInAndCrossRefs(), TestFiveToolsGMOnly() (+22 more)

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - "NewUserError"
Cohesion: 0.03
Nodes (63): Combatant, Condition, Encounter, ListCombatantsRow, RevertSheet(), TestRevertSheet(), Character, IsConditionSlug() (+55 more)

### Community 119 - "compendiumSummary"
Cohesion: 0.42
Nodes (3): TestCompendiumSummary(), compendiumSummary(), facetOption

### Community 124 - "Layout"
Cohesion: 0.04
Nodes (123): What to check, Input(), Content(), Description(), Empty(), Header(), Media(), Title() (+115 more)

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
Nodes (24): Entry, fixture, fixtures, normalizer, o5eProperty, Source, sourceFormat, TestOpen5eHabitats() (+16 more)

### Community 135 - "Queries"
Cohesion: 0.04
Nodes (59): HomeManifest, TakeHomeCampaign, TakeHomeFallback, TakeHomeLevelUp, TakeHomeManifest, Character, GetNewCharacterByTokenRow, CharacterFileName() (+51 more)

### Community 136 - "cert.go"
Cohesion: 0.06
Nodes (24): keepAwake(), Fingerprint(), generate(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname() (+16 more)

### Community 139 - "tabs_templ.go"
Cohesion: 0.10
Nodes (40): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+32 more)

### Community 140 - ".Entry"
Cohesion: 0.08
Nodes (30): HomebrewOwner, MonsterAction, addEntry(), setStat(), MonsterData, ValidKind(), TestTokensReadAsLabels(), HomebrewInput (+22 more)

### Community 142 - "CompendiumKind"
Cohesion: 0.05
Nodes (25): dataFor(), ListHomebrewByOwnerRow, ListHomebrewRow, CompendiumKind, CountSharedByKindParams, CountSharedByKindRow, FindCampaignHomebrewByHashParams, GetCompendiumEntryByNameParams (+17 more)

### Community 143 - "run.sh"
Cohesion: 0.49
Nodes (9): alive(), claim(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged() (+1 more)

### Community 148 - "main"
Cohesion: 0.14
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 150 - "subclassPanels"
Cohesion: 0.20
Nodes (8): ListSubclassesOfRow, TestSubclassPanels(), subclassIndex(), subclassPanels(), SubclassChangeView, SubclassFeature, SubclassPanel, ListSubclassesOfParams

### Community 157 - ".pick"
Cohesion: 0.13
Nodes (15): newDisplayFixture(), TestDisplayFollowsImage(), TestDisplayLiveState(), TestDisplayPick(), TestDisplayPublic(), loadSettings(), saveSettings(), TestSettingsFile() (+7 more)

### Community 165 - "ClassData"
Cohesion: 0.11
Nodes (17): EquipmentItem, CoreTraits(), EquipmentOptions(), EquipmentOption, TestCoreTraits(), TestEquipmentOptions(), TestFiveToolsClasses(), ArmorEffect() (+9 more)

### Community 175 - "entityForm"
Cohesion: 0.18
Nodes (16): ListEntityFieldBacklinksRow, ListBacklinksRow, Entity, Look, initials(), EntityDetail(), entityForm(), lookControls() (+8 more)

### Community 176 - "ftItemData"
Cohesion: 0.24
Nodes (9): ArmorData, ftItem, o5eArmor, ftArmor(), ftBonus(), ftItemData(), TestFiveToolsItemMastery(), armorData() (+1 more)

### Community 177 - "Pending"
Cohesion: 0.14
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
Cohesion: 0.10
Nodes (27): bookWriter, mirror, rawBook, bookGroup(), downloadBook(), fetchBooks(), filterDoc(), FiveTools2024Set() (+19 more)

### Community 185 - "sourceUsers"
Cohesion: 0.38
Nodes (4): RemoveSourceDir(), TestRemoveSourceDir(), sourceInUseMsg(), sourceUsers()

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
Cohesion: 0.14
Nodes (10): csvSource(), reviewForm(), importFiles(), TestCSVImportsEvictDeletesFiles(), TestCSVImportsPersist(), TestCSVImportsSetCell(), ImportPending, capReader (+2 more)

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
Cohesion: 0.07
Nodes (34): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+26 more)

### Community 200 - "tasks"
Cohesion: 0.08
Nodes (24): cmds, cmds, desc, cmds, desc, cmds, internal, cmds (+16 more)

### Community 203 - "seed"
Cohesion: 0.67
Nodes (3): cmds, desc, seed

### Community 204 - "BuilderPickItems"
Cohesion: 0.43
Nodes (3): BuilderPickItems(), pickURL(), BuilderPick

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
Cohesion: 0.15
Nodes (8): Picks, ReadPicks(), TestReadPicks(), CountCompendiumRow, browsePageSize(), TestBrowsePageSize(), ImportNotice, CopyKey()

### Community 213 - "CustomMod"
Cohesion: 0.07
Nodes (27): FeatureEffects, findMod(), newMod(), parseFeatureSet(), parseMod(), parseUses(), SaveFeature(), UsesLabel() (+19 more)

### Community 216 - "SourceIssue"
Cohesion: 0.43
Nodes (5): pinnedRefs(), sourceIssue(), SourceCopy, SourceIssue, sheetRef

### Community 220 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 222 - "facetPicked"
Cohesion: 0.14
Nodes (16): FacetDefs(), KindFacets(), renderFragment(), TestCompendiumBrowseHasShell(), TestCompendiumSearchSlots(), TestFacetGroupsNoClearWhenNothingPicked(), facetBody(), facetLineChips() (+8 more)

### Community 226 - "Character"
Cohesion: 0.03
Nodes (83): ListCharacterImagesRow, EffectPreset, Note, CreateConditionParams, EffectEnd, NoteKind, TakeHomeBaseLook, TakeHomeBlock (+75 more)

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
Nodes (17): facetCond, FacetMatch, Facet, CountFacetValuesRow, testFacet(), TestFacetDomainsHaveColors(), TestFacetTallyWords(), TestPicked() (+9 more)

## Knowledge Gaps
- **46 isolated node(s):** `npx`, `@playwright/mcp`, `DATA_DIR`, `gm-session-manager`, `testEnv` (+41 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 625 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **66 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Path()` connect `newTestEnv` to `compendium_templ.go`, `ImportView`, `SheetView`, `Queries`, `tabs_templ.go`, `Store`, `perm.go`, `WizardView`, `github.com/a-h/templ.Attributes`, `CombatantView`, `TestBringBackAccept`, `.pick`, `NullID`, `CampaignSources`, `Input`, `Sheet`, `viewerCtx`, `entityForm`, `testing.T`, `deathFix`, `.reports`, `TestNewCharacterFromGM`, `ImportView`, `github.com/gin-gonic/gin.Context`, `report`, `alert_templ.go`, `writer`, `.editEntity`, `BuilderPickItems`, `ParseWiki`, `Store`, `Button`, `Player`, `newPlayerEnv`, `starterEnv`, `net/http/httptest.ResponseRecorder`, `time.Time`, `Input`, `popover_templ.go`, `.source`, `NewUserError`, `Layout`?**
  _High betweenness centrality (0.045) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _46 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.1455606877084937 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `newTestEnv`, `.source`, `Command`, `notes.js`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `ImportView` be split into smaller, more focused modules?**
  _Cohesion score 0.06345848757271286 - nodes in this community are weakly interconnected._
- **Why does `routePath()` connect `notes.js` to `testing.T`, `notes.js`, `BlockEditor`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._