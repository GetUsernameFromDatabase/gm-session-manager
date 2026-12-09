# Graph Report - gm-session-manager  (2026-12-09)

## Corpus Check
- 472 files · ~816,478 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 68 file(s) not represented in the graph (top: .templ 54, (none) 4, .css 4)

## Summary
- 6117 nodes · 32166 edges · 229 communities (164 shown, 65 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 2303 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1b92f789`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- CustomMod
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
- Condition
- Sheet
- combobox_templ.go
- floating_ui_dom.js
- perm.go
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- CompendiumKind
- HomeFileReview
- notes.js
- IfElse
- popover.js
- github.com/a-h/templ.Attributes
- Project Rules (CLAUDE.md, README)
- CompendiumKind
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
- github.com/a-h/templ.Component
- ImportView
- buildReview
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
- ParseEffects
- golangci-lint Config
- run
- Option
- radiogroup.js
- Campaign
- mirror
- Entity
- sqlc Config
- github.com/gin-gonic/gin.Context
- report
- Claude Settings
- Command
- use_transition_status.js
- playwright
- Visibility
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
- Import
- Lint and Release Rules
- redirect.go
- .fiveToolsView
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
- DownloadFiveTools
- starterEnv
- reportNames
- Slugify
- ftBook
- Book
- BlockEditor
- time.Time
- Input
- Client
- .reports
- LinkTarget
- writer
- vars
- cert.go
- BuilderExtra
- looseString
- CN
- popover_templ.go
- task
- Before/after pairs
- env
- jsconfig.json
- open5e.go
- ASIError
- Queries
- cert_test.go
- IMPORT_LINK_ROW
- IMPORT_LINK_FIELD
- tabs_templ.go
- .Entry
- Topic
- sourceUsedError
- run.sh
- MAX_SUB_BLOCKS
- run
- Session
- main
- .deleteUnused
- shared.d.ts
- CMD_FIELD
- CONSOLE_LEVELS
- CONSOLE_MSG
- CONSOLE_PAGE
- CONSOLE_SIZE
- writeBook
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
- Running on a server (Debian, Docker)
- Pending
- Browser check
- dev:changed
- release.sh
- fmt
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- net.IP
- sourceUsers
- IMPORT_CAT_SOURCE
- toast_templ.go
- dev:build
- Badge
- build.sh
- before
- csvImports
- ParseFiveTools
- dev:generate
- lint
- experiments
- update_test.go
- use_collapsible_panel.js
- ftItemData
- tasks
- names
- lint.sh
- seed
- SourceIssue
- run:before
- collapsible.js
- IMPORT_CAT_TARGET
- fmt.sh
- dev:migrations
- gofiles.sh
- .coreTraits
- IsLoopback
- lastTopLevelColon
- buildMigratedDB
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
- core/CLAUDE.md
- .facetOpts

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

## Communities (229 total, 65 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.14
Nodes (63): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+55 more)

### Community 1 - "CustomMod"
Cohesion: 0.10
Nodes (22): FeatureEffects, findMod(), newMod(), parseFeatureSet(), parseMod(), parseUses(), SaveFeature(), UsesLabel() (+14 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (119): keepAwake(), sourceFormat, fetchJSON(), replaceDir(), TestMirrorGetMissingFile(), formatOf(), Report, ImportProgress() (+111 more)

### Community 3 - "NewClient"
Cohesion: 0.20
Nodes (20): isDevice(), New(), NewClient(), drain(), TestApprovedSurvivesDisconnect(), TestCatchUp(), TestCompendiumReachesEveryCampaign(), TestDeviceAnnouncements() (+12 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "Hub"
Cohesion: 0.23
Nodes (4): ClientInfo, goneDevice, Hub, TestCloseSessionAndCharacter()

### Community 6 - "SheetView"
Cohesion: 0.05
Nodes (105): Slot, Signed(), Variant, Action(), Card(), Content(), Description(), Header() (+97 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "database/sql.NullInt64"
Cohesion: 0.02
Nodes (53): ListHomebrewByOwnerRow, ListHomebrewRow, GetImageRow, ListImagesRow, Attachment, ListHomeCharactersRow, EncounterStatus, ensureCategory() (+45 more)

### Community 9 - "ftPrerequisite"
Cohesion: 0.22
Nodes (8): ftClassFeature, ftClassRefs, ftCode(), ftWeaponVariant(), TestFiveToolsWeaponVariant(), keepReferencedFeatures(), featuresSearchText(), ftFeatureKey()

### Community 10 - "encoding/json.RawMessage"
Cohesion: 0.08
Nodes (41): ftClass, ftEntry, ftFeat, ftModOp, ftMonster, ftNamed, ftRace, ftSpell (+33 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "Condition"
Cohesion: 0.06
Nodes (29): Defense, Condition, CreateConditionParams, ListCombatantsRow, Defenses, ParseDefenses(), rollFor(), TestMalformedEffectSkipped() (+21 more)

### Community 13 - "Sheet"
Cohesion: 0.05
Nodes (35): Part, SetupSnapshot, Skill, TestCustomMods(), TestModifier(), TestResistances(), ArmorEffect(), magicParts() (+27 more)

### Community 14 - "combobox_templ.go"
Cohesion: 0.06
Nodes (63): Align, ChipProps, ChipsInputProps, ChipsProps, ContentProps, ctxKey, ctxState, EmptyProps (+55 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "perm.go"
Cohesion: 0.05
Nodes (65): ListCharacterNamesRow, GetBlockRow, internal/perm, Fields, NewLook(), ParseFields(), VisibleEntity(), VisibleLooks() (+57 more)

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
Cohesion: 0.06
Nodes (54): ContentProps, ctxKey, ctxState, Props, Collapsible(), Content(), initialOpen(), state() (+46 more)

### Community 21 - "HomeFileReview"
Cohesion: 0.12
Nodes (25): sheetMap, finish(), GroupDiff, GroupKeys(), GroupLabel(), Merge(), signature(), TakeBuild() (+17 more)

### Community 22 - "notes.js"
Cohesion: 0.09
Nodes (25): attachedPicture(), ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, nodeActions(), openWeb(), closeMenu() (+17 more)

### Community 23 - "IfElse"
Cohesion: 0.07
Nodes (56): Props, Footer(), Checkbox(), initialChecked(), Label(), initialValue(), Item(), RadioGroup() (+48 more)

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (141): ActionProps, DescriptionProps, Props, TitleProps, Variant, Props, Props, Size (+133 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "CompendiumKind"
Cohesion: 0.06
Nodes (40): ClassFeature, Decode(), ClassData, SpellData, dnd5eFeatures(), CompendiumEntry, TestSlotMaxima(), ClassFeature (+32 more)

### Community 28 - "CombatantView"
Cohesion: 0.11
Nodes (36): addCombatantForm(), addCombatants(), beingBadge(), combatantChip(), combatantName(), combatantRow(), conditionDialog(), conditionList() (+28 more)

### Community 29 - "TestBringBackAccept"
Cohesion: 0.13
Nodes (23): TakeHome, testEnv, mentionDoc(), newExtrasEnv(), TestBringBackAcceptExtras(), TestBringBackAcceptFiles(), TestBringBackStaleExtras(), TestNewCharacterFromGM() (+15 more)

### Community 30 - "app.js"
Cohesion: 0.07
Nodes (32): addSharedHeads(), checkLink(), checkLinks(), clearDisplay(), clearSourceSelection(), commandChoices(), commandHint(), commandState() (+24 more)

### Community 31 - "tabbable.js"
Cohesion: 0.14
Nodes (28): activeElement(), appendCandidates(), appendMatchingElements(), contains(), disableFocusInside(), enableFocusInside(), focusable(), getComposedChildren() (+20 more)

### Community 32 - "useDismiss"
Cohesion: 0.19
Nodes (25): contains(), getTarget(), isLastTraversableNode(), normalizeBubbles(), useDismiss(), addTargetEventListenerOnce(), close(), closeOnEscapeKeyDown() (+17 more)

### Community 33 - "NullID"
Cohesion: 0.07
Nodes (49): DeathSaves, passTurn(), stepTurn(), TestCombatantNamesFollowSource(), TestEncounterTransitions(), TestMonsterPortrait(), NullID(), deathFix() (+41 more)

### Community 34 - "takehome_test.go"
Cohesion: 0.16
Nodes (26): Kind, ManifestKind(), readLimited(), ReadTakeHome(), plainTakeHome(), rewriteZip(), sampleBringBack(), sampleFallback() (+18 more)

### Community 35 - "command.js"
Cohesion: 0.18
Nodes (24): activateItem(), commandScore(), commandScoreInner(), filterItems(), findNextSibling(), findPreviousSibling(), formatInput(), getSelectedItem() (+16 more)

### Community 36 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 37 - "planSwitch"
Cohesion: 0.16
Nodes (6): featureSwitch, Pin, featureNames(), SubclassRef, planSwitch(), sameSlug()

### Community 38 - "ParseAidedd"
Cohesion: 0.20
Nodes (19): abilityMod(), ParseAidedd(), statLabel(), textLines(), firstInt(), TestParseAidedd(), ParsePlainPage(), attr() (+11 more)

### Community 39 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 40 - "handoff"
Cohesion: 0.23
Nodes (3): closeServers(), removeFile(), handoff

### Community 41 - "github.com/a-h/templ.Component"
Cohesion: 0.04
Nodes (153): ListEntityFieldBacklinksRow, ListBacklinksRow, UI conventions, Alert(), Description(), Title(), Button(), Dialog() (+145 more)

### Community 42 - "ImportView"
Cohesion: 0.13
Nodes (22): ImageCategory, importCategories(), categoryRow(), columnOverview(), ImportCategoriesPart(), importCategoryList(), importFilterBar(), ImportReview() (+14 more)

### Community 43 - "buildReview"
Cohesion: 0.13
Nodes (21): buildReview(), categoryKey(), cell(), columnOverview(), guessMapping(), headerScore(), httpHost(), isHTTPLink() (+13 more)

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.21
Nodes (7): CanAddSources(), NotFoundIsNil(), parseLiveKey(), liveKey, liveKind, liveView, viewerCtx

### Community 46 - "CampaignSources"
Cohesion: 0.16
Nodes (15): campaignSourceRow(), CampaignSources(), CampaignSourcesLive(), sourceGroupButton(), CampaignSourcesView, sourceRowTitle(), FiveToolsProgress(), importBar() (+7 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.19
Nodes (20): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+12 more)

### Community 48 - "HomeFileReview"
Cohesion: 0.15
Nodes (14): campaignLink(), PendingRequests(), PendingGroup, bringBackCard(), HomeFilePage(), HomeFileRejected(), HomeFileReview(), newCharacterCard() (+6 more)

### Community 49 - "newTestEnv"
Cohesion: 0.02
Nodes (141): ParsePageURL(), TestParsePageURL(), UpsertCompendiumEntryParams, TestMarkdown(), ImageVersion(), Path(), TestPath(), TestPathPanicsOnWrongIDCount() (+133 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (160): TestNamesMatchGo(), TestDecode(), feature(), serveOpen5e(), TestDownloadOpen5e(), TestDownloadOpen5eBadName(), TestDownloadOpen5eFailureKeepsOld(), writeSRD() (+152 more)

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
Cohesion: 0.15
Nodes (21): block, cellAt(), classTable(), featuresUnder(), ParseWikidot(), slotCaster(), sourceLine(), tableText() (+13 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseEffects"
Cohesion: 0.06
Nodes (22): LevelUpChoice, armorGrants(), armorKinds(), armorOnly(), armorSourceKey(), ArmorTrainingText(), ParseArmorTraining(), TestArmorGrants() (+14 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - "run"
Cohesion: 0.05
Nodes (62): fixture, tokens, loopbackHostOnly(), main(), run(), TestLoopbackHostOnly(), heroInitiative(), lastID() (+54 more)

### Community 59 - "Option"
Cohesion: 0.07
Nodes (29): ListSubclassesOfRow, LevelUpPlan, Spell, SpellColumn(), SpellTotals(), spellFromRow(), spellNeed(), TestSubclassPanels() (+21 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "Campaign"
Cohesion: 0.05
Nodes (39): What to check, ftsQuery(), Search(), CountCompendiumRow, SearchCompendiumRow, Campaign, browsePageSize(), compendiumBack() (+31 more)

### Community 62 - "mirror"
Cohesion: 0.32
Nodes (5): bookWriter, mirror, downloadBook(), filterDoc(), filterSource()

### Community 63 - "Entity"
Cohesion: 0.08
Nodes (14): Entity, EntityKind, entityTopics(), linkEntityLook(), linkCharacterLook(), lookFree(), CreateEntityParams, SetCharacterCurrentImageParams (+6 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "github.com/gin-gonic/gin.Context"
Cohesion: 0.02
Nodes (56): Identity, FromContext(), PageSourceKey(), Combatant, Handlers, combatantRow(), uniqueName(), App (+48 more)

### Community 66 - "report"
Cohesion: 0.17
Nodes (12): folderName(), mdCell(), oneLine(), parseConsole(), saveScreenshot(), slugify(), TestFolderName(), TestMarkdownCell() (+4 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "Command"
Cohesion: 0.06
Nodes (58): Amount, CondOpKind, Effects, userText, parseFeature(), parseProf(), parseProfSet(), parseSet() (+50 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - "Visibility"
Cohesion: 0.05
Nodes (30): Note, NoteBlock, NoteKind, Visibility, ownerBlocks(), planNotes(), fileBlock(), tblBlock() (+22 more)

### Community 73 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 74 - "storeSource"
Cohesion: 0.17
Nodes (10): Site, Source, TestStoreSourceRollsBackOnAfterSave(), fiveToolsPage(), storeSource(), upsert(), Page, pageSource() (+2 more)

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
Cohesion: 0.06
Nodes (55): copySource(), importOnce(), newStore(), TestImportIsIdempotent(), TestImportRefusesHomebrewKey(), TestMonsterImageBinding(), TestNormalizedShapes(), TestRealSource() (+47 more)

### Community 85 - "redirect.go"
Cohesion: 0.26
Nodes (5): newConnListener(), route(), SplitTLS(), connListener, peekedConn

### Community 86 - ".fiveToolsView"
Cohesion: 0.20
Nodes (11): FiveTools2024Set(), RemoveFiveTools(), TestFiveTools2024Set(), TestRemoveFiveToolsRejectsBadIDs(), TestTickSet(), tickBooks(), tickSet(), FiveToolsView (+3 more)

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.11
Nodes (27): Player(), TestCanAddSources(), TestCanRemoveCondition(), BenchmarkSheetState(), testEnv, Websocket and live views, TestStarterSets(), TestNoteViewAudiences() (+19 more)

### Community 96 - "fields.js"
Cohesion: 0.18
Nodes (14): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+6 more)

### Community 98 - "live.js"
Cohesion: 0.33
Nodes (4): bindings(), reload(), roots(), within()

### Community 100 - "State"
Cohesion: 0.16
Nodes (8): patchMessage, stateHandler, viewPatch, Diff(), State, manyKeys(), TestDiff(), TestPatch()

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.07
Nodes (49): eventually(), testEnv, phoneGet(), phoneUpload(), TestAtHomeNoteRules(), TestBringBack(), TestHandoffExpiresAndReplaces(), TestHandoffNoNetwork() (+41 more)

### Community 103 - "DownloadFiveTools"
Cohesion: 0.16
Nodes (20): parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets(), TestFiveToolsEdition(), TestFiveToolsMagicVariants(), TestFiveToolsMagicWeapons(), TestParseFiveToolsBook() (+12 more)

### Community 104 - "starterEnv"
Cohesion: 0.24
Nodes (12): TestFiveToolsBooks(), UseTestServer(), testEnv, pickerTicks(), serveStarterSets(), starterEnv(), TestImportsTickFromCampaignOnly(), TestPartialDownloadTicks() (+4 more)

### Community 105 - "reportNames"
Cohesion: 0.29
Nodes (3): firstLine(), mdLinkText(), unreadReport

### Community 106 - "Slugify"
Cohesion: 0.06
Nodes (49): Cantrips(), firstTable(), LevelSpells(), OptionPrerequisite(), Options(), TestOptions(), NameDesc, TextData (+41 more)

### Community 107 - "ftBook"
Cohesion: 0.20
Nodes (14): ftBook, ftDistance, each(), ftAmount(), ftBaseKey(), ftCastingTime(), ftDuration(), ftParts() (+6 more)

### Community 108 - "Book"
Cohesion: 0.16
Nodes (15): rawBook, bookGroup(), fetchBooks(), FiveToolsBooks(), Book, ImportedFiveTools(), normalizeBooks(), readBooks() (+7 more)

### Community 109 - "BlockEditor"
Cohesion: 0.20
Nodes (5): BlockEditor, json(), links(), randomID(), sync()

### Community 111 - "time.Time"
Cohesion: 0.05
Nodes (26): ListHomeStartersRow, TestKeepsBodyNewCharacter(), TestKeepsBodyBringBack(), errorText(), keepsBody(), sentText(), TestErrorText(), TestSentText() (+18 more)

### Community 112 - "Input"
Cohesion: 0.04
Nodes (78): Description(), Field(), Group(), Label(), Input(), Content(), Group(), initialValue() (+70 more)

### Community 113 - "Client"
Cohesion: 0.16
Nodes (4): countingHandler, fakeHandler, message, Client

### Community 114 - ".reports"
Cohesion: 0.22
Nodes (16): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+8 more)

### Community 115 - "LinkTarget"
Cohesion: 0.22
Nodes (11): targetColumns(), LinkTarget, saveFieldLinks(), linkTarget(), docLinks(), linkInCampaign(), TestDocLinks(), writeBlockLinks() (+3 more)

### Community 116 - "writer"
Cohesion: 0.31
Nodes (8): Links, pmMark, pmNode, writer, applyMarks(), escape(), Markdown(), plain()

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - "cert.go"
Cohesion: 0.15
Nodes (4): generate(), serveSplit(), TestSplitTLS(), TestSplitTLSSilentConn()

### Community 119 - "BuilderExtra"
Cohesion: 0.23
Nodes (11): ItemData, builderVariant(), compendiumWeapon(), TestCompendiumWeapon(), variantWeaponName(), TestVariantWeaponName(), catchUpMasteries(), catchUpWeaponBases() (+3 more)

### Community 123 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 124 - "CN"
Cohesion: 0.05
Nodes (76): MediaProps, MediaVariant, SeedHabitats(), ListEntryCopiesRow, ListMonstersByNameRow, Encounter, Habitat, Entity (+68 more)

### Community 125 - "popover_templ.go"
Cohesion: 0.10
Nodes (32): Field, Command(), Group(), Content(), Description(), Header(), Popover(), state() (+24 more)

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

### Community 135 - "Queries"
Cohesion: 0.04
Nodes (67): Queries, GetNewCharacterByTokenRow, EffectMods(), EndsConcentration(), TestEndsConcentration(), TestValidateEffectMods(), TestWithEffects(), ValidateEffectMods() (+59 more)

### Community 136 - "cert_test.go"
Cohesion: 0.29
Nodes (9): Fingerprint(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname(), TestKeyFileIsPrivate(), TestLoadOrCreateCert() (+1 more)

### Community 139 - "tabs_templ.go"
Cohesion: 0.10
Nodes (40): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+32 more)

### Community 140 - ".Entry"
Cohesion: 0.08
Nodes (31): HomebrewOwner, MonsterAction, addEntry(), setStat(), TestHomebrew(), MonsterData, ValidKind(), TestTokensReadAsLabels() (+23 more)

### Community 141 - "Topic"
Cohesion: 0.15
Nodes (6): heldTopics, event, Handler, Topic, TopicKind, heldCollected()

### Community 143 - "run.sh"
Cohesion: 0.49
Nodes (9): alive(), claim(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged() (+1 more)

### Community 145 - "run"
Cohesion: 0.18
Nodes (14): parseFlags(), TestParseFlags(), Config, lookupFunc, describe(), fromLookup(), Load(), newValidator() (+6 more)

### Community 147 - "Session"
Cohesion: 0.08
Nodes (15): constantTimeEqual(), credentialsMatch(), TestCredentialsMatch(), TestTokens(), Manager, RequireAdmin(), hashToken(), newToken() (+7 more)

### Community 148 - "main"
Cohesion: 0.14
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 150 - ".deleteUnused"
Cohesion: 0.26
Nodes (4): ListAttachmentFilesRow, attachmentRefs(), fresh(), inCampaign()

### Community 157 - "writeBook"
Cohesion: 0.25
Nodes (7): loadSettings(), saveSettings(), TestSettingsFile(), TestStaleBooksBanner(), TestStartUpBrokenSettings(), TestStartUpRedownloads(), writeBook()

### Community 175 - "DecodeData"
Cohesion: 0.06
Nodes (38): EquipmentItem, internal/compendium, CoreTraits(), EquipmentOptions(), EquipmentOption, SkillChoice(), TestCoreTraits(), TestEquipmentOptions() (+30 more)

### Community 176 - "Running on a server (Debian, Docker)"
Cohesion: 0.18
Nodes (10): Backups, Day to day, Feedback, Folders, Own account, Rehearse, Rollback, Running on a server (Debian, Docker) (+2 more)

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

### Community 184 - "net.IP"
Cohesion: 0.52
Nodes (5): LANAddresses(), PreferDefaultRoute(), preferFirst(), TestPreferFirst(), handoffIPs()

### Community 185 - "sourceUsers"
Cohesion: 0.38
Nodes (4): RemoveSourceDir(), TestRemoveSourceDir(), sourceInUseMsg(), sourceUsers()

### Community 187 - "toast_templ.go"
Cohesion: 0.48
Nodes (6): Toaster(), toastIcon(), toastListItem(), Props, ToasterProps, Type

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 189 - "Badge"
Cohesion: 0.09
Nodes (34): Props, Variant, Badge(), badgeClasses(), starterSet(), CommaPrefixed(), Markdown(), classBadges() (+26 more)

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 192 - "csvImports"
Cohesion: 0.19
Nodes (8): reviewForm(), importFiles(), TestCSVImportsEvictDeletesFiles(), TestCSVImportsPersist(), TestCSVImportsSetCell(), ImportPending, csvImport, csvImports

### Community 193 - "ParseFiveTools"
Cohesion: 0.16
Nodes (16): ftCopyRef, ftRec, FiveToolsImages(), ftCopyTargets(), ftDecode(), ftRecords(), TestFiveToolsCopy(), copyIndex() (+8 more)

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

### Community 199 - "ftItemData"
Cohesion: 0.24
Nodes (9): ArmorData, ftItem, o5eArmor, ftArmor(), ftBonus(), ftItemData(), TestFiveToolsItemMastery(), armorData() (+1 more)

### Community 200 - "tasks"
Cohesion: 0.08
Nodes (24): cmds, cmds, desc, cmds, desc, cmds, internal, cmds (+16 more)

### Community 201 - "names"
Cohesion: 0.33
Nodes (6): ftRaceAbility(), SwitchFeature, SwitchPlan, names(), TestPlanSourceSwitch(), SourcePreviewView

### Community 203 - "seed"
Cohesion: 0.67
Nodes (3): cmds, desc, seed

### Community 204 - "SourceIssue"
Cohesion: 0.53
Nodes (5): pinnedRefs(), sourceIssue(), SourceCopy, SourceIssue, sheetRef

### Community 205 - "run:before"
Cohesion: 0.67
Nodes (3): cmds, desc, run:before

### Community 206 - "collapsible.js"
Cohesion: 0.52
Nodes (6): apply(), isTrigger(), panelFor(), setOpen(), toggle(), triggerOf()

### Community 209 - "dev:migrations"
Cohesion: 0.50
Nodes (4): cmds, method, sources, dev:migrations

### Community 211 - ".coreTraits"
Cohesion: 0.40
Nodes (4): ftSkillNames(), TestFiveToolsCoreTraitsShapes(), withCoreTraits(), ArmorKindNamed()

### Community 213 - "lastTopLevelColon"
Cohesion: 0.67
Nodes (3): lastTopLevelColon(), twImportantToV3(), twImportantToV4()

### Community 217 - "buildMigratedDB"
Cohesion: 0.50
Nodes (3): TestMain(), buildMigratedDB(), TestMain()

### Community 224 - "ParseSheet"
Cohesion: 0.09
Nodes (42): TestUpgradeSheet(), ParseSheet(), homeTableSheet(), TestLevelUpEpicBoon(), TestLevelUpFeatRaisesCon(), TestLevelUpFeats(), TestLevelUpFeatWithoutASI(), TestLevelUpGoneSubclass() (+34 more)

### Community 226 - "Character"
Cohesion: 0.04
Nodes (77): HomeManifest, TakeHomeBaseCharacter, TakeHomeCampaign, TakeHomeFallback, TakeHomeLevelUp, TakeHomeManifest, ListCharacterImagesRow, Character (+69 more)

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
Cohesion: 0.11
Nodes (19): facetCond, FacetMatch, FacetDefs(), Facet, Picks, KindFacets(), TestCountsHideOtherCampaignsHomebrew(), CountFacetValuesRow (+11 more)

## Knowledge Gaps
- **46 isolated node(s):** `npx`, `@playwright/mcp`, `DATA_DIR`, `gm-session-manager`, `testEnv` (+41 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 619 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **65 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Path()` connect `newTestEnv` to `compendium_templ.go`, `SheetView`, `Queries`, `database/sql.NullInt64`, `tabs_templ.go`, `combobox_templ.go`, `perm.go`, `CompendiumKind`, `.deleteUnused`, `IfElse`, `github.com/a-h/templ.Attributes`, `CombatantView`, `TestBringBackAccept`, `NullID`, `github.com/a-h/templ.Component`, `ImportView`, `CampaignSources`, `HomeFileReview`, `testing.T`, `run`, `Campaign`, `Badge`, `csvImports`, `github.com/gin-gonic/gin.Context`, `ParseWiki`, `Import`, `Player`, `ParseSheet`, `Character`, `newPlayerEnv`, `starterEnv`, `Slugify`, `Input`, `.reports`, `writer`, `CN`, `popover_templ.go`?**
  _High betweenness centrality (0.049) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _46 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.14117684970353184 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `newTestEnv`, `Import`, `Command`, `notes.js`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **Should `CustomMod` be split into smaller, more focused modules?**
  _Cohesion score 0.10080645161290322 - nodes in this community are weakly interconnected._
- **Why does `routePath()` connect `notes.js` to `testing.T`, `BlockEditor`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._