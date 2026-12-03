# Graph Report - gm-session-manager  (2026-12-03)

## Corpus Check
- 455 files · ~802,353 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 67 file(s) not represented in the graph (top: .templ 53, (none) 4, .css 4)

## Summary
- 6001 nodes · 31166 edges · 233 communities (158 shown, 75 thin omitted)
- Extraction: 92% EXTRACTED · 8% INFERRED · 0% AMBIGUOUS · INFERRED: 2599 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `c9e29e60`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- sheet_templ.go
- context.Context
- takehome_test.go
- createProvider
- report
- SheetView
- combobox.js
- database/sql.NullInt64
- CountEntriesBySourceRow
- encoding/json.RawMessage
- select.js
- Condition
- Item
- Spell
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
- Queries
- CombatantView
- TestBringBackAccept
- app.js
- tabbable.js
- useDismiss
- nullID
- select_templ.go
- command.js
- dialog.js
- Look
- ParseAidedd
- tooltip.js
- handoff
- Path
- .q
- planExtras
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
- ParseWikidot
- shadcn-templ Config
- ParseEffects
- golangci-lint Config
- App
- IfElse
- radiogroup.js
- DownloadFiveTools
- mirror
- Sheet
- sqlc Config
- App
- CN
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
- Site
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
- CompendiumKind
- mounted
- newPlayerEnv
- Import
- Hub
- time.Time
- NameDesc
- ftBook
- Book
- BlockEditor
- Merge
- fakeHandler
- NewClient
- buildReview
- vars
- SourceIssue
- starterEnv
- looseString
- errBodyWriter
- Pending
- task
- Before/after pairs
- env
- jsconfig.json
- open5e.go
- net/http/httptest.ResponseRecorder
- Queries
- github.com/a-h/templ.Component
- IMPORT_LINK_ROW
- IMPORT_LINK_FIELD
- .renderCompendium
- .Entry
- .characterLook
- run.sh
- csvImports
- run
- rosterCard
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
- ftItemData
- sourceUsedError
- Browser check
- dev:changed
- release.sh
- toast_templ.go
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- Client
- planSwitch
- IMPORT_CAT_SOURCE
- ListSharedWithRow
- dev:build
- tabs_templ.go
- build.sh
- before
- Topic
- CountSharedByKindRow
- dev:generate
- lint
- experiments
- TestNewCharacterFromGM
- use_collapsible_panel.js
- CoreTraits
- tasks
- Path
- lint.sh
- planBringBack
- ListCompendiumBySlugsParams
- run:before
- collapsible.js
- IMPORT_CAT_TARGET
- ListSharedEntriesRow
- dev:migrations
- run
- run:test-player
- .deleteUnused
- compendiumSummary
- Topic
- .fiveToolsRemove
- ListSharedOrderRow
- CompendiumView
- .reports
- db/CLAUDE.md
- IMPORT_STATUS_SHARED
- ReadPicks
- IMPORT_NOT_SAVED
- ListCompendiumByKindRow
- ListEntrySourcesBySlugsParams
- prepare
- run:player
- run:test
- setup
- setup.sh
- start.sh

## God Nodes (most connected - your core abstractions)
1. `Path()` - 359 edges
2. `newTestEnv()` - 216 edges
3. `Button()` - 149 edges
4. `Sheet` - 142 edges
5. `CN()` - 121 edges
6. `Queries` - 97 edges
7. `SheetView` - 83 edges
8. `CompendiumKind` - 76 edges
9. `IfElse()` - 69 edges
10. `ParseSheet()` - 64 edges

## Surprising Connections (you probably didn't know these)
- `The timer` --references--> `install()`  [INFERRED]
  deploy/README.md → cmd/vendorjs/main.go
- `graphify skill trigger` --semantically_similar_to--> `graphify Usage Rules`  [INFERRED] [semantically similar]
  .claude/CLAUDE.md → CLAUDE.md
