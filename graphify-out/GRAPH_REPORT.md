# Graph Report - gm-session-manager  (2026-11-29)

## Corpus Check
- 451 files · ~799,635 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 67 file(s) not represented in the graph (top: .templ 53, (none) 4, .css 4)

## Summary
- 5970 nodes · 31951 edges · 226 communities (155 shown, 71 thin omitted)
- Extraction: 90% EXTRACTED · 10% INFERRED · 0% AMBIGUOUS · INFERRED: 3154 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `23a048cb`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- Layout
- context.Context
- takehome_test.go
- createProvider
- report
- SheetView
- combobox.js
- Attachment
- combobox_templ.go
- encoding/json.RawMessage
- select.js
- condMods
- Item
- Sheet
- floating_ui_dom.js
- Viewer
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- ParseArmorTraining
- Open
- notes.js
- notes.js
- popover.js
- github.com/a-h/templ.Attributes
- Project Rules (CLAUDE.md, README)
- ImportView
- CombatantView
- TestBringBackAccept
- app.js
- tabbable.js
- useDismiss
- newEffectFix
- CN
- command.js
- dialog.js
- blockMenu
- ParseWikidot
- tooltip.js
- handoff
- tabs_templ.go
- ParseSheet
- time.Time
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
- IfElse
- radiogroup.js
- DownloadFiveTools
- mirror
- Weapon
- sqlc Config
- App
- parseHP
- Claude Settings
- Command
- use_transition_status.js
- playwright
- ftPrerequisite
- .facetOpts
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
- State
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
- ftRec
- cert_test.go
- cert.go
- ftBook
- Book
- BlockEditor
- Merge
- Client
- NewClient
- buildReview
- vars
- deathFix
- rewriteDocMentions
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
- github.com/a-h/templ.Component
- IMPORT_LINK_ROW
- IMPORT_LINK_FIELD
- builderOp
- .Entry
- ParseFiveTools
- run.sh
- capReader
- normalize_test.go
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
- names
- sourceUsedError
- Browser check
- dev:changed
- release.sh
- parseCommand
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- Hub
- planSwitch
- IMPORT_CAT_SOURCE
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
- HomeFileReview
- lint.sh
- starterEnv
- .Router
- run:before
- collapsible.js
- IMPORT_CAT_TARGET
- rosterCard
- dev:migrations
- run
- run:test-player
- WeaponKind
- .ListBlockStepsSince
- .ListImageLookAccess
- sourcesEnv
- CompendiumView
- .reports
- db/CLAUDE.md
- .ListItemsByCategory
- IMPORT_STATUS_SHARED
- .ListSpellsForClass
- .ListSubracesOf
- SearchReadableBlocksRow
- IMPORT_NOT_SAVED

## God Nodes (most connected - your core abstractions)
1. `App` - 474 edges
2. `Path()` - 354 edges
3. `newTestEnv()` - 216 edges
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
- `internal/compendium` --references--> `FiveToolsBooks()`  [INFERRED]
  internal/compendium/CLAUDE.md → internal/compendium/fivetools_books.go
- `internal/compendium` --references--> `DownloadFiveTools()`  [INFERRED]
  internal/compendium/CLAUDE.md → internal/compendium/fivetools_books.go
- `internal/compendium` --references--> `Import()`  [INFERRED]
  internal/compendium/CLAUDE.md → internal/compendium/importer.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Server-side visibility enforcement** — claude_server_side_visibility, claude_permissions_table, claude_note_block_visibility, claude_table_driven_tests [EXTRACTED 1.00]
- **Device identity and admin access model** — claude_session_tokens, claude_admin_rule, claude_identity_rule, claude_sessions_vs_game_sessions, readme_gm_other_device [INFERRED 0.85]
- **Command to live-view patch pipeline** — claude_commands_not_sheets, claude_minimal_ws_patches, claude_live_views, claude_ui_conventions [INFERRED 0.85]

## Communities (226 total, 71 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.15
Nodes (61): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+53 more)

