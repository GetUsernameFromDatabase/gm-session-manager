# Graph Report - gm-session-manager  (2026-11-29)

## Corpus Check
- 451 files · ~793,342 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 67 file(s) not represented in the graph (top: .templ 53, (none) 4, .css 4)

## Summary
- 5928 nodes · 31794 edges · 218 communities (153 shown, 65 thin omitted)
- Extraction: 90% EXTRACTED · 10% INFERRED · 0% AMBIGUOUS · INFERRED: 3130 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1477b3d3`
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
- Attachment
- Badge
- encoding/json.RawMessage
- select.js
- Condition
- ParseArmorTraining
- Store
- floating_ui_dom.js
- Viewer
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- Facet
- CompendiumPath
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
- newEffectFix
- github.com/a-h/templ.Component
- command.js
- dialog.js
- ImageResults
- ParseWikidot
- tooltip.js
- Button
- tabs_templ.go
- WizardView
- Item
- composite.js
- viewerCtx
- Feature
- vendorjs/main.go
- HomeFileReview
- newTestEnv
- testing.T
- floating_focus_manager.js
- Release Workflow
- useListNavigation
- ftRec
- shadcn-templ Config
- ParseEffects
- golangci-lint Config
- deathFix
- combobox_templ.go
- radiogroup.js
- popover_templ.go
- CompendiumView
- Part
- sqlc Config
- App
- starterEnv
- Claude Settings
- Command
- use_transition_status.js
- playwright
- ftPrerequisite
- formErrors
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
- parseHP
- cert_test.go
- cert.go
- ftBook
- Book
- BlockEditor
- planBringBack
- mirror
- Client
- buildReview
- vars
- facetPicked
- reqLog
- looseString
- errBodyWriter
- ListSharedWithRow
- task
- Before/after pairs
- env
- jsconfig.json
- open5e.go
- run
- Queries
- .href
- WeaponKind
- .facetOpts
- CompendiumEntry
- .Entry
- .importCommit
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
- parseMod
- sourceUsedError
- Browser check
- dev:changed
- release.sh
- Sheet
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- buildMigratedDB
- booksUsed
- ParseSheet
- dev:build
- net.IP
- build.sh
- before
- facetBody
- release
- dev:generate
- lint
- experiments
- test
- use_collapsible_panel.js
- pause_windows.go
- tasks
- NoteListView
- lint.sh
- ListCompendiumByKindRow
- .source
- run:before
- collapsible.js
- .ListImageLookAccess
- condMods
- dev:migrations
- run
- run:test-player
- ListTakeHomeEntriesParams
- .ListItemsByCategory
- .ListSubracesOf
- .reports
- db/CLAUDE.md

## God Nodes (most connected - your core abstractions)
1. `App` - 471 edges
2. `Path()` - 347 edges
3. `newTestEnv()` - 212 edges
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

## Communities (218 total, 65 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.15
Nodes (60): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+52 more)

### Community 1 - "CompendiumKind"
Cohesion: 0.06
Nodes (25): dataFor(), CountCompendiumRow, ListHomebrewByOwnerRow, ListHomebrewRow, CompendiumKind, CopyKey(), CountSharedByKindParams, CountSharedByKindRow (+17 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (149): keepAwake(), SortSources(), writeOrder(), GetImageRow, ListImagesRow, Entity, LevelUp, Note (+141 more)

### Community 3 - "takehome_test.go"
Cohesion: 0.07
Nodes (37): IsLoopback(), TestIsLoopback(), RequireAdmin(), writeFile(), readLimited(), ReadTakeHome(), plainTakeHome(), rewriteZip() (+29 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "report"
Cohesion: 0.14
Nodes (16): Links, pmMark, pmNode, writer, applyMarks(), escape(), Markdown(), plain() (+8 more)

### Community 6 - "SheetView"
Cohesion: 0.04
Nodes (118): Slot, Signed(), Variant, Action(), Card(), Content(), Description(), Header() (+110 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "Attachment"
Cohesion: 0.09
Nodes (12): Attachment, firstLine(), folderName(), mdLinkText(), saveScreenshot(), slugify(), TestFolderName(), parseCSV() (+4 more)

### Community 9 - "Badge"
Cohesion: 0.05
Nodes (60): Props, Variant, SearchCompendiumRow, Badge(), badgeClasses(), sourceIssue(), BuilderPickItems(), BuilderPicks() (+52 more)

### Community 10 - "encoding/json.RawMessage"
Cohesion: 0.07
Nodes (35): ftClass, ftDistance, ftEntry, ftFeat, ftModOp, ftMonster, ftNamed, ftRace (+27 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "Condition"
Cohesion: 0.05
Nodes (52): Combatant, Condition, Encounter, CreateConditionParams, ListCombatantsRow, EffectEnd, combatantRow(), passTurn() (+44 more)

### Community 13 - "ParseArmorTraining"
Cohesion: 0.16
Nodes (9): armorGrants(), armorKinds(), armorOnly(), armorSourceKey(), ArmorTrainingText(), ParseArmorTraining(), TestArmorTrainingTextReadsBack(), TestParseArmorTraining() (+1 more)

### Community 14 - "Store"
Cohesion: 0.06
Nodes (63): linkTarget, migration, copySource(), importOnce(), newStore(), TestImportIsIdempotent(), TestImportRefusesHomebrewKey(), TestMonsterImageBinding() (+55 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "Viewer"
Cohesion: 0.05
Nodes (55): ListCharacterNamesRow, GetBlockRow, Visibility, internal/perm, Fields, ParseFields(), VisibleEntity(), VisibleLooks() (+47 more)

### Community 17 - "use_hover.js"
Cohesion: 0.09
Nodes (41): applySafePolygonPointerEventsMutation(), clearSafePolygonPointerEventsMutation(), createHoverInteraction(), emitClosed(), getDelay(), getRestMs(), hasIntersectingEdge(), isClickLikeOpenEvent() (+33 more)

### Community 18 - "floating_ui_core.js"
Cohesion: 0.13
Nodes (37): arrowMiddleware(), getLogicalSide(), hideMiddleware(), isRtlAt(), roundByDPR(), useAnchorPositioning(), getOffsetData(), middleware() (+29 more)

### Community 19 - "scroll_lock.js"
Cohesion: 0.11
Nodes (15): anchoredPopupScrollLock(), AnimationFrame, getViewportScroller(), hasInsetScrollbars(), isOverflowElement(), isPageScrollLocked(), preventScrollInsetScrollbars(), cleanup() (+7 more)

### Community 20 - "Facet"
Cohesion: 0.18
Nodes (13): facetCond, FacetMatch, Facet, CountFacetValuesRow, testFacet(), TestFacetDomainsHaveColors(), TestFacetOptions(), TestFacetTallyWords() (+5 more)

### Community 21 - "CompendiumPath"
Cohesion: 0.12
Nodes (26): CountEntriesBySourceRow, CountSharedBySourceRow, Empty(), compendiumShared(), sharedChip(), sharedHeader(), fromTable(), lostDot() (+18 more)

### Community 22 - "notes.js"
Cohesion: 0.17
Nodes (18): nodeActions(), closeMenu(), imagesIn(), imageSrc(), isGM(), isImage(), KeepImages, LAYOUTS (+10 more)

### Community 23 - "notes.js"
Cohesion: 0.10
Nodes (8): ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, openWeb(), randomID(), KEEP_IMAGES, LINK_PATHS

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (203): ActionProps, DescriptionProps, Props, TitleProps, Variant, Props, Props, Size (+195 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "DownloadFiveTools"
Cohesion: 0.14
Nodes (21): FiveToolsImages(), parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets(), TestFiveToolsEdition(), TestFiveToolsMagicVariants(), TestParseFiveToolsBook() (+13 more)

### Community 28 - "CombatantView"
Cohesion: 0.08
Nodes (43): Defense, TestDefenses(), Defenses, ParseDefenses(), damageChoice(), beingBadge(), combatantChip(), combatantName() (+35 more)

### Community 29 - "TestBringBackAccept"
Cohesion: 0.13
Nodes (23): TakeHome, testEnv, mentionDoc(), newExtrasEnv(), TestBringBackAcceptExtras(), TestBringBackAcceptFiles(), TestBringBackStaleExtras(), TestNewCharacterFromGM() (+15 more)

### Community 30 - "app.js"
Cohesion: 0.08
Nodes (23): checkLink(), checkLinks(), clearDisplay(), clearSourceSelection(), commandChoices(), commandHint(), commandState(), createItem() (+15 more)

### Community 31 - "tabbable.js"
Cohesion: 0.14
Nodes (28): activeElement(), appendCandidates(), appendMatchingElements(), contains(), disableFocusInside(), enableFocusInside(), focusable(), getComposedChildren() (+20 more)

### Community 32 - "useDismiss"
Cohesion: 0.19
Nodes (25): contains(), getTarget(), isLastTraversableNode(), normalizeBubbles(), useDismiss(), addTargetEventListenerOnce(), close(), closeOnEscapeKeyDown() (+17 more)

### Community 33 - "newEffectFix"
Cohesion: 0.20
Nodes (21): TestMonsterAtZeroHPUnaffected(), acBonusForm(), effectFix, newEffectFix(), notes(), TestAllyEffects(), TestConcentrationCascade(), TestEffectFields() (+13 more)

### Community 34 - "github.com/a-h/templ.Component"
Cohesion: 0.05
Nodes (93): ContentProps, ctxKey, ctxState, DescriptionProps, FooterProps, HeaderProps, OverlayProps, PortalProps (+85 more)

### Community 35 - "command.js"
Cohesion: 0.18
Nodes (24): activateItem(), commandScore(), commandScoreInner(), filterItems(), findNextSibling(), findPreviousSibling(), formatInput(), getSelectedItem() (+16 more)

### Community 36 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 37 - "ImageResults"
Cohesion: 0.07
Nodes (41): ListImageCharactersRow, ListEntityFieldBacklinksRow, ListImageEntitiesRow, ListBacklinksRow, Entity, Field, Look, attrString() (+33 more)

### Community 38 - "ParseWikidot"
Cohesion: 0.10
Nodes (30): block, ClassFeature, CoreTraits(), TestCoreTraits(), ClassData, dnd5eFeatures(), TestFiveToolsCoreTraitsShapes(), withCoreTraits() (+22 more)

### Community 39 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 40 - "Button"
Cohesion: 0.05
Nodes (105): What to check, ListEntryCopiesRow, ListMonstersByNameRow, Habitat, UI conventions, Button(), Input(), Content() (+97 more)

### Community 41 - "tabs_templ.go"
Cohesion: 0.08
Nodes (43): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+35 more)

### Community 42 - "WizardView"
Cohesion: 0.06
Nodes (69): Props, LevelUpPlan, Checkbox(), initialChecked(), ItemData, Label(), initialValue(), Item() (+61 more)

### Community 43 - "Item"
Cohesion: 0.21
Nodes (4): findItem(), parseArmor(), ensureItem(), Item

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.13
Nodes (12): sortedKeys(), undated(), CompendiumSource, CanAddSources(), notFoundIsNil(), parseLiveKey(), WithCampaign(), sortableSources() (+4 more)

### Community 46 - "Feature"
Cohesion: 0.10
Nodes (16): FeatureEffects, parseFeatureSet(), parseUses(), SaveFeature(), UsesLabel(), CustomMod, Feature, Uses (+8 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.10
Nodes (30): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+22 more)

### Community 48 - "HomeFileReview"
Cohesion: 0.15
Nodes (16): campaignLink(), PendingRequests(), PendingGroup, bringBackCard(), HomeFilePage(), HomeFileRejected(), HomeFileReview(), newCharacterCard() (+8 more)

### Community 49 - "newTestEnv"
Cohesion: 0.03
Nodes (130): EffectMods(), TestValidateEffectMods(), TestWithEffects(), ValidateEffectMods(), TestMarkdown(), nullID(), Path(), TestPath() (+122 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (158): TestUpdateHandsOverToMain(), TestNamesMatchGo(), TestDecode(), RemoveSourceDir(), TestRemoveSourceDir(), TestPageClientRedirect(), TestArmorTrainingGrantsAndRemoval(), TestArmorUntrained() (+150 more)

### Community 51 - "floating_focus_manager.js"
Cohesion: 0.23
Nodes (17): addPreviouslyFocusedElement(), clearDisconnectedPreviouslyFocusedElements(), createFocusGuard(), enqueueFocus(), getEventType(), getFirstTabbableElement(), getFloatingFocusElement(), getPreviouslyFocusedElement() (+9 more)

### Community 52 - "Release Workflow"
Cohesion: 0.10
Nodes (19): GH_TOKEN, VERSION, jobs, release, name, permissions, contents, tags (+11 more)

### Community 53 - "useListNavigation"
Cohesion: 0.24
Nodes (12): doSwitch(), isCrossOrientationCloseKey(), isCrossOrientationOpenKey(), isMainOrientationKey(), isMainOrientationToEndKey(), isVirtualClick(), isVirtualPointerEvent(), useListNavigation() (+4 more)

### Community 54 - "ftRec"
Cohesion: 0.24
Nodes (9): ftCopyRef, ftRec, ftCopyTargets(), ftDecode(), ftMod(), ftName(), ftReplaceText(), ftResolve() (+1 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseEffects"
Cohesion: 0.11
Nodes (13): LevelUpChoice, TestArmorGrants(), armorCondition(), columnInts(), ParseEffects(), parseProfs(), TestParseEffects(), TestParseProfs() (+5 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - "deathFix"
Cohesion: 0.29
Nodes (7): DeathSaves, deathFix(), effectFix, TestDeathClearsConditions(), TestQuickFormCritAtZeroHP(), TestTrackerCritAtZeroHP(), TestTrackerRefusesWhileDead()

### Community 59 - "combobox_templ.go"
Cohesion: 0.05
Nodes (87): ImageCategory, Coins, Combobox(), Content(), Item(), List(), Description(), Field() (+79 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "popover_templ.go"
Cohesion: 0.09
Nodes (33): Content(), Description(), Header(), Popover(), state(), Title(), Trigger(), triggerID() (+25 more)

### Community 62 - "CompendiumView"
Cohesion: 0.17
Nodes (12): ListHomebrewLinksRow, TestCompendiumSummary(), TestHrefKeepsPicksOfSelectedKinds(), compendiumClear(), compendiumFilterCount(), compendiumQState(), CompendiumSearch(), compendiumSummary() (+4 more)

### Community 63 - "Part"
Cohesion: 0.08
Nodes (14): Part, Skill, ItemData, TestModifier(), skillByKey(), Sum(), TestDualWield(), damageLabel() (+6 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "App"
Cohesion: 0.03
Nodes (36): Identity, FromContext(), ListAttachmentFilesRow, Campaign, Handlers, downloadNames(), entityTopics(), browserName() (+28 more)

### Community 66 - "starterEnv"
Cohesion: 0.14
Nodes (20): replaceDir(), TestFiveToolsBooks(), DownloadOpen5e(), serveOpen5e(), TestDownloadOpen5e(), TestDownloadOpen5eBadName(), TestDownloadOpen5eFailureKeepsOld(), TestDownloadOpen5eUnknownDoc() (+12 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "Command"
Cohesion: 0.08
Nodes (42): CondOpKind, Effects, userText, parseFeature(), parseProf(), parseProfSet(), parseSet(), parseSpell() (+34 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - "ftPrerequisite"
Cohesion: 0.14
Nodes (14): ArmorData, ftClassFeature, ftClassRefs, ftItem, o5eArmor, ftArmor(), ftCode(), ftItemData() (+6 more)

### Community 72 - "formErrors"
Cohesion: 0.33
Nodes (4): formErrors(), fieldError, pickError, userError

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
Cohesion: 0.29
Nodes (5): newConnListener(), route(), SplitTLS(), connListener, peekedConn

### Community 86 - "rosterCard"
Cohesion: 0.31
Nodes (11): CampaignOverview(), CampaignRoster(), deviceRow(), rosterCard(), devicesWhere(), Roster, agoTime(), deviceLabel() (+3 more)

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.09
Nodes (36): Player(), TestCanAddSources(), TestCanRemoveCondition(), BenchmarkEncounterState(), BenchmarkSheetState(), Websocket and live views, watchSheets(), TestStarterSets() (+28 more)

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
Nodes (53): eventually(), testEnv, phoneGet(), phoneUpload(), shortLinger(), TestAtHomeNoteRules(), TestBringBack(), TestHandoffExpiresAndReplaces() (+45 more)

### Community 103 - "newFixture"
Cohesion: 0.09
Nodes (24): fixture, tokens, constantTimeEqual(), credentialsMatch(), isCleared(), newFixture(), serve(), TestCredentialsMatch() (+16 more)

### Community 104 - "parseHP"
Cohesion: 0.20
Nodes (12): Amount, CritDamage(), Damage(), Heal(), parseDamage(), parseHP(), Set(), parseAmount() (+4 more)

### Community 105 - "cert_test.go"
Cohesion: 0.29
Nodes (9): Fingerprint(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname(), TestKeyFileIsPrivate(), TestLoadOrCreateCert() (+1 more)

### Community 106 - "cert.go"
Cohesion: 0.15
Nodes (4): generate(), serveSplit(), TestSplitTLS(), TestSplitTLSSilentConn()

### Community 107 - "ftBook"
Cohesion: 0.12
Nodes (29): ftBook, each(), ftCastingTime(), ftCell(), ftFeatIncrease(), ftParts(), ftPrerequisite(), ftRecords() (+21 more)

### Community 108 - "Book"
Cohesion: 0.11
Nodes (27): rawBook, bookGroup(), fetchBooks(), fetchJSON(), FiveTools2024Set(), FiveToolsBooks(), Book, ImportedFiveTools() (+19 more)

### Community 109 - "BlockEditor"
Cohesion: 0.22
Nodes (5): attachedPicture(), BlockEditor, json(), links(), sync()

### Community 111 - "planBringBack"
Cohesion: 0.09
Nodes (29): sheetMap, addedRemoved(), describe(), diffNames(), finish(), GroupDiff, GroupKeys(), GroupLabel() (+21 more)

### Community 112 - "mirror"
Cohesion: 0.27
Nodes (7): bookWriter, mirror, downloadBook(), filterDoc(), TestMirrorGetMissingFile(), open5eFiles(), fetch()

### Community 113 - "Client"
Cohesion: 0.04
Nodes (47): ClientInfo, countingHandler, event, fakeHandler, goneDevice, Handler, message, patchMessage (+39 more)

### Community 116 - "buildReview"
Cohesion: 0.10
Nodes (26): buildReview(), categoryKey(), cell(), columnOverview(), formValues(), guessMapping(), headerScore(), httpHost() (+18 more)

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - "facetPicked"
Cohesion: 0.24
Nodes (10): FacetDefs(), KindFacets(), renderFragment(), TestCompendiumBrowseHasShell(), TestCompendiumSearchSlots(), facetPicked(), facetBodyID(), facetKeys() (+2 more)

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
Nodes (24): Entry, fixture, fixtures, normalizer, o5eProperty, TestOpen5eHabitats(), TestOpen5eMastery(), TestUnflattenTable() (+16 more)

### Community 134 - "run"
Cohesion: 0.20
Nodes (9): loopbackHostOnly(), main(), parseFlags(), run(), TestLoopbackHostOnly(), TestParseFlags(), bookFolder(), CleanDownloads() (+1 more)

### Community 135 - "Queries"
Cohesion: 0.03
Nodes (132): sourceFormat, HomeManifest, TakeHomeBaseCharacter, TakeHomeCampaign, TakeHomeFallback, TakeHomeLevelUp, TakeHomeManifest, bindFiveToolsImages() (+124 more)

### Community 136 - ".href"
Cohesion: 0.38
Nodes (3): Picks, ReadPicks(), TestReadPicks()

### Community 137 - "WeaponKind"
Cohesion: 0.50
Nodes (4): Completions(), parseMastery(), TestWeaponKind(), WeaponKind()

### Community 138 - ".facetOpts"
Cohesion: 0.27
Nodes (7): TestCatchUpResistances(), TestPicked(), facetOptions(), kindSet(), picked(), toggled(), facetOption

### Community 139 - "CompendiumEntry"
Cohesion: 0.05
Nodes (30): HomebrewOwner, TestHomebrew(), ftsQuery(), SaveHomebrew(), Search(), SeedHabitats(), FetchPage(), targetColumns() (+22 more)

### Community 140 - ".Entry"
Cohesion: 0.09
Nodes (27): MonsterAction, addEntry(), setStat(), MonsterData, ValidKind(), TestTokensReadAsLabels(), HomebrewInput, HomebrewInputFor() (+19 more)

### Community 142 - ".importCommit"
Cohesion: 0.38
Nodes (3): ensureCategory(), csvImport, csvImports

### Community 143 - "run.sh"
Cohesion: 0.56
Nodes (8): alive(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged(), unlock()

### Community 145 - "normalize_test.go"
Cohesion: 0.33
Nodes (3): openBrowser(), normalize(), TestNormalize()

### Community 147 - "StarterSets"
Cohesion: 0.19
Nodes (9): FiveToolsProgress(), importBar(), jobNotice(), starterSet(), StarterSets(), FiveToolsJob, starterBase(), starterLive() (+1 more)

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
Nodes (118): EquipmentItem, internal/compendium, Cantrips(), EquipmentOptions(), firstTable(), EquipmentOption, LevelSpells(), OptionPrerequisite() (+110 more)

### Community 182 - "systemd-units.sh"
Cohesion: 0.83
Nodes (3): die(), render(), systemd-units.sh script

### Community 184 - "buildMigratedDB"
Cohesion: 0.50
Nodes (3): TestMain(), buildMigratedDB(), TestMain()

### Community 185 - "booksUsed"
Cohesion: 0.12
Nodes (12): featureSwitch, Env, ArmorEffect(), TestExplainDamage(), Pin, WornArmor, featureNames(), SourceRef (+4 more)

### Community 186 - "ParseSheet"
Cohesion: 0.06
Nodes (57): TestRealSource(), Import(), ParseSheet(), BenchmarkCompendiumFacets(), BenchmarkCompendiumList(), BenchmarkCompendiumSearch(), BenchmarkImportReview(), homeTableSheet() (+49 more)

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 189 - "net.IP"
Cohesion: 0.43
Nodes (6): LANAddresses(), PreferDefaultRoute(), preferFirst(), TestPreferFirst(), handoffIPs(), Deps

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 192 - "facetBody"
Cohesion: 0.40
Nodes (3): TestFacetGroupsNoClearWhenNothingPicked(), facetGroup, facetLine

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

### Community 201 - "NoteListView"
Cohesion: 0.50
Nodes (3): SearchReadableBlocksRow, SearchReadableBlocksParams, NoteListView

### Community 204 - ".source"
Cohesion: 0.06
Nodes (32): ParsePageURL(), TestParsePageURL(), UpsertCompendiumEntryParams, SwitchFeature, SwitchPlan, PlanSourceSwitch(), names(), TestPlanSourceSwitch() (+24 more)

### Community 205 - "run:before"
Cohesion: 0.27
Nodes (6): cmds, desc, cmds, desc, run:before, run:test

### Community 206 - "collapsible.js"
Cohesion: 0.52
Nodes (6): apply(), isTrigger(), panelFor(), setOpen(), toggle(), triggerOf()

### Community 208 - "condMods"
Cohesion: 0.40
Nodes (4): isToggle(), condMods(), effectChip(), hasEffect()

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 575 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **65 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `App` connect `App` to `compendium_templ.go`, `context.Context`, `takehome_test.go`, `Queries`, `Attachment`, `CompendiumEntry`, `Condition`, `.importCommit`, `Viewer`, `StarterSets`, `viewerCtx`, `newTestEnv`, `testing.T`, `Sheet`, `net.IP`, `Command`, `.source`, `Book`, `Client`, `reqLog`?**
  _High betweenness centrality (0.048) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _38 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.14760570099588527 - nodes in this community are weakly interconnected._
- **Why does `Path()` connect `newTestEnv` to `compendium_templ.go`, `report`, `SheetView`, `Queries`, `Attachment`, `Badge`, `CompendiumEntry`, `Condition`, `Store`, `.importCommit`, `Viewer`, `CombatantView`, `TestBringBackAccept`, `newEffectFix`, `github.com/a-h/templ.Component`, `ImageResults`, `Button`, `tabs_templ.go`, `WizardView`, `HomeFileReview`, `testing.T`, `Sheet`, `ParseSheet`, `deathFix`, `combobox_templ.go`, `popover_templ.go`, `App`, `starterEnv`, `.source`, `ParseWiki`, `rosterCard`, `Player`, `.reports`, `newPlayerEnv`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Should `CompendiumKind` be split into smaller, more focused modules?**
  _Cohesion score 0.05714285714285714 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `newTestEnv`, `Command`, `notes.js`?**
  _High betweenness centrality (0.013) - this node is a cross-community bridge._