- `internal/compendium` --references--> `SpellData`  [INFERRED]
  internal/compendium/CLAUDE.md → internal/compendium/entry.go
- `internal/compendium` --references--> `Slugify()`  [INFERRED]
  internal/compendium/CLAUDE.md → internal/compendium/entry.go
- `internal/compendium` --references--> `FiveToolsBooks()`  [INFERRED]
  internal/compendium/CLAUDE.md → internal/compendium/fivetools_books.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Server-side visibility enforcement** — claude_server_side_visibility, claude_permissions_table, claude_note_block_visibility, claude_table_driven_tests [EXTRACTED 1.00]
- **Device identity and admin access model** — claude_session_tokens, claude_admin_rule, claude_identity_rule, claude_sessions_vs_game_sessions, readme_gm_other_device [INFERRED 0.85]
- **Command to live-view patch pipeline** — claude_commands_not_sheets, claude_minimal_ws_patches, claude_live_views, claude_ui_conventions [INFERRED 0.85]

## Communities (233 total, 75 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.15
Nodes (62): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+54 more)

### Community 1 - "sheet_templ.go"
Cohesion: 0.08
Nodes (37): ContentProps, ctxKey, ctxState, Props, Collapsible(), Content(), initialOpen(), state() (+29 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (89): keepAwake(), ListImageCharactersRow, ListImageEntitiesRow, LevelUp, SearchReadableBlocksRow, CreateCombatantParams, EntityKind, fiveToolsKey() (+81 more)

### Community 3 - "takehome_test.go"
Cohesion: 0.16
Nodes (30): writeFile(), ReadTakeHome(), plainTakeHome(), rewriteZip(), sampleBringBack(), sampleFallback(), sampleNewCharacter(), sampleStarter() (+22 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "report"
Cohesion: 0.08
Nodes (24): Links, pmMark, pmNode, writer, TestMarkdown(), applyMarks(), escape(), Markdown() (+16 more)

### Community 6 - "SheetView"
Cohesion: 0.05
Nodes (121): Slot, Signed(), Button(), Action(), Card(), Content(), Description(), Header() (+113 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "database/sql.NullInt64"
Cohesion: 0.02
Nodes (55): GetImageRow, Attachment, NoteBlock, ListHomeCharactersRow, ImageLook, ensureCategory(), imageItem(), imageSource() (+47 more)

### Community 9 - "CountEntriesBySourceRow"
Cohesion: 0.08
Nodes (24): sortedKeys(), SortSources(), undated(), writeOrder(), CountEntriesBySourceRow, CountSharedBySourceRow, CompendiumSource, booksUsed() (+16 more)

### Community 10 - "encoding/json.RawMessage"
Cohesion: 0.06
Nodes (45): ftClass, ftCopyRef, ftEntry, ftFeat, ftModOp, ftMonster, ftNamed, ftRace (+37 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "Condition"
Cohesion: 0.04
Nodes (50): Defense, Combatant, Condition, Encounter, CreateConditionParams, ListCombatantsRow, Defenses, ParseDefenses() (+42 more)

### Community 13 - "Item"
Cohesion: 0.18
Nodes (9): findItem(), parseItem(), ArmorEffect(), geared(), TestExplainDamage(), TestGearCommands(), Item, WornArmor (+1 more)

### Community 14 - "Spell"
Cohesion: 0.07
Nodes (30): ListSubclassesOfRow, FreeCast(), SwapFeatSpell(), LevelUpPlan, Spell, spellFromRow(), addClassSpells(), spellNeed() (+22 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "Viewer"
Cohesion: 0.04
Nodes (54): ListCharacterNamesRow, GetBlockRow, internal/perm, VisibleEntity(), VisibleLooks(), CanAddEffect(), CanChangeSubclass(), CanCharacter() (+46 more)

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

### Community 21 - "Open"
Cohesion: 0.08
Nodes (35): main(), run(), linkTarget, migration, TestMain(), apply(), loadMigrations(), Migrate() (+27 more)

### Community 22 - "notes.js"
Cohesion: 0.13
Nodes (21): nodeActions(), openWeb(), closeMenu(), imagesIn(), imageSrc(), isGM(), isImage(), KEEP_IMAGES (+13 more)

### Community 23 - "notes.js"
Cohesion: 0.10
Nodes (8): ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, json(), links(), randomID(), sync()

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (165): Props, Props, Size, ActionProps, ContentProps, DescriptionProps, FooterProps, HeaderProps (+157 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "Queries"
Cohesion: 0.07
Nodes (40): Decode(), SpellData, ftRaceAbility(), ListEntryCopiesRow, CompendiumEntry, TestSlotMaxima(), ClassInfo, ClassLevel (+32 more)

### Community 28 - "CombatantView"
Cohesion: 0.09
Nodes (41): Props, Variant, Badge(), badgeClasses(), addCombatantForm(), addCombatants(), beingBadge(), combatantChip() (+33 more)

### Community 29 - "TestBringBackAccept"
Cohesion: 0.37
Nodes (10): TakeHome, testEnv, homeSheet(), TestBringBackAccept(), TestBringBackPlayerUpload(), TestBringBackReject(), TestBringBackSources(), TestBringBackStale() (+2 more)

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
Cohesion: 0.08
Nodes (45): DeathSaves, nullID(), TestCombatantNamesFollowSource(), TestEncounterTransitions(), TestMonsterPortrait(), deathFix(), effectFix, TestDeathClearsConditions() (+37 more)

### Community 34 - "select_templ.go"
Cohesion: 0.05
Nodes (66): ImageCategory, Content(), Group(), initialValue(), Item(), itemLabel(), Label(), Select() (+58 more)

### Community 35 - "command.js"
Cohesion: 0.18
Nodes (24): activateItem(), commandScore(), commandScoreInner(), filterItems(), findNextSibling(), findPreviousSibling(), formatInput(), getSelectedItem() (+16 more)

### Community 36 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 37 - "Look"
Cohesion: 0.29
Nodes (10): Entity, Fields, Look, initials(), lookControls(), looksGrid(), npcPortrait(), currentLook() (+2 more)

### Community 38 - "ParseAidedd"
Cohesion: 0.20
Nodes (19): abilityMod(), ParseAidedd(), statLabel(), textLines(), firstInt(), TestParseAidedd(), ParsePlainPage(), attr() (+11 more)

### Community 39 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 40 - "handoff"
Cohesion: 0.23
Nodes (3): closeServers(), removeFile(), handoff

### Community 41 - "Path"
Cohesion: 0.04
Nodes (109): What to check, ListMonstersByNameRow, ListEntityFieldBacklinksRow, ListBacklinksRow, Habitat, Path(), UI conventions, Scripts() (+101 more)

### Community 42 - ".q"
Cohesion: 0.13
Nodes (23): testEnv, mustJSON(), pendingSecret(), TestBlockDocGone(), TestClaimNeedsApproval(), TestCollabConflict(), TestCommandBuilder(), TestCommandPermissions() (+15 more)

### Community 43 - "planExtras"
Cohesion: 0.03
Nodes (65): ListCharacterImagesRow, Note, NoteKind, Visibility, TakeHomeBaseLook, TakeHomeBlock, TakeHomeBlockFile, TakeHomeEntry (+57 more)

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.19
Nodes (9): CanAddSources(), TestCanAddSources(), notFoundIsNil(), parseLiveKey(), WithCampaign(), liveKey, liveKind, liveView (+1 more)

### Community 46 - "Feature"
Cohesion: 0.08
Nodes (25): FeatureEffects, findMod(), newMod(), parseFeatureSet(), parseMod(), parseUses(), SaveFeature(), UsesLabel() (+17 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.11
Nodes (30): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+22 more)

### Community 48 - "alert_templ.go"
Cohesion: 0.09
Nodes (25): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+17 more)

### Community 49 - "newTestEnv"
Cohesion: 0.03
Nodes (109): PageSourceKey(), UpsertCompendiumEntryParams, ParseSheet(), ParseFields(), activeFight(), TestConditionExpiresOnTurn(), TestDeleteActiveCombatant(), TestDeleteActiveCombatantLast() (+101 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (142): TestNamesMatchGo(), TestDecode(), TestCoreTraits(), TestEquipmentOptions(), TestSkillChoice(), TestPageClientRedirect(), TestArmorGrants(), TestArmorTrainingGrantsAndRemoval() (+134 more)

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
Cohesion: 0.18
Nodes (17): block, featuresUnder(), ParseWikidot(), sourceLine(), tableText(), roundTrip(), TestParseWikidotClass(), TestParseWikidotFeatAndBackground() (+9 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseEffects"
Cohesion: 0.17
Nodes (7): LevelUpChoice, armorCondition(), columnInts(), ParseEffects(), parseProfs(), applyASI(), raise()

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - "App"
Cohesion: 0.05
Nodes (37): fixture, tokens, constantTimeEqual(), credentialsMatch(), newFixture(), serve(), TestCredentialsMatch(), TestLoginAdminRefusedWithoutCredentials() (+29 more)

### Community 59 - "IfElse"
Cohesion: 0.10
Nodes (41): Checkbox(), Label(), initialValue(), Item(), RadioGroup(), state(), IfElse(), hpQuickForm() (+33 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "DownloadFiveTools"
Cohesion: 0.08
Nodes (36): parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets(), TestFiveToolsEdition(), TestFiveToolsMagicVariants(), TestImportFiveToolsBook(), TestParseFiveToolsBook() (+28 more)

### Community 62 - "mirror"
Cohesion: 0.36
Nodes (4): bookWriter, mirror, downloadBook(), filterDoc()

### Community 63 - "Sheet"
Cohesion: 0.05
Nodes (33): Part, Skill, TestCustomMods(), TestModifier(), TestResistances(), TestExplainSums(), skillByKey(), Sum() (+25 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "App"
Cohesion: 0.02
Nodes (66): isCleared(), TestMiddlewareIdentity(), Identity, FromContext(), SeedHabitats(), Campaign, Entity, LinkTarget (+58 more)

### Community 66 - "CN"
Cohesion: 0.08
Nodes (53): MediaProps, MediaVariant, Content(), Description(), Empty(), Header(), Media(), mediaClasses() (+45 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "Command"
Cohesion: 0.05
Nodes (65): Amount, CondOpKind, Effects, userText, parseFeature(), parseProf(), parseProfSet(), parseSet() (+57 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - "ftPrerequisite"
Cohesion: 0.22
Nodes (7): ftClassFeature, ftClassRefs, ftCode(), ftPrerequisite(), keepReferencedFeatures(), featuresSearchText(), ftFeatureKey()

### Community 72 - ".facetOpts"
Cohesion: 0.16
Nodes (18): facetCond, FacetMatch, Facet, CountFacetValuesRow, testFacet(), TestFacetDomainsHaveColors(), TestFacetOptions(), TestFacetTallyWords() (+10 more)

### Community 73 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 74 - "DecodeData"
Cohesion: 0.10
Nodes (25): internal/compendium, SkillChoice(), DecodeData(), TextData, AbilityKeys(), AddFeat(), SkillKeys(), Spellbook() (+17 more)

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

### Community 83 - "Site"
Cohesion: 0.18
Nodes (9): Site, fiveToolsPage(), FetchPage(), Page, pageSource(), ParsePageURL(), SavePage(), SiteByKey() (+1 more)

### Community 85 - "redirect.go"
Cohesion: 0.15
Nodes (6): keepAwake(), newConnListener(), route(), SplitTLS(), connListener, peekedConn

### Community 86 - "github.com/gin-gonic/gin.HandlerFunc"
Cohesion: 0.17
Nodes (3): IsLoopback(), TestIsLoopback(), sameOriginOnly()

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.11
Nodes (26): Websocket and live views, watchSheets(), TestStarterSets(), isRandomID(), shapeHash(), newLiveFixture(), TestCombatHidesUnrevealedNPC(), TestLiveAffects() (+18 more)

### Community 96 - "fields.js"
Cohesion: 0.18
Nodes (16): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+8 more)

### Community 98 - "live.js"
Cohesion: 0.33
Nodes (4): bindings(), reload(), roots(), within()

### Community 100 - "CompendiumKind"
Cohesion: 0.08
Nodes (19): dataFor(), FacetDefs(), KindFacets(), ListHomebrewByOwnerRow, ListHomebrewRow, CompendiumKind, TestFacetGroupsNoClearWhenNothingPicked(), facetPicked() (+11 more)

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.06
Nodes (55): DropMissing(), nonNil(), WriteTakeHome(), eventually(), testEnv, phoneGet(), phoneUpload(), TestAtHomeNoteRules() (+47 more)

### Community 103 - "Import"
Cohesion: 0.05
Nodes (64): HomebrewOwner, Source, sourceFormat, copySource(), importOnce(), newStore(), TestHomebrew(), TestImportIsIdempotent() (+56 more)

### Community 104 - "Hub"
Cohesion: 0.24
Nodes (5): ClientInfo, goneDevice, TestFiveToolsClassLevelUp(), Hub, TestCloseSessionAndCharacter()

### Community 105 - "time.Time"
Cohesion: 0.04
Nodes (32): ListImagesRow, ListHomeStartersRow, Fingerprint(), generate(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames() (+24 more)

### Community 106 - "NameDesc"
Cohesion: 0.11
Nodes (31): Cantrips(), firstTable(), LevelSpells(), OptionPrerequisite(), Options(), TestOptions(), NameDesc, Slugify() (+23 more)

### Community 107 - "ftBook"
Cohesion: 0.14
Nodes (23): ftBook, ftRec, each(), ftCastingTime(), ftCopyTargets(), ftDecode(), ftParts(), ftRecords() (+15 more)

### Community 108 - "Book"
Cohesion: 0.12
Nodes (24): rawBook, bookGroup(), fetchBooks(), FiveTools2024Set(), FiveToolsBooks(), Book, ImportedFiveTools(), normalizeBooks() (+16 more)

### Community 111 - "Merge"
Cohesion: 0.27
Nodes (12): sheetMap, finish(), GroupDiff, GroupKeys(), GroupLabel(), Merge(), signature(), TakeBuild() (+4 more)

### Community 113 - "NewClient"
Cohesion: 0.14
Nodes (26): isDevice(), New(), NewClient(), drain(), TestApprovedSurvivesDisconnect(), TestCatchUp(), TestCompendiumReachesEveryCampaign(), TestDeviceAnnouncements() (+18 more)

### Community 116 - "buildReview"
Cohesion: 0.10
Nodes (26): buildReview(), categoryKey(), cell(), columnOverview(), guessMapping(), headerScore(), httpHost(), importCategories() (+18 more)

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - "SourceIssue"
Cohesion: 0.36
Nodes (7): pinnedRefs(), sourceIssue(), featKey(), pinFeat(), SourceCopy, SourceIssue, sheetRef

### Community 119 - "starterEnv"
Cohesion: 0.30
Nodes (10): testEnv, pickerTicks(), serveStarterSets(), starterEnv(), TestImportsTickFromCampaignOnly(), TestPartialDownloadTicks(), TestPickerKeepsJobTicks(), TestSourcesCardStarterSets() (+2 more)

### Community 123 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 124 - "errBodyWriter"
Cohesion: 0.43
Nodes (3): errorText(), TestErrorText(), errBodyWriter

### Community 125 - "Pending"
Cohesion: 0.15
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

### Community 134 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.14
Nodes (18): heroInitiative(), lastID(), refusal(), SpellColumn(), spellBoxes(), spellChecklist(), TestSpellCounts(), TestTaughtPicked() (+10 more)

### Community 135 - "Queries"
Cohesion: 0.03
Nodes (103): HomeManifest, TakeHomeCampaign, TakeHomeManifest, FiveToolsImages(), bindFiveToolsImages(), Queries, Character, GetNewCharacterByTokenRow (+95 more)

### Community 136 - "github.com/a-h/templ.Component"
Cohesion: 0.05
Nodes (99): SearchCompendiumRow, Field, Combobox(), Content(), Empty(), Item(), List(), Command() (+91 more)

### Community 139 - ".renderCompendium"
Cohesion: 0.22
Nodes (6): CountCompendiumRow, browsePageSize(), TestBrowsePageSize(), CompendiumURL(), ImportNotice, CopyKey()

### Community 140 - ".Entry"
Cohesion: 0.09
Nodes (28): MonsterAction, addEntry(), setStat(), MonsterData, ValidKind(), TestTokensReadAsLabels(), HomebrewInput, HomebrewInputFor() (+20 more)

### Community 142 - ".characterLook"
Cohesion: 0.18
Nodes (4): SetCharacterCurrentImageParams, ToggleCharacterImageRevealedParams, UnlinkCharacterImageParams, lookOps

### Community 143 - "run.sh"
Cohesion: 0.56
Nodes (8): alive(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged(), unlock()

### Community 144 - "csvImports"
Cohesion: 0.21
Nodes (7): reviewForm(), importFiles(), TestCSVImportsEvictDeletesFiles(), TestCSVImportsPersist(), TestCSVImportsSetCell(), csvImport, csvImports

### Community 145 - "run"
Cohesion: 0.08
Nodes (25): loopbackHostOnly(), main(), parseFlags(), run(), TestLoopbackHostOnly(), TestParseFlags(), openBrowser(), Config (+17 more)

### Community 147 - "rosterCard"
Cohesion: 0.10
Nodes (23): CampaignSourcesLive(), sourceGroupButton(), CampaignSourcesView, sourceRowTitle(), CampaignOverview(), CampaignRoster(), deviceRow(), rosterCard() (+15 more)

### Community 148 - "main"
Cohesion: 0.15
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 176 - "ftItemData"
Cohesion: 0.24
Nodes (9): ArmorData, ftItem, o5eArmor, ItemData, ftArmor(), ftItemData(), TestFiveToolsItemMastery(), armorData() (+1 more)

### Community 178 - "Browser check"
Cohesion: 0.33
Nodes (5): Browser check, Roles, Saved states, The test instance, You are alone

### Community 179 - "dev:changed"
Cohesion: 0.40
Nodes (5): cmds, method, sources, exclude, dev:changed

### Community 180 - "release.sh"
Cohesion: 0.83
Nodes (3): die(), newer(), release.sh script

### Community 181 - "toast_templ.go"
Cohesion: 0.48
Nodes (6): Toaster(), toastIcon(), toastListItem(), Props, ToasterProps, Type

### Community 182 - "systemd-units.sh"
Cohesion: 0.83
Nodes (3): die(), render(), systemd-units.sh script

### Community 185 - "planSwitch"
Cohesion: 0.17
Nodes (6): featureSwitch, Pin, featureNames(), SubclassRef, planSwitch(), sameSlug()

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 189 - "tabs_templ.go"
Cohesion: 0.09
Nodes (42): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+34 more)

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 192 - "Topic"
Cohesion: 0.15
Nodes (7): Handler, patchMessage, stateHandler, viewPatch, Diff(), State, TestDiff()

### Community 194 - "dev:generate"
Cohesion: 0.29
Nodes (7): cmd, if, cmds, generates, internal, sources, dev:generate

### Community 195 - "lint"
Cohesion: 0.50
Nodes (4): cmds, desc, silent, lint

### Community 197 - "TestNewCharacterFromGM"
Cohesion: 0.20
Nodes (11): testEnv, mentionDoc(), newExtrasEnv(), TestBringBackAcceptExtras(), TestBringBackAcceptFiles(), TestBringBackStaleExtras(), TestNewCharacterFromGM(), TestNewCharacterFromVisitor() (+3 more)

### Community 198 - "use_collapsible_panel.js"
Cohesion: 0.53
Nodes (8): close(), getAnimationType(), getDimensions(), measureWithoutLayoutStyles(), mount(), open(), setDimensions(), statusOf()

### Community 199 - "CoreTraits"
Cohesion: 0.11
Nodes (19): ClassFeature, EquipmentItem, CoreTraits(), EquipmentOptions(), EquipmentOption, ClassData, dnd5eFeatures(), TestFiveToolsCoreTraitsShapes() (+11 more)

### Community 200 - "tasks"
Cohesion: 0.11
Nodes (18): cmds, cmds, desc, cmds, desc, cmds, desc, cmds (+10 more)

### Community 201 - "Path"
Cohesion: 0.07
Nodes (65): ContentProps, ctxKey, ctxState, DescriptionProps, FooterProps, HeaderProps, OverlayProps, PortalProps (+57 more)

### Community 203 - "planBringBack"
Cohesion: 0.18
Nodes (14): Character, TestNewCharacterTableSources(), buildSummary(), planBringBack(), planNewSources(), stateOf(), writeMerged(), HomeFileSource (+6 more)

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

### Community 212 - ".deleteUnused"
Cohesion: 0.21
Nodes (6): ListAttachmentFilesRow, attachmentRefs(), fresh(), inCampaign(), TestAttachmentRefs(), FileUse

### Community 213 - "compendiumSummary"
Cohesion: 0.16
Nodes (13): hrefQuery(), renderFragment(), TestCompendiumBrowseHasShell(), TestCompendiumSearchSlots(), TestCompendiumSummary(), TestFacetGroupsClear(), TestFacetOptsKeepStalePick(), TestKindOptionsAll() (+5 more)

### Community 214 - "Topic"
Cohesion: 0.15
Nodes (6): event, Topic, TopicKind, heldCollected(), fiveToolsJob, heldTopics

### Community 215 - ".fiveToolsRemove"
Cohesion: 0.31
Nodes (4): RemoveSourceDir(), TestRemoveSourceDir(), sourceInUseMsg(), sourceUsers()

### Community 217 - "CompendiumView"
Cohesion: 0.14
Nodes (16): ListHomebrewLinksRow, TestHrefKeepsPicksOfSelectedKinds(), CompendiumBrowse(), compendiumClear(), compendiumFilterCount(), compendiumQState(), CompendiumResults(), CompendiumSearch() (+8 more)

### Community 218 - ".reports"
Cohesion: 0.22
Nodes (16): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+8 more)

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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 604 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **75 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Path()` connect `Path` to `compendium_templ.go`, `takehome_test.go`, `report`, `SheetView`, `Queries`, `database/sql.NullInt64`, `github.com/a-h/templ.Component`, `net/http/httptest.ResponseRecorder`, `Condition`, `Spell`, `Viewer`, `csvImports`, `rosterCard`, `Open`, `github.com/a-h/templ.Attributes`, `CombatantView`, `TestBringBackAccept`, `nullID`, `select_templ.go`, `Look`, `.q`, `alert_templ.go`, `newTestEnv`, `testing.T`, `App`, `IfElse`, `tabs_templ.go`, `App`, `CN`, `TestNewCharacterFromGM`, `Path`, `planBringBack`, `ParseWiki`, `.deleteUnused`, `Player`, `.reports`, `newPlayerEnv`, `Import`, `NewClient`, `starterEnv`?**
  _High betweenness centrality (0.047) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _44 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.14689265536723164 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `fields.js`, `Path`, `Command`, `notes.js`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **Should `sheet_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.08097165991902834 - nodes in this community are weakly interconnected._
- **Why does `routePath()` connect `notes.js` to `testing.T`, `BlockEditor`, `notes.js`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._