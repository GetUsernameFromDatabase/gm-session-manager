# Graph Report - gm-session-manager  (2026-12-09)

## Corpus Check
- 471 files · ~815,024 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 68 file(s) not represented in the graph (top: .templ 54, (none) 4, .css 4)

## Summary
- 6102 nodes · 32114 edges · 220 communities (145 shown, 75 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 2297 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `17637d3a`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- TestNewCharacterFromGM
- context.Context
- NewClient
- createProvider
- Hub
- SheetView
- combobox.js
- database/sql.NullInt64
- ftPrerequisite
- encoding/json.RawMessage
- select.js
- spellCounts
- Sheet
- ListHomebrewByOwnerRow
- floating_ui_dom.js
- perm.go
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- CompendiumKind
- HomeFileReview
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
- net/http/httptest.ResponseRecorder
- command.js
- dialog.js
- planSwitch
- ParseAidedd
- tooltip.js
- handoff
- github.com/a-h/templ.Component
- Visibility
- ListHomebrewRow
- composite.js
- viewerCtx
- spellsCard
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
- Session
- WizardView
- radiogroup.js
- mirror
- CompendiumView
- sqlc Config
- github.com/gin-gonic/gin.Context
- .renderCompendium
- Claude Settings
- Command
- use_transition_status.js
- playwright
- pause_windows.go
- checkbox.js
- switch.js
- app
- tabs.js
- portal.js
- useClick
- ParseWiki
- useFocus
- mark_others.js
- Import
- Lint and Release Rules
- cert.go
- useTypeahead
- Player
- Validator Rule
- Go Module
- fields.js
- live.js
- internal_backdrop.js
- mounted
- newPlayerEnv
- storeSource
- Attachment
- Slugify
- ftBook
- Book
- BlockEditor
- time.Time
- select_templ.go
- Client
- .reports
- notes.js
- vars
- NewUserError
- looseString
- task
- Before/after pairs
- env
- jsconfig.json
- open5e.go
- ASIError
- takehome_test.go
- writer
- IMPORT_LINK_ROW
- IMPORT_LINK_FIELD
- tabs_templ.go
- .Entry
- sourceUsedError
- run.sh
- MAX_SUB_BLOCKS
- run
- github.com/gin-gonic/gin.HandlerFunc
- main
- Merge
- shared.d.ts
- CMD_FIELD
- CONSOLE_LEVELS
- CONSOLE_MSG
- CONSOLE_PAGE
- CONSOLE_SIZE
- App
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
- DecodeData
- Pending
- Browser check
- dev:changed
- release.sh
- fmt
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- .editEntity
- IMPORT_CAT_SOURCE
- .deleteUnused
- dev:build
- CompendiumPath
- build.sh
- before
- csvImports
- ftRec
- dev:generate
- lint
- experiments
- use_collapsible_panel.js
- ftItemData
- tasks
- CountSharedByKindRow
- lint.sh
- seed
- run:before
- collapsible.js
- IMPORT_CAT_TARGET
- fmt.sh
- dev:migrations
- gofiles.sh
- .equipmentChoices
- db/CLAUDE.md
- IMPORT_STATUS_SHARED
- ParseSheet
- Character
- IMPORT_NOT_SAVED
- run:player
- run:test
- setup
- setup.sh
- start.sh
- facetOption
- core/CLAUDE.md
- .facetOpts
- Picks
- CountCompendiumRow
- ListSharedWithRow
- ListCompendiumByKindRow
- ListCompendiumBySlugsParams
- ListEntrySourcesBySlugsParams
- ListSharedEntriesRow
- ListSharedOrderRow

## God Nodes (most connected - your core abstractions)
1. `Path()` - 364 edges
2. `newTestEnv()` - 223 edges
3. `Button()` - 150 edges
4. `Sheet` - 146 edges
5. `CN()` - 123 edges
6. `SheetView` - 107 edges
7. `Queries` - 101 edges
8. `NullID()` - 100 edges
9. `CompendiumKind` - 76 edges
10. `IfElse()` - 69 edges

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

## Communities (220 total, 75 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.14
Nodes (62): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+54 more)

