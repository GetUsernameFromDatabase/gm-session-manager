# Graph Report - gm-session-manager  (2026-11-29)

## Corpus Check
- 451 files · ~792,666 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 67 file(s) not represented in the graph (top: .templ 53, (none) 4, .css 4)

## Summary
- 5921 nodes · 31769 edges · 209 communities (143 shown, 66 thin omitted)
- Extraction: 90% EXTRACTED · 10% INFERRED · 0% AMBIGUOUS · INFERRED: 3120 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `7f1fcef7`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- CompendiumKind
- context.Context
- takehome_test.go
- createProvider
- report
- SheetView
- combobox.js
- Visibility
- Habitat
- encoding/json.RawMessage
- select.js
- .combatantHP
- ParseArmorTraining
- Store
- floating_ui_dom.js
- Viewer
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- .facetOpts
- CompendiumView
- notes.js
- notes.js
- popover.js
- github.com/a-h/templ.Attributes
- Project Rules (CLAUDE.md, README)
- DownloadFiveTools
- CombatantView
- TestBringBackAccept
- app.js
- tabbable.js
- useDismiss
- nullID
- State
- command.js
- dialog.js
- handoff
- ParseWikidot
- tooltip.js
- CN
- tabs_templ.go
- WizardView
- Sum
- composite.js
- hub_test.go
- Feature
- vendorjs/main.go
- Hub
- newTestEnv
- testing.T
- floating_focus_manager.js
- Release Workflow
- useListNavigation
- Topic
- shadcn-templ Config
- ParseEffects
- golangci-lint Config
- Pending
- select_templ.go
- radiogroup.js
- LinkTarget
- Open
- Part
- sqlc Config
- App
- starterEnv
- Claude Settings
- Command
- use_transition_status.js
- playwright
- ftPrerequisite
- internal/web
- checkbox.js
- ParseAidedd
- switch.js
- app
- tabs.js
- portal.js
- useClick
- ParseWiki
- useFocus
- mark_others.js
- .editEntity
- Lint and Release Rules
- redirect.go
- rosterCard
- useTypeahead
- Player
- Validator Rule
- Go Module
- fields.js
- live.js
- internal_backdrop.js
- run
- mounted
- newPlayerEnv
- newFixture
- .Router
- cert.go
- toast_templ.go
- ftBook
- Book
- BlockEditor
- planBringBack
- mirror
- .importParam
- buildReview
- vars
- .source
- looseString
- errBodyWriter
- ListSharedWithRow
- task
- Before/after pairs
- env
- jsconfig.json
- open5e.go
- testing.M
- Queries
- alert_templ.go
- WeaponKind
- SearchReadableBlocksRow
- ftSpell
- .Entry
- .ListBlockStepsSince
- run.sh
- capReader
- busyIndicator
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
- parseMod
- sourceUsedError
- Browser check
- dev:changed
- release.sh
- Sheet
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- reqLog
- booksUsed
- ParseSheet
- dev:build
- build.sh
- before
- viewerCtx
- release
- dev:generate
- lint
- experiments
- test
- use_collapsible_panel.js
- tasks
- github.com/a-h/templ.Component
- lint.sh
- run:before
- collapsible.js
- .ListImageLookAccess
- dev:migrations
- run
- run:test-player
- .reports
- db/CLAUDE.md

## God Nodes (most connected - your core abstractions)
1. `App` - 468 edges
2. `Path()` - 347 edges
3. `newTestEnv()` - 210 edges
4. `Button()` - 149 edges
5. `Sheet` - 142 edges
6. `CN()` - 121 edges
7. `Queries` - 97 edges
8. `SheetView` - 83 edges
9. `CompendiumKind` - 76 edges
10. `IfElse()` - 69 edges

## Surprising Connections (you probably didn't know these)
- `The timer` --references--> `install()`  [INFERRED]
  deploy/README.md → cmd/vendorjs/main.go
- `graphify skill trigger` --semantically_similar_to--> `graphify Usage Rules`  [INFERRED] [semantically similar]
  .claude/CLAUDE.md → CLAUDE.md
- `internal/compendium` --references--> `DecodeData()`  [INFERRED]
  internal/compendium/CLAUDE.md → internal/compendium/entry.go
