# Graph Report - gm-session-manager  (2026-11-29)

## Corpus Check
- 451 files · ~796,009 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 67 file(s) not represented in the graph (top: .templ 53, (none) 4, .css 4)

## Summary
- 5946 nodes · 31847 edges · 224 communities (158 shown, 66 thin omitted)
- Extraction: 90% EXTRACTED · 10% INFERRED · 0% AMBIGUOUS · INFERRED: 3139 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `454a4e80`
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
- .attachmentsDir
- CompendiumPath
- encoding/json.RawMessage
- select.js
- database/sql.NullInt64
- Sheet
- Slugify
- floating_ui_dom.js
- Viewer
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- ParseArmorTraining
- ImagePage
- notes.js
- notes.js
- popover.js
- github.com/a-h/templ.Attributes
- Project Rules (CLAUDE.md, README)
- Item
- CombatantView
- TestBringBackAccept
- app.js
- tabbable.js
- useDismiss
- nullID
- dialog_templ.go
- command.js
- dialog.js
- Layout
- ParseWikidot
- tooltip.js
- TestTakeHomeDownload
- tabs_templ.go
- WizardView
- ParseSheet
- composite.js
- viewerCtx
- Feature
- vendorjs/main.go
- alert_templ.go
- newTestEnv
- testing.T
- floating_focus_manager.js
- Release Workflow
- useListNavigation
- .source
- shadcn-templ Config
- ParseEffects
- golangci-lint Config
- Open
- Input
- radiogroup.js
- DownloadFiveTools
- CompendiumView
- Weapon
- sqlc Config
- App
- Visibility
- Claude Settings
- Command
- use_transition_status.js
- playwright
- ftPrerequisite
- Spell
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
- storeSource
- Lint and Release Rules
- redirect.go
- SourcePriority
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
- Import
- TextData
- cert_test.go
- cert.go
- ftBook
- Book
- BlockEditor
- planBringBack
- Client
- NewClient
- guessMapping
- vars
- popover_templ.go
- looseString
- errBodyWriter
- Pending
- task
- Before/after pairs
- env
- jsconfig.json
- open5e.go
- run
- Queries
- .href
- IMPORT_LINK_ROW
- IMPORT_LINK_FIELD
- WeaponKind
- .Entry
- database/sql.NullString
- run.sh
- capReader
- normalize_test.go
- StarterSets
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
- Facet
- sourceUsedError
- Browser check
- dev:changed
- release.sh
- Command
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- Hub
- planSwitch
- compendiumSummary
- dev:build
- net.IP
- build.sh
- before
- Topic
- release
- dev:generate
- lint
- experiments
- test
- use_collapsible_panel.js
- pause_windows.go
- tasks
- ftItemData
- lint.sh
- starterEnv
- .Router
- run:before
- collapsible.js
- facetPicked
- rosterCard
- dev:migrations
- run
- run:test-player
- internal/web
- tooltip_templ.go
- ParseFiveTools
- EquipmentOption
- TestCleanDownloads
- ListSharedWithRow
- .reports
- db/CLAUDE.md
- SearchReadableBlocksRow
- IMPORT_STATUS_SHARED
- ListEntrySourcesBySlugsParams

## God Nodes (most connected - your core abstractions)
1. `App` - 472 edges
2. `Path()` - 350 edges
3. `newTestEnv()` - 214 edges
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

## Communities (224 total, 66 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.15
Nodes (61): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+53 more)