### Community 1 - "Layout"
Cohesion: 0.07
Nodes (43): What to check, Scripts(), Separator(), Toast(), Toaster(), toastIcon(), toastListItem(), EntitiesPage() (+35 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (143): keepAwake(), SortSources(), writeOrder(), ListHomebrewByOwnerRow, ListHomebrewRow, ListImagesRow, Condition, Encounter (+135 more)

### Community 3 - "takehome_test.go"
Cohesion: 0.17
Nodes (25): writeFile(), readLimited(), ReadTakeHome(), plainTakeHome(), rewriteZip(), sampleBringBack(), sampleFallback(), sampleNewCharacter() (+17 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "report"
Cohesion: 0.14
Nodes (16): Links, pmMark, pmNode, writer, applyMarks(), escape(), Markdown(), plain() (+8 more)

### Community 6 - "SheetView"
Cohesion: 0.05
Nodes (107): Slot, Signed(), Action(), Card(), Content(), Description(), Header(), Title() (+99 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "Attachment"
Cohesion: 0.09
Nodes (11): Attachment, firstLine(), folderName(), mdLinkText(), saveScreenshot(), slugify(), TestFolderName(), saveSniffed() (+3 more)

### Community 9 - "combobox_templ.go"
Cohesion: 0.04
Nodes (80): Align, ChipProps, ChipsInputProps, ChipsProps, ContentProps, ctxKey, ctxState, EmptyProps (+72 more)

### Community 10 - "encoding/json.RawMessage"
Cohesion: 0.09
Nodes (30): ftClass, ftCopyRef, ftEntry, ftFeat, ftModOp, ftMonster, ftNamed, ftRace (+22 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "condMods"
Cohesion: 0.40
Nodes (4): isToggle(), condMods(), effectChip(), hasEffect()

### Community 13 - "Item"
Cohesion: 0.18
Nodes (8): findItem(), parseArmor(), ArmorEffect(), TestExplainDamage(), ensureItem(), Item, WornArmor, armorDetail()

### Community 14 - "Sheet"
Cohesion: 0.03
Nodes (135): EquipmentItem, internal/compendium, Cantrips(), EquipmentOptions(), firstTable(), EquipmentOption, LevelSpells(), OptionPrerequisite() (+127 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "Viewer"
Cohesion: 0.05
Nodes (61): ListCharacterNamesRow, Combatant, ListCombatantsRow, internal/perm, Fields, ParseFields(), VisibleEntity(), VisibleLooks() (+53 more)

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

### Community 21 - "Open"
Cohesion: 0.06
Nodes (38): linkTarget, migration, TestMain(), apply(), loadMigrations(), Migrate(), Open(), openPool() (+30 more)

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
Nodes (191): Props, Props, Size, ActionProps, ContentProps, DescriptionProps, FooterProps, HeaderProps (+183 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "ImportView"
Cohesion: 0.13
Nodes (20): ImageCategory, importCategories(), categoryRow(), columnOverview(), ImportCategoriesPart(), importCategoryList(), importFilterBar(), ImportReview() (+12 more)

### Community 28 - "CombatantView"
Cohesion: 0.06
Nodes (62): Props, Variant, Badge(), badgeClasses(), Description(), Header(), state(), Title() (+54 more)

### Community 29 - "TestBringBackAccept"
Cohesion: 0.12
Nodes (25): TakeHome, testEnv, mentionDoc(), newExtrasEnv(), TestBringBackAcceptExtras(), TestBringBackAcceptFiles(), TestBringBackStaleExtras(), TestNewCharacterFromGM() (+17 more)

### Community 30 - "app.js"
Cohesion: 0.07
Nodes (32): addSharedHeads(), checkLink(), checkLinks(), clearDisplay(), clearSourceSelection(), commandChoices(), commandHint(), commandState() (+24 more)

### Community 31 - "tabbable.js"
Cohesion: 0.14
Nodes (28): activeElement(), appendCandidates(), appendMatchingElements(), contains(), disableFocusInside(), enableFocusInside(), focusable(), getComposedChildren() (+20 more)

### Community 32 - "useDismiss"
Cohesion: 0.19
Nodes (25): contains(), getTarget(), isLastTraversableNode(), normalizeBubbles(), useDismiss(), addTargetEventListenerOnce(), close(), closeOnEscapeKeyDown() (+17 more)

### Community 33 - "newEffectFix"
Cohesion: 0.21
Nodes (20): TestMonsterAtZeroHPUnaffected(), acBonusForm(), effectFix, newEffectFix(), notes(), TestAllyEffects(), TestConcentrationCascade(), TestEffectFields() (+12 more)

### Community 34 - "CN"
Cohesion: 0.04
Nodes (140): ContentProps, ctxKey, ctxState, DescriptionProps, FooterProps, HeaderProps, OverlayProps, PortalProps (+132 more)

### Community 35 - "command.js"
Cohesion: 0.18
Nodes (24): activateItem(), commandScore(), commandScoreInner(), filterItems(), findNextSibling(), findPreviousSibling(), formatInput(), getSelectedItem() (+16 more)

### Community 36 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 37 - "blockMenu"
Cohesion: 0.07
Nodes (42): ListImageCharactersRow, ListEntityFieldBacklinksRow, ListImageEntitiesRow, ListBacklinksRow, Entity, Look, initials(), EntityDetail() (+34 more)

### Community 38 - "ParseWikidot"
Cohesion: 0.12
Nodes (25): block, CoreTraits(), TestCoreTraits(), TestFiveToolsCoreTraitsShapes(), withCoreTraits(), cellAt(), classTable(), featuresUnder() (+17 more)

### Community 39 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 40 - "handoff"
Cohesion: 0.21
Nodes (5): IsLoopback(), TestIsLoopback(), closeServers(), removeFile(), handoff

### Community 41 - "tabs_templ.go"
Cohesion: 0.08
Nodes (47): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+39 more)

### Community 42 - "ParseSheet"
Cohesion: 0.08
Nodes (45): ParseSheet(), homeTableSheet(), TestChangeSubclass(), TestLevelUpEpicBoon(), TestLevelUpFeatRaisesCon(), TestLevelUpFeats(), TestLevelUpFeatWithoutASI(), TestLevelUpGoneSubclass() (+37 more)

### Community 43 - "time.Time"
Cohesion: 0.02
Nodes (100): HomeManifest, TakeHomeBaseCharacter, TakeHomeCampaign, TakeHomeFallback, TakeHomeLevelUp, TakeHomeManifest, ListCharacterImagesRow, ListAttachmentFilesRow (+92 more)

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.21
Nodes (8): CanAddSources(), notFoundIsNil(), parseLiveKey(), WithCampaign(), liveKey, liveKind, liveView, viewerCtx

### Community 46 - "Feature"
Cohesion: 0.07
Nodes (27): FeatureEffects, findMod(), newMod(), parseFeature(), parseFeatureSet(), parseMod(), parseUses(), SaveFeature() (+19 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.10
Nodes (30): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+22 more)

### Community 48 - "alert_templ.go"
Cohesion: 0.08
Nodes (27): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+19 more)

### Community 49 - "newTestEnv"
Cohesion: 0.03
Nodes (133): TestMarkdown(), nullID(), Path(), TestPath(), TestPathPanicsOnWrongIDCount(), Gotchas, activeFight(), TestCombatantNamesFollowSource() (+125 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (159): TestUpdateHandsOverToMain(), TestNamesMatchGo(), Defense, TestDecode(), TestEquipmentOptions(), TestSkillChoice(), RemoveSourceDir(), TestRemoveSourceDir() (+151 more)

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
Nodes (18): ParsePageURL(), TestParsePageURL(), UpsertCompendiumEntryParams, testEnv, TestEntryAlsoInAndCrossRefs(), TestFiveToolsGMOnly(), TestFiveToolsImportRunning(), TestFiveToolsRemove() (+10 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseEffects"
Cohesion: 0.09
Nodes (16): LevelUpChoice, TestArmorGrants(), TestSlotMaxima(), armorCondition(), columnInts(), ParseEffects(), parseProfs(), TestParseEffects() (+8 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - "Open"
Cohesion: 0.09
Nodes (27): fixture, tokens, constantTimeEqual(), credentialsMatch(), isCleared(), newFixture(), serve(), TestCredentialsMatch() (+19 more)

### Community 59 - "IfElse"
Cohesion: 0.10
Nodes (39): SpellColumn(), Footer(), Label(), abilitySelect(), levelUpForm(), spellChecklist(), TestOptionText(), TestSpellCounts() (+31 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "DownloadFiveTools"
Cohesion: 0.13
Nodes (24): ClassFeature, ClassData, parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets(), TestFiveToolsEdition(), TestFiveToolsMagicVariants() (+16 more)

### Community 62 - "mirror"
Cohesion: 0.23
Nodes (9): bookWriter, mirror, downloadBook(), fetchJSON(), filterDoc(), filterSource(), TestMirrorGetMissingFile(), open5eFiles() (+1 more)

### Community 63 - "Weapon"
Cohesion: 0.09
Nodes (13): Part, Skill, ItemData, TestModifier(), skillByKey(), TestDualWield(), damageLabel(), Weapon (+5 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "App"
Cohesion: 0.02
Nodes (59): FromContext(), GetImageRow, Campaign, Character, GetBlockRow, SizeNamed(), CanChangeSubclass(), CanCharacter() (+51 more)

### Community 66 - "parseHP"
Cohesion: 0.16
Nodes (13): Amount, userText, CritDamage(), Damage(), Heal(), parseDamage(), parseHP(), parseRevive() (+5 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "Command"
Cohesion: 0.10
Nodes (40): CondOpKind, Effects, parseProf(), parseProfSet(), parseSet(), parseSpell(), setIn(), parseCoin() (+32 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - "ftPrerequisite"
Cohesion: 0.14
Nodes (14): ArmorData, ftClassFeature, ftClassRefs, ftItem, o5eArmor, ftArmor(), ftCode(), ftItemData() (+6 more)

### Community 72 - ".facetOpts"
Cohesion: 0.18
Nodes (13): facetCond, FacetMatch, Facet, CountFacetValuesRow, testFacet(), TestFacetDomainsHaveColors(), TestFacetOptions(), TestFacetTallyWords() (+5 more)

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
Cohesion: 0.08
Nodes (21): HomebrewOwner, Site, Source, sourceFormat, TestHomebrew(), TestStoreSourceRollsBackOnAfterSave(), fiveToolsPage(), ftsQuery() (+13 more)

### Community 85 - "redirect.go"
Cohesion: 0.26
Nodes (5): newConnListener(), route(), SplitTLS(), connListener, peekedConn

### Community 86 - "State"
Cohesion: 0.16
Nodes (8): patchMessage, stateHandler, viewPatch, Diff(), State, manyKeys(), TestDiff(), TestPatch()

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.07
Nodes (40): Player(), TestCanAddSources(), TestCanRemoveCondition(), BenchmarkSheetState(), testEnv, internal/web, Tests, Websocket and live views (+32 more)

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
Cohesion: 0.06
Nodes (51): eventually(), testEnv, phoneGet(), phoneUpload(), TestAtHomeNoteRules(), TestBringBack(), TestHandoffExpiresAndReplaces(), TestHandoffNoNetwork() (+43 more)

### Community 103 - "Import"
Cohesion: 0.06
Nodes (53): copySource(), importOnce(), newStore(), TestImportIsIdempotent(), TestImportRefusesHomebrewKey(), TestMonsterImageBinding(), TestNormalizedShapes(), TestRealSource() (+45 more)

### Community 104 - "ftRec"
Cohesion: 0.27
Nodes (8): ftRec, ftCopyTargets(), ftDecode(), ftMod(), ftName(), ftReplaceText(), ftResolve(), ftVersions()

### Community 105 - "cert_test.go"
Cohesion: 0.18
Nodes (14): main(), run(), bookFolder(), CleanDownloads(), TestCleanDownloads(), Fingerprint(), LoadOrCreateCert(), seedCert() (+6 more)

### Community 106 - "cert.go"
Cohesion: 0.15
Nodes (4): generate(), serveSplit(), TestSplitTLS(), TestSplitTLSSilentConn()

### Community 107 - "ftBook"
Cohesion: 0.12
Nodes (29): ftBook, each(), ftCastingTime(), ftCell(), ftFeatIncrease(), ftParts(), ftPrerequisite(), ftRecords() (+21 more)

### Community 108 - "Book"
Cohesion: 0.11
Nodes (26): rawBook, bookGroup(), fetchBooks(), FiveTools2024Set(), FiveToolsBooks(), Book, ImportedFiveTools(), normalizeBooks() (+18 more)

### Community 111 - "Merge"
Cohesion: 0.15
Nodes (19): sheetMap, addedRemoved(), describe(), diffNames(), finish(), GroupDiff, GroupKeys(), GroupLabel() (+11 more)

### Community 112 - "Client"
Cohesion: 0.17
Nodes (4): countingHandler, fakeHandler, message, Client

### Community 113 - "NewClient"
Cohesion: 0.17
Nodes (20): isDevice(), New(), NewClient(), drain(), TestApprovedSurvivesDisconnect(), TestCatchUp(), TestCompendiumReachesEveryCampaign(), TestDeviceAnnouncements() (+12 more)

### Community 116 - "buildReview"
Cohesion: 0.10
Nodes (27): buildReview(), categoryKey(), cell(), columnOverview(), guessMapping(), headerScore(), httpHost(), isHTTPLink() (+19 more)

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - "deathFix"
Cohesion: 0.29
Nodes (7): DeathSaves, deathFix(), effectFix, TestDeathClearsConditions(), TestQuickFormCritAtZeroHP(), TestTrackerCritAtZeroHP(), TestTrackerRefusesWhileDead()

### Community 119 - "rewriteDocMentions"
Cohesion: 0.48
Nodes (7): fromHomeMentions(), homeMentions(), invert(), rewriteDocMentions(), tableMentions(), TestRewriteDocMentions(), mentionIDs

### Community 123 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 124 - "errBodyWriter"
Cohesion: 0.43
Nodes (3): errorText(), TestErrorText(), errBodyWriter

### Community 125 - "Pending"
Cohesion: 0.16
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
Cohesion: 0.11
Nodes (24): Entry, fixture, fixtures, ftDistance, normalizer, o5eProperty, TestOpen5eHabitats(), TestOpen5eMastery() (+16 more)

### Community 134 - "run"
Cohesion: 0.33
Nodes (4): loopbackHostOnly(), parseFlags(), TestLoopbackHostOnly(), TestParseFlags()

### Community 135 - "Queries"
Cohesion: 0.03
Nodes (96): bindFiveToolsImages(), targetColumns(), Queries, Entity, GetNewCharacterByTokenRow, LinkTarget, CharacterFile, HomeIDMaps (+88 more)

### Community 136 - "github.com/a-h/templ.Component"
Cohesion: 0.04
Nodes (78): CountCompendiumRow, ListEntryCopiesRow, ListMonstersByNameRow, SearchCompendiumRow, Habitat, Cell(), itemDetails(), classBadges() (+70 more)

### Community 139 - "builderOp"
Cohesion: 0.43
Nodes (3): opGroup(), builderOp, builderVerb

### Community 140 - ".Entry"
Cohesion: 0.10
Nodes (26): MonsterAction, addEntry(), setStat(), MonsterData, TestTokensReadAsLabels(), HomebrewInput, HomebrewInputFor(), InputForEntry() (+18 more)

### Community 142 - "ParseFiveTools"
Cohesion: 0.33
Nodes (5): habitatsFrom(), FiveToolsImages(), TestHabitatsFrom(), ParseFiveTools(), TestParseFiveTools()

### Community 143 - "run.sh"
Cohesion: 0.56
Nodes (8): alive(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged(), unlock()

### Community 145 - "normalize_test.go"
Cohesion: 0.33
Nodes (3): openBrowser(), normalize(), TestNormalize()

### Community 147 - "CampaignSources"
Cohesion: 0.08
Nodes (31): Content(), DisableTrigger(), state(), Tooltip(), Trigger(), campaignSourceRow(), CampaignSources(), CampaignSourcesLive() (+23 more)

### Community 148 - "main"
Cohesion: 0.15
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 176 - "names"
Cohesion: 0.33
Nodes (6): ftRaceAbility(), SwitchFeature, SwitchPlan, names(), TestPlanSourceSwitch(), SourcePreviewView

### Community 178 - "Browser check"
Cohesion: 0.33
Nodes (5): Browser check, Roles, Saved states, The test instance, You are alone

### Community 179 - "dev:changed"
Cohesion: 0.40
Nodes (5): cmds, method, sources, exclude, dev:changed

### Community 180 - "release.sh"
Cohesion: 0.83
Nodes (3): die(), newer(), release.sh script

### Community 181 - "parseCommand"
Cohesion: 0.40
Nodes (5): coinCommand(), commandText(), hpCommand(), parseCommand(), damageArgs()

### Community 182 - "systemd-units.sh"
Cohesion: 0.83
Nodes (3): die(), render(), systemd-units.sh script

### Community 184 - "Hub"
Cohesion: 0.24
Nodes (4): ClientInfo, goneDevice, Hub, TestCloseSessionAndCharacter()

### Community 185 - "planSwitch"
Cohesion: 0.14
Nodes (9): featureSwitch, Pin, featureNames(), SubclassRef, planSwitch(), sameSlug(), booksUsed(), TestBooksUsed() (+1 more)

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
Cohesion: 0.18
Nodes (6): event, Handler, Topic, TopicKind, noteTopics(), heldTopics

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

### Community 201 - "HomeFileReview"
Cohesion: 0.10
Nodes (26): initialValue(), Item(), RadioGroup(), state(), campaignLink(), PendingRequests(), PendingGroup, feedbackKind() (+18 more)

### Community 203 - "starterEnv"
Cohesion: 0.14
Nodes (20): replaceDir(), TestFiveToolsBooks(), DownloadOpen5e(), serveOpen5e(), TestDownloadOpen5e(), TestDownloadOpen5eBadName(), TestDownloadOpen5eFailureKeepsOld(), TestDownloadOpen5eUnknownDoc() (+12 more)

### Community 204 - ".Router"
Cohesion: 0.33
Nodes (3): RequireAdmin(), sameOriginOnly(), useValidateTag()

### Community 205 - "run:before"
Cohesion: 0.27
Nodes (6): cmds, desc, cmds, desc, run:before, run:test

### Community 206 - "collapsible.js"
Cohesion: 0.52
Nodes (6): apply(), isTrigger(), panelFor(), setOpen(), toggle(), triggerOf()

### Community 208 - "rosterCard"
Cohesion: 0.33
Nodes (10): CampaignRoster(), deviceRow(), rosterCard(), devicesWhere(), Roster, agoTime(), deviceLabel(), rosterHP() (+2 more)

### Community 209 - "dev:migrations"
Cohesion: 0.50
Nodes (4): cmds, method, sources, dev:migrations

### Community 210 - "run"
Cohesion: 0.67
Nodes (3): cmds, desc, run

### Community 211 - "run:test-player"
Cohesion: 0.67
Nodes (3): cmds, desc, run:test-player

### Community 212 - "WeaponKind"
Cohesion: 0.67
Nodes (3): parseMastery(), TestWeaponKind(), WeaponKind()

### Community 216 - "sourcesEnv"
Cohesion: 0.24
Nodes (8): testEnv, sourcesEnv(), TestCampaignSourcePicks(), TestCampaignSourcesSet(), TestCampaignSourceVisibility(), TestCompendiumAddresses(), TestSourceOverlap(), TestSubclassPickBySlug()

### Community 217 - "CompendiumView"
Cohesion: 0.07
Nodes (45): ContentProps, ctxKey, ctxState, Props, KindFacets(), ListHomebrewLinksRow, ListSharedWithRow, Collapsible() (+37 more)

### Community 218 - ".reports"
Cohesion: 0.22
Nodes (16): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+8 more)

## Knowledge Gaps
- **44 isolated node(s):** `npx`, `@playwright/mcp`, `DATA_DIR`, `gm-session-manager`, `testEnv` (+39 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 582 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **71 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Path()` connect `newTestEnv` to `compendium_templ.go`, `Layout`, `report`, `SheetView`, `Queries`, `github.com/a-h/templ.Component`, `combobox_templ.go`, `Attachment`, `Sheet`, `Viewer`, `CampaignSources`, `Open`, `github.com/a-h/templ.Attributes`, `ImportView`, `CombatantView`, `TestBringBackAccept`, `newEffectFix`, `CN`, `blockMenu`, `tabs_templ.go`, `ParseSheet`, `time.Time`, `alert_templ.go`, `testing.T`, `.source`, `IfElse`, `App`, `HomeFileReview`, `starterEnv`, `rosterCard`, `ParseWiki`, `sourcesEnv`, `Player`, `.reports`, `newPlayerEnv`, `Import`, `deathFix`?**
  _High betweenness centrality (0.037) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.1470179811287164 - nodes in this community are weakly interconnected._
- **Why does `App` connect `App` to `compendium_templ.go`, `context.Context`, `Queries`, `Attachment`, `github.com/a-h/templ.Component`, `Sheet`, `Viewer`, `CampaignSources`, `Open`, `handoff`, `time.Time`, `viewerCtx`, `testing.T`, `Hub`, `Open`, `net.IP`, `Topic`, `.Router`, `storeSource`, `State`, `Player`, `Book`, `buildReview`, `Pending`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **Should `Layout` be split into smaller, more focused modules?**
  _Cohesion score 0.07400555041628122 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `Player`, `newTestEnv`, `Command`, `notes.js`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._