- `internal/compendium` --references--> `FiveToolsBooks()`  [INFERRED]
  internal/compendium/CLAUDE.md → internal/compendium/fivetools_books.go
- `internal/compendium` --references--> `DownloadFiveTools()`  [INFERRED]
  internal/compendium/CLAUDE.md → internal/compendium/fivetools_books.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Server-side visibility enforcement** — claude_server_side_visibility, claude_permissions_table, claude_note_block_visibility, claude_table_driven_tests [EXTRACTED 1.00]
- **Device identity and admin access model** — claude_session_tokens, claude_admin_rule, claude_identity_rule, claude_sessions_vs_game_sessions, readme_gm_other_device [INFERRED 0.85]
- **Command to live-view patch pipeline** — claude_commands_not_sheets, claude_minimal_ws_patches, claude_live_views, claude_ui_conventions [INFERRED 0.85]

## Communities (209 total, 66 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.15
Nodes (60): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+52 more)

### Community 1 - "CompendiumKind"
Cohesion: 0.03
Nodes (53): Site, dataFor(), DecodeData(), ValidKind(), fiveToolsPage(), FetchPage(), Page, pageSource() (+45 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (151): keepAwake(), ftsQuery(), Search(), SeedHabitats(), ListHomebrewByOwnerRow, ListHomebrewRow, ListImagesRow, Attachment (+143 more)

### Community 3 - "takehome_test.go"
Cohesion: 0.12
Nodes (31): writeFile(), ManifestKind(), readLimited(), ReadTakeHome(), plainTakeHome(), rewriteZip(), sampleBringBack(), sampleFallback() (+23 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "report"
Cohesion: 0.14
Nodes (16): Links, pmMark, pmNode, writer, applyMarks(), escape(), Markdown(), plain() (+8 more)

### Community 6 - "SheetView"
Cohesion: 0.04
Nodes (144): Props, Size, Coins, Slot, Signed(), Button(), Variant, Variants() (+136 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "Visibility"
Cohesion: 0.06
Nodes (26): ListAttachmentFilesRow, Visibility, folderName(), saveScreenshot(), slugify(), TestFolderName(), fresh(), inCampaign() (+18 more)

### Community 9 - "Habitat"
Cohesion: 0.05
Nodes (80): ListEntryCopiesRow, ListMonstersByNameRow, SearchCompendiumRow, Habitat, UI conventions, Checkbox(), IfElse(), toJSON() (+72 more)

### Community 10 - "encoding/json.RawMessage"
Cohesion: 0.05
Nodes (56): ftClass, ftCopyRef, ftEntry, ftFeat, ftModOp, ftMonster, ftNamed, ftRace (+48 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - ".combatantHP"
Cohesion: 0.28
Nodes (8): Combatant, combatantRow(), damageArgs(), damageHP(), healHP(), monsterHP(), setHP(), hpChange

### Community 13 - "ParseArmorTraining"
Cohesion: 0.13
Nodes (13): armorGrants(), ArmorKindNamed(), armorKinds(), armorOnly(), armorSourceKey(), ArmorTrainingText(), ParseArmorTraining(), TestArmorTrainingTextReadsBack() (+5 more)

### Community 14 - "Store"
Cohesion: 0.07
Nodes (50): sourceFormat, copySource(), importOnce(), newStore(), TestImportIsIdempotent(), TestImportRefusesHomebrewKey(), TestMonsterImageBinding(), TestNormalizedShapes() (+42 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "Viewer"
Cohesion: 0.05
Nodes (59): ListCharacterNamesRow, ListCombatantsRow, internal/perm, VisibleEntity(), VisibleLooks(), BlockVisibilities(), CanAddEffect(), CanDeleteCharacter() (+51 more)

### Community 17 - "use_hover.js"
Cohesion: 0.09
Nodes (41): applySafePolygonPointerEventsMutation(), clearSafePolygonPointerEventsMutation(), createHoverInteraction(), emitClosed(), getDelay(), getRestMs(), hasIntersectingEdge(), isClickLikeOpenEvent() (+33 more)

### Community 18 - "floating_ui_core.js"
Cohesion: 0.13
Nodes (37): arrowMiddleware(), getLogicalSide(), hideMiddleware(), isRtlAt(), roundByDPR(), useAnchorPositioning(), getOffsetData(), middleware() (+29 more)

### Community 19 - "scroll_lock.js"
Cohesion: 0.11
Nodes (15): anchoredPopupScrollLock(), AnimationFrame, getViewportScroller(), hasInsetScrollbars(), isOverflowElement(), isPageScrollLocked(), preventScrollInsetScrollbars(), cleanup() (+7 more)

### Community 20 - ".facetOpts"
Cohesion: 0.10
Nodes (23): facetCond, FacetMatch, FacetDefs(), Facet, Picks, KindFacets(), TestCountsHideOtherCampaignsHomebrew(), CountFacetValuesRow (+15 more)

### Community 21 - "CompendiumView"
Cohesion: 0.05
Nodes (62): CountEntriesBySourceRow, CountSharedBySourceRow, ListHomebrewLinksRow, CompendiumSource, renderFragment(), TestCompendiumBrowseHasShell(), TestCompendiumSearchSlots(), TestCompendiumSummary() (+54 more)

### Community 22 - "notes.js"
Cohesion: 0.13
Nodes (22): nodeActions(), openWeb(), closeMenu(), imagesIn(), imageSrc(), isGM(), isImage(), KEEP_IMAGES (+14 more)

### Community 23 - "notes.js"
Cohesion: 0.11
Nodes (8): ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, json(), links(), randomID(), sync()

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (177): Props, ActionProps, ContentProps, DescriptionProps, FooterProps, HeaderProps, Props, Size (+169 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "DownloadFiveTools"
Cohesion: 0.14
Nodes (21): FiveToolsImages(), parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets(), TestFiveToolsEdition(), TestFiveToolsMagicVariants(), TestParseFiveToolsBook() (+13 more)

### Community 28 - "CombatantView"
Cohesion: 0.10
Nodes (35): Props, Variant, Badge(), badgeClasses(), beingBadge(), combatantChip(), combatantName(), combatantRow() (+27 more)

### Community 29 - "TestBringBackAccept"
Cohesion: 0.13
Nodes (24): TakeHome, testEnv, mentionDoc(), newExtrasEnv(), TestBringBackAcceptExtras(), TestBringBackAcceptFiles(), TestBringBackStaleExtras(), TestNewCharacterFromGM() (+16 more)

### Community 30 - "app.js"
Cohesion: 0.08
Nodes (23): checkLink(), checkLinks(), clearDisplay(), clearSourceSelection(), commandChoices(), commandHint(), commandState(), createItem() (+15 more)

### Community 31 - "tabbable.js"
Cohesion: 0.14
Nodes (28): activeElement(), appendCandidates(), appendMatchingElements(), contains(), disableFocusInside(), enableFocusInside(), focusable(), getComposedChildren() (+20 more)

### Community 32 - "useDismiss"
Cohesion: 0.19
Nodes (25): contains(), getTarget(), isLastTraversableNode(), normalizeBubbles(), useDismiss(), addTargetEventListenerOnce(), close(), closeOnEscapeKeyDown() (+17 more)

### Community 33 - "nullID"
Cohesion: 0.08
Nodes (44): Condition, DeathSaves, deathFix(), effectFix, TestDeathClearsConditions(), TestQuickFormCritAtZeroHP(), TestTrackerCritAtZeroHP(), TestTrackerRefusesWhileDead() (+36 more)

### Community 34 - "State"
Cohesion: 0.12
Nodes (11): Handler, message, patchMessage, stateHandler, viewPatch, Client, isDevice(), Diff() (+3 more)

### Community 35 - "command.js"
Cohesion: 0.18
Nodes (24): activateItem(), commandScore(), commandScoreInner(), filterItems(), findNextSibling(), findPreviousSibling(), formatInput(), getSelectedItem() (+16 more)

### Community 36 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 37 - "handoff"
Cohesion: 0.21
Nodes (6): IsLoopback(), TestIsLoopback(), closeServers(), removeFile(), shutdownServers(), handoff

### Community 38 - "ParseWikidot"
Cohesion: 0.11
Nodes (27): block, ClassFeature, ClassData, dnd5eFeatures(), withCoreTraits(), cellAt(), classTable(), featuresUnder() (+19 more)

### Community 39 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 40 - "CN"
Cohesion: 0.04
Nodes (115): What to check, MediaProps, MediaVariant, ListImageCharactersRow, ListEntityFieldBacklinksRow, ListImageEntitiesRow, ImageCategory, ListBacklinksRow (+107 more)

### Community 41 - "tabs_templ.go"
Cohesion: 0.08
Nodes (46): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+38 more)

### Community 42 - "WizardView"
Cohesion: 0.06
Nodes (68): LevelUpPlan, SpellColumn(), Footer(), ItemData, Label(), initialValue(), Item(), RadioGroup() (+60 more)

### Community 43 - "Sum"
Cohesion: 0.12
Nodes (7): findItem(), parseArmor(), TestCustomMods(), Sum(), TestGearCommands(), ensureItem(), Item

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "hub_test.go"
Cohesion: 0.21
Nodes (21): New(), NewClient(), drain(), TestApprovedSurvivesDisconnect(), TestCatchUp(), TestCloseSessionAndCharacter(), TestCompendiumReachesEveryCampaign(), TestDeviceAnnouncements() (+13 more)

### Community 46 - "Feature"
Cohesion: 0.10
Nodes (16): FeatureEffects, parseFeatureSet(), parseUses(), SaveFeature(), UsesLabel(), CustomMod, Feature, Uses (+8 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.10
Nodes (30): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+22 more)

### Community 48 - "Hub"
Cohesion: 0.20
Nodes (4): ClientInfo, goneDevice, TestFiveToolsClassLevelUp(), Hub

### Community 49 - "newTestEnv"
Cohesion: 0.03
Nodes (127): TestMarkdown(), nullID(), Path(), TestPath(), TestPathPanicsOnWrongIDCount(), activeFight(), TestCombatantNamesFollowSource(), TestConditionExpiresOnTurn() (+119 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (166): TestUpdateHandsOverToMain(), TestNamesMatchGo(), Defense, TestDecode(), TestCoreTraits(), TestEquipmentOptions(), TestSkillChoice(), TestFiveToolsBooks() (+158 more)

### Community 51 - "floating_focus_manager.js"
Cohesion: 0.23
Nodes (17): addPreviouslyFocusedElement(), clearDisconnectedPreviouslyFocusedElements(), createFocusGuard(), enqueueFocus(), getEventType(), getFirstTabbableElement(), getFloatingFocusElement(), getPreviouslyFocusedElement() (+9 more)

### Community 52 - "Release Workflow"
Cohesion: 0.10
Nodes (19): GH_TOKEN, VERSION, jobs, release, name, permissions, contents, tags (+11 more)

### Community 53 - "useListNavigation"
Cohesion: 0.24
Nodes (12): doSwitch(), isCrossOrientationCloseKey(), isCrossOrientationOpenKey(), isMainOrientationKey(), isMainOrientationToEndKey(), isVirtualClick(), isVirtualPointerEvent(), useListNavigation() (+4 more)

### Community 54 - "Topic"
Cohesion: 0.14
Nodes (7): countingHandler, event, fakeHandler, Topic, TopicKind, noteTopics(), heldTopics

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseEffects"
Cohesion: 0.09
Nodes (16): LevelUpChoice, TestArmorGrants(), TestSlotMaxima(), armorCondition(), columnInts(), ParseEffects(), parseProfs(), TestParseEffects() (+8 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.06
Nodes (35): deny, files, rules, generated, paths, rules, formatters, enable (+27 more)

### Community 58 - "Pending"
Cohesion: 0.16
Nodes (4): PendingState, randomID(), Pending, PendingKind

### Community 59 - "select_templ.go"
Cohesion: 0.04
Nodes (65): Defenses, Content(), Group(), initialValue(), Item(), itemLabel(), Label(), Select() (+57 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "LinkTarget"
Cohesion: 0.22
Nodes (13): targetColumns(), LinkTarget, docLinks(), fromHomeMentions(), homeMentions(), invert(), rewriteDocMentions(), tableMentions() (+5 more)

### Community 62 - "Open"
Cohesion: 0.08
Nodes (31): linkTarget, migration, apply(), loadMigrations(), Migrate(), Open(), openPool(), linkTargets() (+23 more)

### Community 63 - "Part"
Cohesion: 0.10
Nodes (14): Part, Skill, ItemData, TestModifier(), skillByKey(), TestDualWield(), damageLabel(), Weapon (+6 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "App"
Cohesion: 0.02
Nodes (64): FromContext(), GetImageRow, Campaign, GetBlockRow, CanChangeSubclass(), CanCharacter(), CanUsePreset(), TestCanChangeSubclass() (+56 more)

### Community 66 - "starterEnv"
Cohesion: 0.30
Nodes (10): testEnv, pickerTicks(), serveStarterSets(), starterEnv(), TestImportsTickFromCampaignOnly(), TestPartialDownloadTicks(), TestPickerKeepsJobTicks(), TestSourcesCardStarterSets() (+2 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "Command"
Cohesion: 0.08
Nodes (45): Amount, CondOpKind, Effects, userText, parseFeature(), parseSet(), parseSpell(), parseCoin() (+37 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - "ftPrerequisite"
Cohesion: 0.14
Nodes (14): ArmorData, ftClassFeature, ftClassRefs, ftItem, o5eArmor, ftArmor(), ftCode(), ftItemData() (+6 more)

### Community 72 - "internal/web"
Cohesion: 0.12
Nodes (14): EffectMods(), TestValidateEffectMods(), TestWithEffects(), ValidateEffectMods(), Gotchas, Handlers, internal/web, TestKeepsBodyNewCharacter() (+6 more)

### Community 73 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 74 - "ParseAidedd"
Cohesion: 0.20
Nodes (19): abilityMod(), ParseAidedd(), statLabel(), textLines(), firstInt(), TestParseAidedd(), ParsePlainPage(), attr() (+11 more)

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

### Community 83 - ".editEntity"
Cohesion: 0.12
Nodes (10): Entity, Fields, ParseFields(), entityTopics(), linkEntityLook(), saveFieldLinks(), SetEntityCurrentImageParams, ToggleEntityImageRevealedParams (+2 more)

### Community 85 - "redirect.go"
Cohesion: 0.15
Nodes (6): keepAwake(), newConnListener(), route(), SplitTLS(), connListener, peekedConn

### Community 86 - "rosterCard"
Cohesion: 0.32
Nodes (9): deviceRow(), rosterCard(), devicesWhere(), Roster, agoTime(), deviceLabel(), rosterHP(), Device (+1 more)

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.08
Nodes (33): Player(), TestCanAddSources(), TestCanRemoveCondition(), BenchmarkCompendiumFacets(), BenchmarkCompendiumList(), BenchmarkCompendiumSearch(), BenchmarkEncounterState(), BenchmarkImportReview() (+25 more)

### Community 96 - "fields.js"
Cohesion: 0.18
Nodes (14): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+6 more)

### Community 98 - "live.js"
Cohesion: 0.33
Nodes (4): bindings(), reload(), roots(), within()

### Community 100 - "run"
Cohesion: 0.18
Nodes (14): parseFlags(), TestParseFlags(), Config, lookupFunc, describe(), fromLookup(), Load(), newValidator() (+6 more)

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.07
Nodes (49): WriteTakeHome(), eventually(), testEnv, phoneGet(), phoneUpload(), shortLinger(), TestAtHomeNoteRules(), TestBringBack() (+41 more)

### Community 103 - "newFixture"
Cohesion: 0.06
Nodes (37): fixture, tokens, loopbackHostOnly(), main(), run(), TestLoopbackHostOnly(), openBrowser(), normalize() (+29 more)

### Community 104 - ".Router"
Cohesion: 0.33
Nodes (3): RequireAdmin(), sameOriginOnly(), useValidateTag()

### Community 105 - "cert.go"
Cohesion: 0.12
Nodes (15): Fingerprint(), generate(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname(), TestKeyFileIsPrivate() (+7 more)

### Community 106 - "toast_templ.go"
Cohesion: 0.39
Nodes (7): Toast(), Toaster(), toastIcon(), toastListItem(), Props, ToasterProps, Type

### Community 107 - "ftBook"
Cohesion: 0.16
Nodes (17): ftBook, ftRec, each(), ftCastingTime(), ftCopyTargets(), ftDecode(), ftPrerequisite(), ftRecords() (+9 more)

### Community 108 - "Book"
Cohesion: 0.11
Nodes (26): rawBook, bookGroup(), fetchBooks(), FiveTools2024Set(), FiveToolsBooks(), Book, ImportedFiveTools(), normalizeBooks() (+18 more)

### Community 111 - "planBringBack"
Cohesion: 0.10
Nodes (28): sheetMap, addedRemoved(), describe(), diffNames(), finish(), GroupDiff, GroupKeys(), GroupLabel() (+20 more)

### Community 112 - "mirror"
Cohesion: 0.21
Nodes (11): bookWriter, mirror, downloadBook(), fetchJSON(), filterDoc(), replaceDir(), TestMirrorGetMissingFile(), DownloadOpen5e() (+3 more)

### Community 116 - "buildReview"
Cohesion: 0.10
Nodes (26): buildReview(), categoryKey(), cell(), columnOverview(), formValues(), guessMapping(), headerScore(), httpHost() (+18 more)

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - ".source"
Cohesion: 0.11
Nodes (19): ParsePageURL(), TestParsePageURL(), UpsertCompendiumEntryParams, testEnv, TestEntryAlsoInAndCrossRefs(), TestFiveToolsGMOnly(), TestFiveToolsImportRunning(), TestFiveToolsRemove() (+11 more)

### Community 123 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 124 - "errBodyWriter"
Cohesion: 0.43
Nodes (3): errorText(), TestErrorText(), errBodyWriter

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
Cohesion: 0.11
Nodes (24): Entry, fixture, fixtures, normalizer, o5eProperty, Source, TestOpen5eHabitats(), TestOpen5eMastery() (+16 more)

### Community 135 - "Queries"
Cohesion: 0.03
Nodes (135): HomeManifest, TakeHomeBaseCharacter, TakeHomeCampaign, TakeHomeFallback, TakeHomeLevelUp, TakeHomeManifest, ListCharacterImagesRow, Queries (+127 more)

### Community 136 - "alert_templ.go"
Cohesion: 0.06
Nodes (38): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+30 more)

### Community 137 - "WeaponKind"
Cohesion: 0.67
Nodes (3): parseMastery(), TestWeaponKind(), WeaponKind()

### Community 139 - "ftSpell"
Cohesion: 0.50
Nodes (5): ftDistance, ftSpell, ftAmount(), ftDuration(), ftRange()

### Community 140 - ".Entry"
Cohesion: 0.09
Nodes (29): HomebrewOwner, MonsterAction, addEntry(), setStat(), TestHomebrew(), MonsterData, TestTokensReadAsLabels(), HomebrewInput (+21 more)

### Community 143 - "run.sh"
Cohesion: 0.56
Nodes (8): alive(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged(), unlock()

### Community 147 - "busyIndicator"
Cohesion: 0.13
Nodes (16): SwitchFeature, SwitchPlan, FiveToolsProgress(), importBar(), jobNotice(), srdForm(), starterSet(), StarterSets() (+8 more)

### Community 148 - "main"
Cohesion: 0.15
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 176 - "parseMod"
Cohesion: 0.50
Nodes (4): findMod(), newMod(), parseMod(), IsModTarget()

### Community 178 - "Browser check"
Cohesion: 0.33
Nodes (5): Browser check, Roles, Saved states, The test instance, You are alone

### Community 179 - "dev:changed"
Cohesion: 0.40
Nodes (5): cmds, method, sources, exclude, dev:changed

### Community 180 - "release.sh"
Cohesion: 0.83
Nodes (3): die(), newer(), release.sh script

### Community 181 - "Sheet"
Cohesion: 0.03
Nodes (105): EquipmentItem, internal/compendium, Cantrips(), CoreTraits(), EquipmentOptions(), firstTable(), EquipmentOption, LevelSpells() (+97 more)

### Community 182 - "systemd-units.sh"
Cohesion: 0.83
Nodes (3): die(), render(), systemd-units.sh script

### Community 185 - "booksUsed"
Cohesion: 0.13
Nodes (9): featureSwitch, Pin, featureNames(), SubclassRef, planSwitch(), sameSlug(), booksUsed(), TestBooksUsed() (+1 more)

### Community 186 - "ParseSheet"
Cohesion: 0.09
Nodes (43): TestUpgradeSheet(), ParseSheet(), homeTableSheet(), TestChangeSubclass(), TestLevelUpEpicBoon(), TestLevelUpFeatRaisesCon(), TestLevelUpFeats(), TestLevelUpFeatWithoutASI() (+35 more)

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 192 - "viewerCtx"
Cohesion: 0.20
Nodes (8): CanAddSources(), notFoundIsNil(), parseLiveKey(), WithCampaign(), liveKey, liveKind, liveView, viewerCtx

### Community 193 - "release"
Cohesion: 0.67
Nodes (3): cmds, desc, release

### Community 194 - "dev:generate"
Cohesion: 0.29
Nodes (7): cmd, if, cmds, generates, internal, sources, dev:generate

### Community 195 - "lint"
Cohesion: 0.50
Nodes (4): cmds, desc, silent, lint

### Community 197 - "test"
Cohesion: 0.67
Nodes (3): test, cmds, desc

### Community 198 - "use_collapsible_panel.js"
Cohesion: 0.53
Nodes (8): close(), getAnimationType(), getDimensions(), measureWithoutLayoutStyles(), mount(), open(), setDimensions(), statusOf()

### Community 200 - "tasks"
Cohesion: 0.11
Nodes (18): cmds, cmds, desc, cmds, desc, cmds, internal, cmds (+10 more)

### Community 201 - "github.com/a-h/templ.Component"
Cohesion: 0.05
Nodes (119): ContentProps, ctxKey, ctxState, DescriptionProps, FooterProps, HeaderProps, OverlayProps, PortalProps (+111 more)

### Community 205 - "run:before"
Cohesion: 0.27
Nodes (6): cmds, desc, cmds, desc, run:before, run:test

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

### Community 218 - ".reports"
Cohesion: 0.22
Nodes (16): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+8 more)

## Knowledge Gaps
- **38 isolated node(s):** `npx`, `@playwright/mcp`, `DATA_DIR`, `gm-session-manager`, `testEnv` (+33 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 572 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **66 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `App` connect `App` to `compendium_templ.go`, `CompendiumKind`, `context.Context`, `Queries`, `Visibility`, `.combatantHP`, `Viewer`, `busyIndicator`, `State`, `handoff`, `Hub`, `newTestEnv`, `testing.T`, `Sheet`, `Topic`, `reqLog`, `Pending`, `Open`, `viewerCtx`, `.editEntity`, `newFixture`, `.Router`, `cert.go`, `Book`, `.importParam`?**
  _High betweenness centrality (0.048) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _38 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.14843185431420725 - nodes in this community are weakly interconnected._
- **Why does `Path()` connect `newTestEnv` to `compendium_templ.go`, `CompendiumKind`, `takehome_test.go`, `report`, `SheetView`, `Queries`, `alert_templ.go`, `Habitat`, `Visibility`, `Store`, `Viewer`, `busyIndicator`, `github.com/a-h/templ.Attributes`, `CombatantView`, `TestBringBackAccept`, `nullID`, `CN`, `tabs_templ.go`, `WizardView`, `testing.T`, `Sheet`, `ParseSheet`, `select_templ.go`, `Open`, `App`, `starterEnv`, `internal/web`, `github.com/a-h/templ.Component`, `ParseWiki`, `.editEntity`, `rosterCard`, `Player`, `.reports`, `newPlayerEnv`, `.importParam`, `.source`?**
  _High betweenness centrality (0.040) - this node is a cross-community bridge._
- **Should `CompendiumKind` be split into smaller, more focused modules?**
  _Cohesion score 0.034504523458868085 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `internal/web`, `newTestEnv`, `Command`, `notes.js`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._