### Community 1 - "CompendiumKind"
Cohesion: 0.05
Nodes (27): dataFor(), CountCompendiumRow, ListHomebrewByOwnerRow, ListHomebrewRow, CompendiumKind, CopyKey(), CountSharedByKindParams, CountSharedByKindRow (+19 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (126): keepAwake(), HomebrewOwner, sourceFormat, TestHomebrew(), bindFiveToolsImages(), ftsQuery(), SaveHomebrew(), Search() (+118 more)

### Community 3 - "takehome_test.go"
Cohesion: 0.08
Nodes (35): HomeManifest, TakeHomeCampaign, TakeHomeManifest, IsLoopback(), TestIsLoopback(), writeFile(), Kind, ManifestKind() (+27 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "report"
Cohesion: 0.14
Nodes (16): Links, pmMark, pmNode, writer, applyMarks(), escape(), Markdown(), plain() (+8 more)

### Community 6 - "SheetView"
Cohesion: 0.04
Nodes (146): Verbs(), TestHelpVerbs(), Slot, Signed(), Field, Button(), Variant, Action() (+138 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - ".attachmentsDir"
Cohesion: 0.07
Nodes (13): Attachment, firstLine(), folderName(), mdLinkText(), saveScreenshot(), slugify(), TestFolderName(), csvSource() (+5 more)

### Community 9 - "CompendiumPath"
Cohesion: 0.03
Nodes (133): ListEntryCopiesRow, ListMonstersByNameRow, SearchCompendiumRow, Habitat, UI conventions, Badge(), Scripts(), Cell() (+125 more)

### Community 10 - "encoding/json.RawMessage"
Cohesion: 0.07
Nodes (47): ftClass, ftCopyRef, ftEntry, ftFeat, ftModOp, ftMonster, ftNamed, ftRace (+39 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "database/sql.NullInt64"
Cohesion: 0.02
Nodes (67): Combatant, Condition, Encounter, CreateConditionParams, ListCombatantsRow, ListHomeCharactersRow, EffectEnd, EncounterStatus (+59 more)

### Community 13 - "Sheet"
Cohesion: 0.06
Nodes (25): TestResistances(), TestSlotMaxima(), TestExplainSums(), ArmorEffect(), Sum(), TestExplainDamage(), classAbility(), ClassLevel (+17 more)

### Community 14 - "Slugify"
Cohesion: 0.08
Nodes (41): internal/compendium, Cantrips(), firstTable(), LevelSpells(), OptionPrerequisite(), Options(), SkillChoice(), TestOptions() (+33 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "Viewer"
Cohesion: 0.05
Nodes (61): ListCharacterNamesRow, GetBlockRow, internal/perm, Entity, Fields, Look, ParseFields(), VisibleEntity() (+53 more)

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
Cohesion: 0.16
Nodes (9): armorGrants(), armorKinds(), armorOnly(), armorSourceKey(), ArmorTrainingText(), ParseArmorTraining(), TestArmorTrainingTextReadsBack(), TestParseArmorTraining() (+1 more)

### Community 21 - "ImagePage"
Cohesion: 0.09
Nodes (30): ListImageCharactersRow, ListEntityFieldBacklinksRow, ListImageEntitiesRow, ListBacklinksRow, attrString(), generateSVG(), getIconContent(), Props (+22 more)

### Community 22 - "notes.js"
Cohesion: 0.14
Nodes (21): nodeActions(), openWeb(), closeMenu(), imagesIn(), imageSrc(), isGM(), isImage(), KEEP_IMAGES (+13 more)

### Community 23 - "notes.js"
Cohesion: 0.11
Nodes (8): ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, json(), links(), randomID(), sync()

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (182): Props, Props, Variant, Props, Size, ActionProps, ContentProps, DescriptionProps (+174 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "Item"
Cohesion: 0.24
Nodes (5): findItem(), parseArmor(), parseItem(), ensureItem(), Item

### Community 28 - "CombatantView"
Cohesion: 0.10
Nodes (37): addCombatantForm(), addCombatants(), beingBadge(), combatantChip(), combatantName(), combatantRow(), conditionDialog(), conditionList() (+29 more)

### Community 29 - "TestBringBackAccept"
Cohesion: 0.13
Nodes (24): TakeHome, testEnv, mentionDoc(), newExtrasEnv(), TestBringBackAcceptExtras(), TestBringBackAcceptFiles(), TestBringBackStaleExtras(), TestNewCharacterFromGM() (+16 more)

### Community 30 - "app.js"
Cohesion: 0.07
Nodes (29): addSharedHeads(), checkLink(), checkLinks(), clearDisplay(), clearSourceSelection(), commandChoices(), commandHint(), commandState() (+21 more)

### Community 31 - "tabbable.js"
Cohesion: 0.14
Nodes (28): activeElement(), appendCandidates(), appendMatchingElements(), contains(), disableFocusInside(), enableFocusInside(), focusable(), getComposedChildren() (+20 more)

### Community 32 - "useDismiss"
Cohesion: 0.19
Nodes (25): contains(), getTarget(), isLastTraversableNode(), normalizeBubbles(), useDismiss(), addTargetEventListenerOnce(), close(), closeOnEscapeKeyDown() (+17 more)

### Community 33 - "nullID"
Cohesion: 0.10
Nodes (36): DeathSaves, deathFix(), effectFix, TestDeathClearsConditions(), TestMonsterAtZeroHPUnaffected(), TestQuickFormCritAtZeroHP(), TestTrackerCritAtZeroHP(), TestTrackerRefusesWhileDead() (+28 more)

### Community 34 - "dialog_templ.go"
Cohesion: 0.07
Nodes (62): ContentProps, ctxKey, ctxState, DescriptionProps, FooterProps, HeaderProps, OverlayProps, PortalProps (+54 more)

### Community 35 - "command.js"
Cohesion: 0.18
Nodes (24): activateItem(), commandScore(), commandScoreInner(), filterItems(), findNextSibling(), findPreviousSibling(), formatInput(), getSelectedItem() (+16 more)

### Community 36 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 37 - "Layout"
Cohesion: 0.08
Nodes (61): What to check, MediaProps, MediaVariant, Content(), Description(), Empty(), Header(), Media() (+53 more)

### Community 38 - "ParseWikidot"
Cohesion: 0.10
Nodes (30): block, ClassFeature, CoreTraits(), TestCoreTraits(), ClassData, dnd5eFeatures(), TestFiveToolsCoreTraitsShapes(), withCoreTraits() (+22 more)

### Community 39 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 40 - "TestTakeHomeDownload"
Cohesion: 0.22
Nodes (7): TestTakeHomeCarriesMadeAtHomeToken(), hasBlock(), readZip(), TestTakeHomeDialog(), TestTakeHomeDownload(), TestTakenHomeBadge(), takeHomeSeed

### Community 41 - "tabs_templ.go"
Cohesion: 0.08
Nodes (47): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+39 more)

### Community 42 - "WizardView"
Cohesion: 0.07
Nodes (59): Props, Props, Checkbox(), initialChecked(), Combobox(), Content(), ItemData, initialValue() (+51 more)

### Community 43 - "ParseSheet"
Cohesion: 0.09
Nodes (44): ParseSheet(), homeTableSheet(), TestLevelUpEpicBoon(), TestLevelUpFeatRaisesCon(), TestLevelUpFeats(), TestLevelUpFeatWithoutASI(), TestLevelUpGoneSubclass(), TestLevelUpInvocations() (+36 more)

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.20
Nodes (8): CanAddSources(), notFoundIsNil(), parseLiveKey(), WithCampaign(), liveKey, liveKind, liveView, viewerCtx

### Community 46 - "Feature"
Cohesion: 0.08
Nodes (22): FeatureEffects, findMod(), newMod(), parseFeatureSet(), parseMod(), parseUses(), AddFeat(), SaveFeature() (+14 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.10
Nodes (30): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+22 more)

### Community 48 - "alert_templ.go"
Cohesion: 0.09
Nodes (25): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+17 more)

### Community 49 - "newTestEnv"
Cohesion: 0.03
Nodes (125): TestMarkdown(), nullID(), Path(), TestPath(), TestPathPanicsOnWrongIDCount(), Tests, activeFight(), TestCombatantNamesFollowSource() (+117 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (140): TestUpdateHandsOverToMain(), TestNamesMatchGo(), TestDecode(), RemoveSourceDir(), TestRemoveSourceDir(), TestPageClientRedirect(), TestArmorTrainingGrantsAndRemoval(), TestArmorUntrained() (+132 more)

### Community 51 - "floating_focus_manager.js"
Cohesion: 0.23
Nodes (17): addPreviouslyFocusedElement(), clearDisconnectedPreviouslyFocusedElements(), createFocusGuard(), enqueueFocus(), getEventType(), getFirstTabbableElement(), getFloatingFocusElement(), getPreviouslyFocusedElement() (+9 more)

### Community 52 - "Release Workflow"
Cohesion: 0.10
Nodes (19): GH_TOKEN, VERSION, jobs, release, name, permissions, contents, tags (+11 more)

### Community 53 - "useListNavigation"
Cohesion: 0.24
Nodes (12): doSwitch(), isCrossOrientationCloseKey(), isCrossOrientationOpenKey(), isMainOrientationKey(), isMainOrientationToEndKey(), isVirtualClick(), isVirtualPointerEvent(), useListNavigation() (+4 more)

### Community 54 - ".source"
Cohesion: 0.11
Nodes (19): ParsePageURL(), TestParsePageURL(), UpsertCompendiumEntryParams, testEnv, TestEntryAlsoInAndCrossRefs(), TestFiveToolsGMOnly(), TestFiveToolsImportRunning(), TestFiveToolsRemove() (+11 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseEffects"
Cohesion: 0.09
Nodes (19): LevelUpChoice, TestArmorGrants(), armorCondition(), columnInts(), ParseEffects(), parseProfs(), TestParseEffects(), TestParseProfs() (+11 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - "Open"
Cohesion: 0.09
Nodes (30): migration, TestMain(), apply(), loadMigrations(), Migrate(), Open(), openPool(), openTemp() (+22 more)

### Community 59 - "Input"
Cohesion: 0.03
Nodes (106): Defense, ImageCategory, TestDefenses(), Defenses, ParseDefenses(), Description(), Field(), Group() (+98 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "DownloadFiveTools"
Cohesion: 0.07
Nodes (41): EquipmentOptions(), TestEquipmentOptions(), parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets(), TestFiveToolsEdition(), TestFiveToolsMagicVariants() (+33 more)

### Community 62 - "CompendiumView"
Cohesion: 0.17
Nodes (10): ListHomebrewLinksRow, TestHrefKeepsPicksOfSelectedKinds(), compendiumClear(), compendiumFilterCount(), compendiumQState(), CompendiumSearch(), facetBody(), facetPicked() (+2 more)

### Community 63 - "Weapon"
Cohesion: 0.12
Nodes (10): Part, Skill, TestModifier(), skillByKey(), TestDualWield(), damageLabel(), Weapon, Modifier() (+2 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "App"
Cohesion: 0.03
Nodes (43): Identity, FromContext(), Campaign, Notes, browsePageSize(), compendiumBack(), compendiumPath(), ImportSummary() (+35 more)

### Community 66 - "Visibility"
Cohesion: 0.08
Nodes (24): NoteBlock, Visibility, TakeHomeBlock, TakeHomeBlockFile, filesToSave(), ownerBlocks(), planNotes(), fileBlock() (+16 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "Command"
Cohesion: 0.08
Nodes (37): Amount, userText, parseProf(), parseProfSet(), parseSpell(), setIn(), parseCoin(), parseInspiration() (+29 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - "ftPrerequisite"
Cohesion: 0.24
Nodes (7): ftClassFeature, ftClassRefs, ftCode(), ftPrerequisite(), keepReferencedFeatures(), featuresSearchText(), ftFeatureKey()

### Community 72 - "Spell"
Cohesion: 0.13
Nodes (18): FreeCast(), SwapFeatSpell(), LevelUpPlan, Spell, addClassSpells(), spellNeed(), TestSpellNeed(), featList() (+10 more)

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

### Community 83 - "storeSource"
Cohesion: 0.16
Nodes (11): Site, Source, TestStoreSourceRollsBackOnAfterSave(), fiveToolsPage(), storeSource(), upsert(), Page, pageSource() (+3 more)

### Community 85 - "redirect.go"
Cohesion: 0.26
Nodes (5): newConnListener(), route(), SplitTLS(), connListener, peekedConn

### Community 86 - "SourcePriority"
Cohesion: 0.15
Nodes (21): CountEntriesBySourceRow, CountSharedBySourceRow, Empty(), fromTable(), homeLabel(), homeSource(), TestSourceOrigin(), lostDot() (+13 more)

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.09
Nodes (32): Player(), TestCanAddSources(), TestCanRemoveCondition(), BenchmarkCompendiumFacets(), BenchmarkCompendiumList(), BenchmarkCompendiumSearch(), BenchmarkEncounterState(), BenchmarkImportReview() (+24 more)

### Community 96 - "fields.js"
Cohesion: 0.18
Nodes (14): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+6 more)

### Community 98 - "live.js"
Cohesion: 0.33
Nodes (4): bindings(), reload(), roots(), within()

### Community 100 - "run"
Cohesion: 0.22
Nodes (12): Config, lookupFunc, describe(), fromLookup(), Load(), newValidator(), Player(), lookupMap() (+4 more)

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.07
Nodes (51): eventually(), testEnv, phoneGet(), phoneUpload(), TestAtHomeNoteRules(), TestBringBack(), TestHandoffExpiresAndReplaces(), TestHandoffNoNetwork() (+43 more)

### Community 103 - "Import"
Cohesion: 0.04
Nodes (74): fixture, tokens, constantTimeEqual(), credentialsMatch(), isCleared(), newFixture(), serve(), TestCredentialsMatch() (+66 more)

### Community 104 - "TextData"
Cohesion: 0.15
Nodes (15): TextData, parseSet(), SizeNamed(), Spellbook(), TestSpellbook(), CountWord(), textMarkdown(), takenFeat() (+7 more)

### Community 105 - "cert_test.go"
Cohesion: 0.24
Nodes (11): main(), run(), Fingerprint(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname() (+3 more)

### Community 106 - "cert.go"
Cohesion: 0.15
Nodes (4): generate(), serveSplit(), TestSplitTLS(), TestSplitTLSSilentConn()

### Community 107 - "ftBook"
Cohesion: 0.12
Nodes (23): ftBook, ftDistance, ftRec, each(), ftAmount(), ftCastingTime(), ftCopyTargets(), ftDecode() (+15 more)

### Community 108 - "Book"
Cohesion: 0.11
Nodes (27): bookWriter, mirror, rawBook, bookGroup(), downloadBook(), fetchBooks(), filterDoc(), FiveTools2024Set() (+19 more)

### Community 111 - "planBringBack"
Cohesion: 0.15
Nodes (19): sheetMap, addedRemoved(), describe(), diffNames(), finish(), GroupDiff, GroupKeys(), GroupLabel() (+11 more)

### Community 112 - "Client"
Cohesion: 0.10
Nodes (11): countingHandler, fakeHandler, Handler, message, patchMessage, viewPatch, Client, Diff() (+3 more)

### Community 113 - "NewClient"
Cohesion: 0.18
Nodes (22): isDevice(), New(), NewClient(), drain(), TestApprovedSurvivesDisconnect(), TestCatchUp(), TestCompendiumReachesEveryCampaign(), TestDeviceAnnouncements() (+14 more)

### Community 116 - "guessMapping"
Cohesion: 0.14
Nodes (16): categoryKey(), cell(), columnOverview(), guessMapping(), headerScore(), httpHost(), isHTTPLink(), keepValues() (+8 more)

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - "popover_templ.go"
Cohesion: 0.19
Nodes (12): Description(), state(), triggerID(), Align, ContentProps, ctxKey, ctxState, DescriptionProps (+4 more)

### Community 123 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 124 - "errBodyWriter"
Cohesion: 0.43
Nodes (3): errorText(), TestErrorText(), errBodyWriter

### Community 125 - "Pending"
Cohesion: 0.14
Nodes (4): PendingState, randomID(), Pending, PendingKind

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

### Community 134 - "run"
Cohesion: 0.33
Nodes (4): loopbackHostOnly(), parseFlags(), TestLoopbackHostOnly(), TestParseFlags()

### Community 135 - "Queries"
Cohesion: 0.03
Nodes (128): TakeHomeFallback, TakeHomeLevelUp, ListCharacterImagesRow, Queries, Character, Campaign(), CharacterFileName(), fileSlug() (+120 more)

### Community 136 - ".href"
Cohesion: 0.32
Nodes (4): FacetDefs(), Picks, ReadPicks(), TestReadPicks()

### Community 139 - "WeaponKind"
Cohesion: 0.40
Nodes (5): Completions(), parseMastery(), TestCompletions(), TestWeaponKind(), WeaponKind()

### Community 140 - ".Entry"
Cohesion: 0.09
Nodes (27): MonsterAction, addEntry(), setStat(), MonsterData, ValidKind(), TestTokensReadAsLabels(), HomebrewInput, HomebrewInputFor() (+19 more)

### Community 142 - "database/sql.NullString"
Cohesion: 0.05
Nodes (32): linkTarget, linkTargets(), targetColumns(), GetImageRow, LinkTarget, saveFieldLinks(), formIntQuery(), linkTarget() (+24 more)

### Community 143 - "run.sh"
Cohesion: 0.56
Nodes (8): alive(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged(), unlock()

### Community 145 - "normalize_test.go"
Cohesion: 0.33
Nodes (3): openBrowser(), normalize(), TestNormalize()

### Community 147 - "StarterSets"
Cohesion: 0.21
Nodes (8): FiveToolsProgress(), importBar(), jobNotice(), StarterSets(), FiveToolsJob, starterBase(), starterLive(), fiveToolsJob

### Community 148 - "main"
Cohesion: 0.15
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 176 - "Facet"
Cohesion: 0.15
Nodes (19): facetCond, FacetMatch, Facet, CountFacetValuesRow, TestCatchUpResistances(), testFacet(), TestFacetDomainsHaveColors(), TestFacetOptions() (+11 more)

### Community 178 - "Browser check"
Cohesion: 0.33
Nodes (5): Browser check, Roles, Saved states, The test instance, You are alone

### Community 179 - "dev:changed"
Cohesion: 0.40
Nodes (5): cmds, method, sources, exclude, dev:changed

### Community 180 - "release.sh"
Cohesion: 0.83
Nodes (3): die(), newer(), release.sh script

### Community 181 - "Command"
Cohesion: 0.03
Nodes (66): CondOpKind, Effects, Decode(), DecodeData(), SpellData, ListSubclassesOfRow, Character, CompendiumEntry (+58 more)

### Community 182 - "systemd-units.sh"
Cohesion: 0.83
Nodes (3): die(), render(), systemd-units.sh script

### Community 184 - "Hub"
Cohesion: 0.23
Nodes (4): ClientInfo, goneDevice, Hub, TestCloseSessionAndCharacter()

### Community 185 - "planSwitch"
Cohesion: 0.11
Nodes (13): featureSwitch, ftRaceAbility(), parseFeature(), Pin, featureNames(), SwitchFeature, SwitchPlan, PlanSourceSwitch() (+5 more)

### Community 186 - "compendiumSummary"
Cohesion: 0.17
Nodes (10): hrefQuery(), TestCompendiumSummary(), TestFacetGroupsClear(), TestFacetGroupsNoClearWhenNothingPicked(), TestFacetOptsKeepStalePick(), TestKindOptionsAll(), compendiumSummary(), facetGroup (+2 more)

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 189 - "net.IP"
Cohesion: 0.52
Nodes (5): LANAddresses(), PreferDefaultRoute(), preferFirst(), TestPreferFirst(), handoffIPs()

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 192 - "Topic"
Cohesion: 0.22
Nodes (6): event, stateHandler, Topic, TopicKind, noteTopics(), heldTopics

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

### Community 201 - "ftItemData"
Cohesion: 0.20
Nodes (11): ArmorData, ftItem, o5eArmor, ItemData, ftArmor(), ftItemData(), TestFiveToolsItemMastery(), armorData() (+3 more)

### Community 203 - "starterEnv"
Cohesion: 0.30
Nodes (10): testEnv, pickerTicks(), serveStarterSets(), starterEnv(), TestImportsTickFromCampaignOnly(), TestPartialDownloadTicks(), TestPickerKeepsJobTicks(), TestSourcesCardStarterSets() (+2 more)

### Community 204 - ".Router"
Cohesion: 0.29
Nodes (4): RequireAdmin(), TestHandlerErrors(), sameOriginOnly(), useValidateTag()

### Community 205 - "run:before"
Cohesion: 0.27
Nodes (6): cmds, desc, cmds, desc, run:before, run:test

### Community 206 - "collapsible.js"
Cohesion: 0.52
Nodes (6): apply(), isTrigger(), panelFor(), setOpen(), toggle(), triggerOf()

### Community 207 - "facetPicked"
Cohesion: 0.29
Nodes (8): KindFacets(), renderFragment(), TestCompendiumBrowseHasShell(), TestCompendiumSearchSlots(), facetBodyID(), facetKeys(), facetKinds(), facetPickedID()

### Community 208 - "rosterCard"
Cohesion: 0.40
Nodes (8): deviceRow(), rosterCard(), devicesWhere(), Roster, agoTime(), deviceLabel(), Device, RosterCharacter

### Community 209 - "dev:migrations"
Cohesion: 0.50
Nodes (4): cmds, method, sources, dev:migrations

### Community 210 - "run"
Cohesion: 0.67
Nodes (3): cmds, desc, run

### Community 211 - "run:test-player"
Cohesion: 0.67
Nodes (3): cmds, desc, run:test-player

### Community 212 - "internal/web"
Cohesion: 0.25
Nodes (7): EffectMods(), TestValidateEffectMods(), TestWithEffects(), ValidateEffectMods(), Gotchas, internal/web, TestPagesRender()

### Community 213 - "tooltip_templ.go"
Cohesion: 0.32
Nodes (7): DisableTrigger(), state(), ContentProps, ctxKey, ctxState, Props, Side

### Community 214 - "ParseFiveTools"
Cohesion: 0.33
Nodes (5): habitatsFrom(), FiveToolsImages(), TestHabitatsFrom(), ParseFiveTools(), TestParseFiveTools()

### Community 215 - "EquipmentOption"
Cohesion: 0.40
Nodes (5): EquipmentItem, EquipmentOption, TestOptionText(), EquipmentChoice, optionText()

### Community 216 - "TestCleanDownloads"
Cohesion: 0.67
Nodes (3): bookFolder(), CleanDownloads(), TestCleanDownloads()

### Community 218 - ".reports"
Cohesion: 0.22
Nodes (16): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+8 more)

## Knowledge Gaps
- **41 isolated node(s):** `npx`, `@playwright/mcp`, `DATA_DIR`, `gm-session-manager`, `testEnv` (+36 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 580 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **66 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `App` connect `App` to `compendium_templ.go`, `context.Context`, `takehome_test.go`, `Queries`, `.attachmentsDir`, `database/sql.NullInt64`, `Slugify`, `database/sql.NullString`, `Viewer`, `StarterSets`, `viewerCtx`, `newTestEnv`, `testing.T`, `Command`, `Hub`, `Open`, `net.IP`, `Topic`, `Spell`, `.Router`, `Import`, `Book`, `Client`, `Pending`?**
  _High betweenness centrality (0.051) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _41 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.1467331315648923 - nodes in this community are weakly interconnected._
- **Why does `Path()` connect `newTestEnv` to `compendium_templ.go`, `context.Context`, `report`, `SheetView`, `Queries`, `.attachmentsDir`, `CompendiumPath`, `database/sql.NullInt64`, `database/sql.NullString`, `Viewer`, `ImagePage`, `CombatantView`, `TestBringBackAccept`, `nullID`, `dialog_templ.go`, `Layout`, `TestTakeHomeDownload`, `tabs_templ.go`, `WizardView`, `ParseSheet`, `alert_templ.go`, `testing.T`, `Command`, `.source`, `Input`, `App`, `starterEnv`, `rosterCard`, `ParseWiki`, `internal/web`, `Player`, `.reports`, `newPlayerEnv`, `Import`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **Should `CompendiumKind` be split into smaller, more focused modules?**
  _Cohesion score 0.05263157894736842 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `newTestEnv`, `internal/web`, `notes.js`, `Command`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._