### Community 1 - "TestNewCharacterFromGM"
Cohesion: 0.12
Nodes (17): testEnv, mentionDoc(), newExtrasEnv(), TestBringBackAcceptExtras(), TestBringBackAcceptFiles(), TestBringBackStaleExtras(), TestNewCharacterFromGM(), TestNewCharacterFromVisitor() (+9 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (106): keepAwake(), sourceFormat, fetchJSON(), replaceDir(), TestMirrorGetMissingFile(), formatOf(), Report, ImportProgress() (+98 more)

### Community 3 - "NewClient"
Cohesion: 0.21
Nodes (21): New(), NewClient(), drain(), TestApprovedSurvivesDisconnect(), TestCatchUp(), TestCloseSessionAndCharacter(), TestCompendiumReachesEveryCampaign(), TestDeviceAnnouncements() (+13 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "Hub"
Cohesion: 0.16
Nodes (4): ClientInfo, goneDevice, Hub, isDevice()

### Community 6 - "SheetView"
Cohesion: 0.04
Nodes (142): Signed(), Button(), Dialog(), Close(), CloseFor(), Content(), Description(), Dialog() (+134 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "database/sql.NullInt64"
Cohesion: 0.02
Nodes (64): Defense, GetImageRow, ListImagesRow, Condition, Note, CreateConditionParams, ListHomeCharactersRow, ParseDefenses() (+56 more)

### Community 9 - "ftPrerequisite"
Cohesion: 0.20
Nodes (9): ftClassFeature, ftClassRefs, ftCode(), ftPrerequisite(), ftWeaponVariant(), TestFiveToolsWeaponVariant(), keepReferencedFeatures(), featuresSearchText() (+1 more)

### Community 10 - "encoding/json.RawMessage"
Cohesion: 0.06
Nodes (50): ftClass, ftCopyRef, ftEntry, ftFeat, ftModOp, ftMonster, ftNamed, ftRace (+42 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "spellCounts"
Cohesion: 0.50
Nodes (4): SpellColumn(), TestSpellCounts(), sortedColumns(), spellCounts()

### Community 13 - "Sheet"
Cohesion: 0.05
Nodes (34): Part, Skill, TestCustomMods(), TestModifier(), TestResistances(), ArmorEffect(), magicParts(), skillByKey() (+26 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "perm.go"
Cohesion: 0.05
Nodes (67): ListCharacterNamesRow, GetBlockRow, IsConditionSlug(), EffectMods(), TestValidateEffectMods(), ValidateEffectMods(), internal/perm, NewLook() (+59 more)

### Community 17 - "use_hover.js"
Cohesion: 0.09
Nodes (41): applySafePolygonPointerEventsMutation(), clearSafePolygonPointerEventsMutation(), createHoverInteraction(), emitClosed(), getDelay(), getRestMs(), hasIntersectingEdge(), isClickLikeOpenEvent() (+33 more)

### Community 18 - "floating_ui_core.js"
Cohesion: 0.13
Nodes (37): arrowMiddleware(), getLogicalSide(), hideMiddleware(), isRtlAt(), roundByDPR(), useAnchorPositioning(), getOffsetData(), middleware() (+29 more)

### Community 19 - "scroll_lock.js"
Cohesion: 0.11
Nodes (15): anchoredPopupScrollLock(), AnimationFrame, getViewportScroller(), hasInsetScrollbars(), isOverflowElement(), isPageScrollLocked(), preventScrollInsetScrollbars(), cleanup() (+7 more)

### Community 20 - "CompendiumKind"
Cohesion: 0.08
Nodes (24): FacetDefs(), KindFacets(), CompendiumKind, renderFragment(), TestCompendiumBrowseHasShell(), TestCompendiumSearchSlots(), TestFacetGroupsNoClearWhenNothingPicked(), facetBody() (+16 more)

### Community 21 - "HomeFileReview"
Cohesion: 0.10
Nodes (18): GroupDiff, GroupKeys(), GroupLabel(), TestMergeGroupsCoverSheet(), buildSummary(), groupView(), planBringBack(), stateOf() (+10 more)

### Community 22 - "notes.js"
Cohesion: 0.14
Nodes (21): nodeActions(), openWeb(), closeMenu(), imagesIn(), imageSrc(), isGM(), isImage(), KEEP_IMAGES (+13 more)

### Community 23 - "CustomMod"
Cohesion: 0.09
Nodes (26): FeatureEffects, findMod(), newMod(), parseFeatureSet(), parseMod(), parseUses(), SaveFeature(), UsesLabel() (+18 more)

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (205): Props, Props, ContentProps, ctxKey, ctxState, Props, Align, ChipProps (+197 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "Queries"
Cohesion: 0.08
Nodes (40): Decode(), ItemData, Queries, CompendiumEntry, ClassInfo, Character, ClassLevel, SourceRef (+32 more)

### Community 28 - "CombatantView"
Cohesion: 0.10
Nodes (37): Defenses, addCombatantForm(), addCombatants(), beingBadge(), combatantChip(), combatantName(), combatantRow(), conditionDialog() (+29 more)

### Community 29 - "TestBringBackAccept"
Cohesion: 0.28
Nodes (14): TakeHome, TestNewCharacterTableSources(), testEnv, homeSheet(), TestBringBackAccept(), TestBringBackPlayerUpload(), TestBringBackReject(), TestBringBackSources() (+6 more)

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
Cohesion: 0.04
Nodes (92): DeathSaves, TestMarkdown(), Path(), TestPath(), TestPathPanicsOnWrongIDCount(), testEnv, sourcesEnv(), TestCampaignSourcePicks() (+84 more)

### Community 34 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.22
Nodes (8): heroInitiative(), lastID(), refusal(), TestMadeAtHomeTokenAtTable(), npc, seeder, seedError, brokenWriter

### Community 35 - "command.js"
Cohesion: 0.18
Nodes (24): activateItem(), commandScore(), commandScoreInner(), filterItems(), findNextSibling(), findPreviousSibling(), formatInput(), getSelectedItem() (+16 more)

### Community 36 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 37 - "planSwitch"
Cohesion: 0.08
Nodes (17): featureSwitch, Pin, featureNames(), SubclassRef, SwitchPlan, PlanSourceSwitch(), planSwitch(), sameSlug() (+9 more)

### Community 38 - "ParseAidedd"
Cohesion: 0.20
Nodes (19): abilityMod(), ParseAidedd(), statLabel(), textLines(), firstInt(), TestParseAidedd(), ParsePlainPage(), attr() (+11 more)

### Community 39 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 40 - "handoff"
Cohesion: 0.22
Nodes (3): closeServers(), removeFile(), handoff

### Community 41 - "github.com/a-h/templ.Component"
Cohesion: 0.03
Nodes (168): What to check, ListMonstersByNameRow, ListEntityFieldBacklinksRow, ListBacklinksRow, Field, Checkbox(), Content(), Description() (+160 more)

### Community 42 - "Visibility"
Cohesion: 0.04
Nodes (65): ListCharacterImagesRow, NoteBlock, NoteKind, Visibility, TakeHomeBaseLook, TakeHomeBlock, TakeHomeBlockFile, TakeHomeEntry (+57 more)

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.21
Nodes (7): CanAddSources(), NotFoundIsNil(), parseLiveKey(), liveKey, liveKind, liveView, viewerCtx

### Community 46 - "spellsCard"
Cohesion: 0.04
Nodes (66): Props, Size, ActionProps, ContentProps, DescriptionProps, FooterProps, HeaderProps, Props (+58 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.11
Nodes (30): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+22 more)

### Community 48 - "alert_templ.go"
Cohesion: 0.09
Nodes (23): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+15 more)

### Community 49 - "newTestEnv"
Cohesion: 0.03
Nodes (104): UpsertCompendiumEntryParams, ImageVersion(), Gotchas, internal/web, Tests, TestConditionExpiresOnTurn(), TestCreateInMissingCampaign(), TestRenameDeleteCampaign() (+96 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (161): TestUpdateHandsOverToMain(), TestNamesMatchGo(), TestDecode(), EquipmentOptions(), TestEquipmentOptions(), DownloadFiveTools(), RemoveFiveTools(), readDoc() (+153 more)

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
Cohesion: 0.11
Nodes (27): block, ClassFeature, CoreTraits(), TestCoreTraits(), ClassData, TestFiveToolsCoreTraitsShapes(), withCoreTraits(), cellAt() (+19 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseEffects"
Cohesion: 0.06
Nodes (24): LevelUpChoice, armorGrants(), armorKinds(), armorOnly(), armorSourceKey(), ArmorTrainingText(), ParseArmorTraining(), TestArmorGrants() (+16 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - "Session"
Cohesion: 0.08
Nodes (17): tokens, constantTimeEqual(), credentialsMatch(), IsLoopback(), isCleared(), TestCredentialsMatch(), TestIsLoopback(), TestMiddlewareIdentity() (+9 more)

### Community 59 - "WizardView"
Cohesion: 0.06
Nodes (60): LevelUpPlan, attrString(), generateSVG(), getIconContent(), Props, Icon(), Label(), initialValue() (+52 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 62 - "mirror"
Cohesion: 0.36
Nodes (4): bookWriter, mirror, downloadBook(), filterDoc()

### Community 63 - "CompendiumView"
Cohesion: 0.15
Nodes (14): ListHomebrewLinksRow, TestCompendiumSummary(), TestHrefKeepsPicksOfSelectedKinds(), compendiumClear(), compendiumFilterCount(), compendiumQState(), CompendiumSearch(), compendiumShared() (+6 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "github.com/gin-gonic/gin.Context"
Cohesion: 0.02
Nodes (54): Site, FromContext(), ValidKind(), RemoveSourceDir(), TestRemoveSourceDir(), Page, pageSource(), PageSourceKey() (+46 more)

### Community 66 - ".renderCompendium"
Cohesion: 0.07
Nodes (41): SearchCompendiumRow, browsePageSize(), Content(), DisableTrigger(), state(), Tooltip(), Trigger(), CompendiumRest() (+33 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "Command"
Cohesion: 0.05
Nodes (61): Amount, CondOpKind, Effects, userText, parseFeature(), parseProf(), parseProfSet(), parseSet() (+53 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 73 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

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

### Community 83 - "Import"
Cohesion: 0.04
Nodes (79): fixture, main(), run(), linkTarget, migration, newFixture(), serve(), TestLoginAdminRefusedWithoutCredentials() (+71 more)

### Community 85 - "cert.go"
Cohesion: 0.07
Nodes (23): Fingerprint(), generate(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname(), TestKeyFileIsPrivate() (+15 more)

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.08
Nodes (37): Player(), TestCanAddSources(), TestCanRemoveCondition(), BenchmarkCompendiumFacets(), BenchmarkCompendiumList(), BenchmarkEncounterState(), BenchmarkImportReview(), BenchmarkSheetState() (+29 more)

### Community 96 - "fields.js"
Cohesion: 0.18
Nodes (14): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+6 more)

### Community 98 - "live.js"
Cohesion: 0.33
Nodes (4): bindings(), reload(), roots(), within()

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.07
Nodes (48): eventually(), testEnv, phoneGet(), phoneUpload(), TestAtHomeNoteRules(), TestBringBack(), TestHandoffExpiresAndReplaces(), TestHandoffNoNetwork() (+40 more)

### Community 103 - "storeSource"
Cohesion: 0.14
Nodes (19): Source, TestStoreSourceRollsBackOnAfterSave(), FiveToolsImages(), parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets(), TestFiveToolsEdition() (+11 more)

### Community 105 - "Attachment"
Cohesion: 0.06
Nodes (15): Attachment, firstLine(), folderName(), mdLinkText(), saveScreenshot(), slugify(), TestFolderName(), csvSource() (+7 more)

### Community 106 - "Slugify"
Cohesion: 0.05
Nodes (51): Cantrips(), firstTable(), LevelSpells(), OptionPrerequisite(), Options(), TestOptions(), NameDesc, Slugify() (+43 more)

### Community 107 - "ftBook"
Cohesion: 0.15
Nodes (19): ftBook, ftDistance, each(), ftAmount(), ftBaseKey(), ftCastingTime(), ftDuration(), ftRange() (+11 more)

### Community 108 - "Book"
Cohesion: 0.14
Nodes (23): rawBook, bookGroup(), fetchBooks(), FiveTools2024Set(), FiveToolsBooks(), Book, ImportedFiveTools(), normalizeBooks() (+15 more)

### Community 111 - "time.Time"
Cohesion: 0.06
Nodes (24): ListHomeStartersRow, TestKeepsBodyNewCharacter(), TestKeepsBodyBringBack(), errorText(), keepsBody(), sentText(), TestErrorText(), TestSentText() (+16 more)

### Community 112 - "select_templ.go"
Cohesion: 0.05
Nodes (68): ImageCategory, Content(), Group(), initialValue(), Item(), itemLabel(), Label(), Select() (+60 more)

### Community 113 - "Client"
Cohesion: 0.07
Nodes (17): heldTopics, countingHandler, event, fakeHandler, Handler, message, patchMessage, stateHandler (+9 more)

### Community 114 - ".reports"
Cohesion: 0.22
Nodes (16): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+8 more)

### Community 115 - "notes.js"
Cohesion: 0.11
Nodes (8): ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, json(), links(), randomID(), sync()

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - "NewUserError"
Cohesion: 0.03
Nodes (48): SpellData, Combatant, Encounter, ListCombatantsRow, RevertSheet(), TestRevertSheet(), EncounterStatus, combatantRow() (+40 more)

### Community 123 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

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
Nodes (22): Entry, fixture, fixtures, normalizer, o5eProperty, TestOpen5eHabitats(), TestOpen5eMastery(), TestUnflattenTable() (+14 more)

### Community 135 - "takehome_test.go"
Cohesion: 0.05
Nodes (65): CharacterFile, writeFile(), TakeHomeFile, TakeHomeSource, ManifestKind(), readLimited(), ReadTakeHome(), plainTakeHome() (+57 more)

### Community 136 - "writer"
Cohesion: 0.14
Nodes (16): Links, pmMark, pmNode, writer, applyMarks(), escape(), Markdown(), plain() (+8 more)

### Community 139 - "tabs_templ.go"
Cohesion: 0.10
Nodes (38): Title(), Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses() (+30 more)

### Community 140 - ".Entry"
Cohesion: 0.09
Nodes (29): HomebrewOwner, MonsterAction, addEntry(), setStat(), MonsterData, TestTokensReadAsLabels(), HomebrewInput, HomebrewInputFor() (+21 more)

### Community 143 - "run.sh"
Cohesion: 0.56
Nodes (8): alive(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged(), unlock()

### Community 145 - "run"
Cohesion: 0.09
Nodes (24): loopbackHostOnly(), main(), parseFlags(), run(), TestLoopbackHostOnly(), TestParseFlags(), openBrowser(), Config (+16 more)

### Community 147 - "github.com/gin-gonic/gin.HandlerFunc"
Cohesion: 0.16
Nodes (5): RequireAdmin(), assetETags(), immutableAsset(), sameOriginOnly(), useValidateTag()

### Community 148 - "main"
Cohesion: 0.15
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 150 - "Merge"
Cohesion: 0.15
Nodes (20): sheetMap, addedRemoved(), describe(), diffNames(), finish(), itemNames(), Merge(), orNone() (+12 more)

### Community 157 - "App"
Cohesion: 0.14
Nodes (7): App, loadSettings(), saveSettings(), TestSettingsFile(), appState, fiveToolsJob, settings

### Community 175 - "DecodeData"
Cohesion: 0.08
Nodes (33): internal/compendium, SkillChoice(), TestSkillChoice(), dataFor(), DecodeData(), TextData, AbilityKeys(), SkillKeys() (+25 more)

### Community 177 - "Pending"
Cohesion: 0.27
Nodes (3): PendingState, randomID(), Pending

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

### Community 184 - ".editEntity"
Cohesion: 0.05
Nodes (28): targetColumns(), Entity, EntityKind, LinkTarget, Fields, ParseFields(), entityTopics(), linkEntityLook() (+20 more)

### Community 187 - ".deleteUnused"
Cohesion: 0.23
Nodes (5): ListAttachmentFilesRow, attachmentRefs(), fresh(), inCampaign(), FileUse

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 189 - "CompendiumPath"
Cohesion: 0.04
Nodes (81): Props, Variant, SeedHabitats(), CountEntriesBySourceRow, ListEntryCopiesRow, Habitat, UI conventions, Badge() (+73 more)

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 192 - "csvImports"
Cohesion: 0.09
Nodes (28): ensureCategory(), buildReview(), categoryKey(), cell(), columnOverview(), guessMapping(), headerScore(), httpHost() (+20 more)

### Community 193 - "ftRec"
Cohesion: 0.27
Nodes (8): ftRec, ftCopyTargets(), ftDecode(), ftMod(), ftName(), ftReplaceText(), ftResolve(), ftVersions()

### Community 194 - "dev:generate"
Cohesion: 0.29
Nodes (7): cmd, if, cmds, generates, internal, sources, dev:generate

### Community 195 - "lint"
Cohesion: 0.50
Nodes (4): cmds, desc, silent, lint

### Community 198 - "use_collapsible_panel.js"
Cohesion: 0.53
Nodes (8): close(), getAnimationType(), getDimensions(), measureWithoutLayoutStyles(), mount(), open(), setDimensions(), statusOf()

### Community 199 - "ftItemData"
Cohesion: 0.24
Nodes (9): ArmorData, ftItem, o5eArmor, ftArmor(), ftBonus(), ftItemData(), TestFiveToolsItemMastery(), armorData() (+1 more)

### Community 200 - "tasks"
Cohesion: 0.08
Nodes (24): cmds, cmds, desc, cmds, desc, cmds, internal, cmds (+16 more)

### Community 203 - "seed"
Cohesion: 0.67
Nodes (3): cmds, desc, seed

### Community 205 - "run:before"
Cohesion: 0.67
Nodes (3): cmds, desc, run:before

### Community 206 - "collapsible.js"
Cohesion: 0.52
Nodes (6): apply(), isTrigger(), panelFor(), setOpen(), toggle(), triggerOf()

### Community 209 - "dev:migrations"
Cohesion: 0.50
Nodes (4): cmds, method, sources, dev:migrations

### Community 211 - ".equipmentChoices"
Cohesion: 0.18
Nodes (9): EquipmentItem, EquipmentOption, compendiumWeapon(), TestCompendiumWeapon(), applyEquipment(), TestOptionText(), optionText(), EquipmentChoice (+1 more)

### Community 224 - "ParseSheet"
Cohesion: 0.07
Nodes (54): TestRealSource(), Import(), TestUpgradeSheet(), ParseSheet(), homeTableSheet(), joinHabitats(), TestCompendiumHabitatFilter(), TestEntryBackKeepsFilters() (+46 more)

### Community 226 - "Character"
Cohesion: 0.05
Nodes (41): HomeManifest, TakeHomeBaseCharacter, TakeHomeCampaign, TakeHomeManifest, Character, GetNewCharacterByTokenRow, Campaign(), CharacterFileName() (+33 more)

### Community 232 - "run:player"
Cohesion: 0.67
Nodes (3): cmds, desc, run:player

### Community 233 - "run:test"
Cohesion: 0.67
Nodes (3): cmds, desc, run:test

### Community 234 - "setup"
Cohesion: 0.67
Nodes (3): cmds, desc, setup

### Community 238 - "facetOption"
Cohesion: 0.29
Nodes (7): TestPicked(), facetOptions(), kindSet(), picked(), toggled(), facetGroup, facetOption

### Community 244 - ".facetOpts"
Cohesion: 0.20
Nodes (13): facetCond, FacetMatch, Facet, CountFacetValuesRow, testFacet(), TestFacetDomainsHaveColors(), TestFacetOptions(), TestFacetTallyWords() (+5 more)

### Community 278 - "Picks"
Cohesion: 0.38
Nodes (3): Picks, ReadPicks(), TestReadPicks()

## Knowledge Gaps
- **46 isolated node(s):** `npx`, `@playwright/mcp`, `DATA_DIR`, `gm-session-manager`, `testEnv` (+41 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 617 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **75 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Path()` connect `nullID` to `compendium_templ.go`, `TestNewCharacterFromGM`, `context.Context`, `SheetView`, `takehome_test.go`, `writer`, `tabs_templ.go`, `perm.go`, `HomeFileReview`, `github.com/a-h/templ.Attributes`, `CombatantView`, `TestBringBackAccept`, `net/http/httptest.ResponseRecorder`, `github.com/a-h/templ.Component`, `spellsCard`, `alert_templ.go`, `newTestEnv`, `testing.T`, `.editEntity`, `WizardView`, `.deleteUnused`, `CompendiumPath`, `csvImports`, `github.com/gin-gonic/gin.Context`, `.renderCompendium`, `ParseWiki`, `Import`, `Player`, `ParseSheet`, `Character`, `newPlayerEnv`, `Attachment`, `Slugify`, `select_templ.go`, `.reports`, `NewUserError`?**
  _High betweenness centrality (0.045) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _46 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.14345903828054893 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `newTestEnv`, `Command`, `notes.js`, `nullID`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **Should `TestNewCharacterFromGM` be split into smaller, more focused modules?**
  _Cohesion score 0.12 - nodes in this community are weakly interconnected._
- **Why does `routePath()` connect `notes.js` to `testing.T`, `notes.js`, `BlockEditor`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._