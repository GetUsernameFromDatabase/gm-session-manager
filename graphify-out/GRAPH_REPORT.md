# Graph Report - gm-session-manager  (2026-12-09)

## Corpus Check
- 471 files · ~814,295 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 68 file(s) not represented in the graph (top: .templ 54, (none) 4, .css 4)

## Summary
- 6099 nodes · 32096 edges · 250 communities (174 shown, 76 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 2290 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `cf585451`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- CountEntriesBySourceRow
- context.Context
- takehome_test.go
- createProvider
- dialog_templ.go
- SheetView
- combobox.js
- database/sql.NullInt64
- Who
- encoding/json.RawMessage
- select.js
- Condition
- Sheet
- Option
- floating_ui_dom.js
- perm.go
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- CompendiumKind
- Path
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
- applyNotes
- viewerCampaign
- composite.js
- viewerCtx
- CampaignSources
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
- entityForm
- mirror
- CompendiumView
- sqlc Config
- github.com/gin-gonic/gin.Context
- ImportView
- Claude Settings
- Command
- use_transition_status.js
- playwright
- DownloadOpen5e
- pause_windows.go
- checkbox.js
- normalize_test.go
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
- FromContext
- useTypeahead
- Player
- Validator Rule
- Go Module
- fields.js
- live.js
- internal_backdrop.js
- .entityLook
- mounted
- newPlayerEnv
- storeSource
- cert.go
- .importCharacter
- Slugify
- ftBook
- Book
- BlockEditor
- time.Time
- Input
- Client
- .reports
- notes.js
- errBodyWriter
- vars
- NewUserError
- Values Go and JS share
- looseString
- toast_templ.go
- applyNotes
- task
- Before/after pairs
- env
- jsconfig.json
- open5e.go
- ASIError
- TakeHomeFile
- writer
- IMPORT_LINK_ROW
- IMPORT_LINK_FIELD
- tabs_templ.go
- .Entry
- popover_templ.go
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
- ftDuration
- Pending
- Browser check
- dev:changed
- release.sh
- fmt
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- LinkTarget
- Redirect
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
- NoteKind
- use_collapsible_panel.js
- ftItemData
- tasks
- CountSharedByKindRow
- lint.sh
- seed
- BuilderPickItems
- run:before
- collapsible.js
- IMPORT_CAT_TARGET
- fmt.sh
- dev:migrations
- gofiles.sh
- BuilderExtra
- SourceIssue
- names
- .homeFileAccept
- .coreTraits
- Campaign
- db/CLAUDE.md
- IMPORT_STATUS_SHARED
- ParseSheet
- takehome.go
- IMPORT_NOT_SAVED
- run:player
- run:test
- setup
- setup.sh
- start.sh
- facetOption
- core/CLAUDE.md
- GetImageRow
- .facetOpts
- .combatantHP
- cert_test.go
- DBTX
- .fiveToolsRemove
- run
- net.IP
- Campaign
- ImportProgress
- Picks
- .renderCompendium
- ListSharedWithRow
- ListCompendiumByKindRow
- ListCompendiumBySlugsParams
- ListEntrySourcesBySlugsParams
- ListSharedEntriesRow
- ListSharedOrderRow
- .ListSpellsForClass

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

## Communities (250 total, 76 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.14
Nodes (62): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+54 more)

### Community 1 - "CountEntriesBySourceRow"
Cohesion: 0.08
Nodes (27): CountEntriesBySourceRow, CountSharedBySourceRow, CompendiumSource, booksUsed(), TestBooksUsed(), TestSourceOrigin(), lostDot(), sourceCountLink() (+19 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (78): keepAwake(), ListImageCharactersRow, ListImageEntitiesRow, SearchReadableBlocksRow, CreateCombatantParams, EntityKind, AddBlockAudienceParams, AddHabitatByNameParams (+70 more)

### Community 3 - "takehome_test.go"
Cohesion: 0.24
Nodes (24): writeFile(), ReadTakeHome(), plainTakeHome(), rewriteZip(), sampleBringBack(), sampleFallback(), sampleNewCharacter(), sampleStarter() (+16 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "dialog_templ.go"
Cohesion: 0.10
Nodes (50): ContentProps, ctxKey, ctxState, DescriptionProps, FooterProps, HeaderProps, OverlayProps, PortalProps (+42 more)

### Community 6 - "SheetView"
Cohesion: 0.05
Nodes (98): Signed(), Variant, Action(), Card(), Content(), Description(), Header(), Title() (+90 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "database/sql.NullInt64"
Cohesion: 0.02
Nodes (54): ListImagesRow, Attachment, Encounter, NoteBlock, ListHomeCharactersRow, EncounterStatus, nullID(), saveSniffed() (+46 more)

### Community 9 - "Who"
Cohesion: 0.08
Nodes (8): Handlers, App, Deps, Who, IsHTMX(), CompendiumRest(), SwitcherResults(), LinkItem

### Community 10 - "encoding/json.RawMessage"
Cohesion: 0.08
Nodes (34): ftClass, ftCopyRef, ftEntry, ftFeat, ftModOp, ftMonster, ftNamed, ftRace (+26 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "Condition"
Cohesion: 0.05
Nodes (31): Condition, CreateConditionParams, ListCombatantsRow, EffectEnd, passTurn(), rollFor(), stepTurn(), TestMalformedEffectSkipped() (+23 more)

### Community 13 - "Sheet"
Cohesion: 0.04
Nodes (39): Part, Skill, findItem(), parseArmor(), parseWeapon(), SaveWeapon(), TestCustomMods(), TestModifier() (+31 more)

### Community 14 - "Option"
Cohesion: 0.11
Nodes (17): dnd5eFeatures(), ListSubclassesOfRow, ClassFeature, LevelUpPlan, spellNeed(), subclassIndex(), subclassOptions(), subclassPanels() (+9 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "perm.go"
Cohesion: 0.04
Nodes (65): ListCharacterNamesRow, GetBlockRow, Visibility, internal/perm, NewLook(), VisibleEntity(), VisibleLooks(), BlockVisibilities() (+57 more)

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
Cohesion: 0.09
Nodes (23): dataFor(), FacetDefs(), KindFacets(), CompendiumKind, TestCompendiumSearchSlots(), facetBody(), facetLineChips(), facetPicked() (+15 more)

### Community 21 - "Path"
Cohesion: 0.06
Nodes (42): What to check, Path(), fiveToolsBack(), TestFiveToolsBack(), TestNewCharacterFromVisitor(), TestNewCharacterVisitorGone(), campaignLink(), CampaignOverview() (+34 more)

### Community 22 - "notes.js"
Cohesion: 0.11
Nodes (24): nodeActions(), openWeb(), closeMenu(), imagesIn(), imageSrc(), isGM(), isImage(), KEEP_IMAGES (+16 more)

### Community 23 - "CustomMod"
Cohesion: 0.09
Nodes (27): FeatureEffects, findMod(), newMod(), parseFeatureSet(), parseMod(), parseUses(), AddFeat(), SaveFeature() (+19 more)

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (186): Props, Props, Variant, Props, Size, ActionProps, ContentProps, DescriptionProps (+178 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "Queries"
Cohesion: 0.07
Nodes (43): Decode(), ItemData, Queries, CompendiumEntry, ClassInfo, ClassLevel, SourceRef, PlanSourceSwitch() (+35 more)

### Community 28 - "CombatantView"
Cohesion: 0.11
Nodes (31): beingBadge(), combatantChip(), combatantName(), combatantRow(), conditionDialog(), conditionList(), downBadge(), Encounter() (+23 more)

### Community 29 - "TestBringBackAccept"
Cohesion: 0.09
Nodes (34): TakeHome, testEnv, mentionDoc(), newExtrasEnv(), TestBringBackAcceptExtras(), TestBringBackAcceptFiles(), TestBringBackStaleExtras(), TestNewCharacterFromGM() (+26 more)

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
Cohesion: 0.07
Nodes (48): DeathSaves, TestCombatantNamesFollowSource(), TestEncounterTransitions(), TestMonsterPortrait(), NoteHeld(), NullID(), deathFix(), effectFix (+40 more)

### Community 34 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.11
Nodes (17): loopbackHostOnly(), heroInitiative(), lastID(), refusal(), serve(), TestMadeAtHomeTokenAtTable(), TestTakeHomeCarriesMadeAtHomeToken(), hasBlock() (+9 more)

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
Cohesion: 0.14
Nodes (5): IsLoopback(), TestIsLoopback(), closeServers(), removeFile(), handoff

### Community 41 - "github.com/a-h/templ.Component"
Cohesion: 0.05
Nodes (117): UI conventions, Badge(), Checkbox(), Content(), Description(), Empty(), Header(), Media() (+109 more)

### Community 42 - "applyNotes"
Cohesion: 0.07
Nodes (36): ListCharacterImagesRow, TakeHomeBaseLook, TakeHomeEntry, TakeHomeLook, rewriteDocAttachments(), applyLooks(), applyNotes(), attachmentNeeded() (+28 more)

### Community 43 - "viewerCampaign"
Cohesion: 0.09
Nodes (15): Site, ReadPicks(), TestReadPicks(), fiveToolsPage(), FetchPage(), Page, ParsePageURL(), SavePage() (+7 more)

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.21
Nodes (7): CanAddSources(), NotFoundIsNil(), parseLiveKey(), liveKey, liveKind, liveView, viewerCtx

### Community 46 - "CampaignSources"
Cohesion: 0.10
Nodes (21): campaignSourceRow(), CampaignSources(), CampaignSourcesLive(), sourceGroupButton(), CampaignSourcesView, sourceRowTitle(), FiveToolsProgress(), importBar() (+13 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.11
Nodes (30): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+22 more)

### Community 48 - "alert_templ.go"
Cohesion: 0.13
Nodes (19): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+11 more)

### Community 49 - "newTestEnv"
Cohesion: 0.03
Nodes (106): PageSourceKey(), UpsertCompendiumEntryParams, ParseFields(), Tests, activeFight(), TestConditionExpiresOnTurn(), TestDeleteActiveCombatant(), TestDeleteActiveCombatantLast() (+98 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (152): TestNamesMatchGo(), TestDecode(), TestCoreTraits(), TestSkillChoice(), FiveToolsImages(), parseFiveToolsBook(), parseFiveToolsBookReport(), readBook() (+144 more)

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
Cohesion: 0.14
Nodes (23): block, ClassFeature, ClassData, cellAt(), classTable(), featuresUnder(), ParseWikidot(), slotCaster() (+15 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseEffects"
Cohesion: 0.06
Nodes (25): LevelUpChoice, armorGrants(), armorKinds(), armorOnly(), armorSourceKey(), ArmorTrainingText(), ParseArmorTraining(), TestArmorGrants() (+17 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - "Session"
Cohesion: 0.06
Nodes (33): fixture, tokens, main(), run(), constantTimeEqual(), credentialsMatch(), newFixture(), TestCredentialsMatch() (+25 more)

### Community 59 - "WizardView"
Cohesion: 0.08
Nodes (50): Footer(), attrString(), generateSVG(), getIconContent(), Props, Icon(), initialValue(), Item() (+42 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "entityForm"
Cohesion: 0.09
Nodes (28): ListEntityFieldBacklinksRow, Entity, Field, Fields, Look, initialChecked(), Switch(), initials() (+20 more)

### Community 62 - "mirror"
Cohesion: 0.15
Nodes (12): bookWriter, ftClassFeature, ftClassRefs, mirror, ftCode(), ftWeaponVariant(), TestFiveToolsWeaponVariant(), downloadBook() (+4 more)

### Community 63 - "CompendiumView"
Cohesion: 0.13
Nodes (16): ListHomebrewByOwnerRow, ListHomebrewLinksRow, ListHomebrewRow, renderFragment(), TestCompendiumBrowseHasShell(), TestCompendiumSummary(), TestHrefKeepsPicksOfSelectedKinds(), CompendiumBrowse() (+8 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "github.com/gin-gonic/gin.Context"
Cohesion: 0.03
Nodes (13): Entity, NewCharacterFile(), uniqueName(), CollectHeld(), downloadNames(), entityTopics(), securityHeaders(), coinCommand() (+5 more)

### Community 66 - "ImportView"
Cohesion: 0.10
Nodes (33): Content(), DisableTrigger(), state(), Tooltip(), Trigger(), importCategories(), categoryRow(), columnOverview() (+25 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "Command"
Cohesion: 0.06
Nodes (53): Amount, CondOpKind, Effects, userText, parseFeature(), parseProf(), parseProfSet(), parseSet() (+45 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - "DownloadOpen5e"
Cohesion: 0.12
Nodes (24): fetchJSON(), replaceDir(), TestFiveToolsBooks(), TestMirrorGetMissingFile(), DownloadOpen5e(), open5eFiles(), serveOpen5e(), TestDownloadOpen5e() (+16 more)

### Community 73 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 74 - "normalize_test.go"
Cohesion: 0.25
Nodes (4): openBrowser(), TestUpdateHandsOverToMain(), normalize(), TestNormalize()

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
Cohesion: 0.31
Nodes (7): CompendiumRefs(), ParseWiki(), ReplaceCompendiumLinks(), TestParseWiki(), WikiLinks(), WikiLink, WikiPart

### Community 81 - "useFocus"
Cohesion: 0.43
Nodes (6): isInsideEnabledTrigger(), matchesFocusVisible(), useFocus(), onBlur(), onFocus(), resetBlockedFocus()

### Community 82 - "mark_others.js"
Cohesion: 0.52
Nodes (6): applyAttributeToOthers(), buildKeepSet(), collectOutsideElements(), correctElements(), markOthers(), unwrapHost()

### Community 83 - "Import"
Cohesion: 0.04
Nodes (85): linkTarget, migration, TestMain(), copySource(), importOnce(), newStore(), TestHomebrew(), TestImportIsIdempotent() (+77 more)

### Community 85 - "redirect.go"
Cohesion: 0.26
Nodes (5): newConnListener(), route(), SplitTLS(), connListener, peekedConn

### Community 86 - "FromContext"
Cohesion: 0.15
Nodes (8): isCleared(), TestMiddlewareIdentity(), Identity, FromContext(), browserName(), TestUserAgent(), deviceKey(), sessionKey()

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.11
Nodes (26): Websocket and live views, TestStarterSets(), isRandomID(), shapeHash(), newLiveFixture(), TestCombatHidesUnrevealedNPC(), TestLiveAffects(), TestLiveBindsMatchState() (+18 more)

### Community 96 - "fields.js"
Cohesion: 0.25
Nodes (13): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+5 more)

### Community 98 - "live.js"
Cohesion: 0.33
Nodes (4): bindings(), reload(), roots(), within()

### Community 100 - ".entityLook"
Cohesion: 0.29
Nodes (3): SetEntityCurrentImageParams, ToggleEntityImageRevealedParams, UnlinkEntityImageParams

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.06
Nodes (51): eventually(), testEnv, phoneGet(), phoneUpload(), TestAtHomeNoteRules(), TestBringBack(), TestHandoffExpiresAndReplaces(), TestHandoffNoNetwork() (+43 more)

### Community 103 - "storeSource"
Cohesion: 0.27
Nodes (8): HomebrewOwner, Source, TestStoreSourceRollsBackOnAfterSave(), SaveHomebrew(), SeedHabitats(), storeSource(), upsert(), pageSource()

### Community 104 - "cert.go"
Cohesion: 0.15
Nodes (4): generate(), serveSplit(), TestSplitTLS(), TestSplitTLSSilentConn()

### Community 105 - ".importCharacter"
Cohesion: 0.13
Nodes (8): firstLine(), folderName(), mdLinkText(), reportNames(), saveScreenshot(), slugify(), TestFolderName(), unreadReport

### Community 106 - "Slugify"
Cohesion: 0.07
Nodes (52): internal/compendium, Cantrips(), firstTable(), LevelSpells(), OptionPrerequisite(), Options(), SkillChoice(), TestOptions() (+44 more)

### Community 107 - "ftBook"
Cohesion: 0.17
Nodes (19): ftBook, each(), ftBaseKey(), ftCastingTime(), ftParts(), ftPrerequisite(), TestStripTagsTokens(), crProficiency() (+11 more)

### Community 108 - "Book"
Cohesion: 0.10
Nodes (27): rawBook, bookGroup(), fetchBooks(), FiveTools2024Set(), FiveToolsBooks(), Book, ImportedFiveTools(), normalizeBooks() (+19 more)

### Community 111 - "time.Time"
Cohesion: 0.05
Nodes (29): LevelUp, ListHomeStartersRow, mdCell(), oneLine(), parseConsole(), TestMarkdownCell(), sentText(), TestSentText() (+21 more)

### Community 112 - "Input"
Cohesion: 0.04
Nodes (96): ImageCategory, ListBacklinksRow, Coins, Combobox(), Content(), Item(), List(), Description() (+88 more)

### Community 113 - "Client"
Cohesion: 0.05
Nodes (48): heldTopics, ClientInfo, countingHandler, event, fakeHandler, goneDevice, Handler, message (+40 more)

### Community 114 - ".reports"
Cohesion: 0.22
Nodes (16): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+8 more)

### Community 115 - "notes.js"
Cohesion: 0.10
Nodes (8): ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, json(), links(), randomID(), sync()

### Community 116 - "errBodyWriter"
Cohesion: 0.43
Nodes (3): errorText(), TestErrorText(), errBodyWriter

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - "NewUserError"
Cohesion: 0.05
Nodes (42): Defense, SpellData, Character, Defenses, IsConditionSlug(), ParseDefenses(), EndsConcentration(), TestEndsConcentration() (+34 more)

### Community 119 - "Values Go and JS share"
Cohesion: 0.12
Nodes (16): Gotchas, internal/web, Values Go and JS share, TestEffectFields(), TestEffectNoteMaxMatchesTag(), TestAssetCache(), TestPagesRender(), TestNoRouteLiterals() (+8 more)

### Community 123 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 124 - "toast_templ.go"
Cohesion: 0.17
Nodes (8): Toast(), Toaster(), toastIcon(), toastListItem(), Toast(), Props, ToasterProps, Type

### Community 125 - "applyNotes"
Cohesion: 0.21
Nodes (16): HomeIDMaps, createHomeCharacter(), homeName(), importLooks(), importNotes(), newHomeIDMaps(), fromHomeMentions(), homeMentions() (+8 more)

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

### Community 135 - "TakeHomeFile"
Cohesion: 0.08
Nodes (25): GetNewCharacterByTokenRow, CharacterFile, TakeHomeFile, TakeHomeSource, readLimited(), Userf(), parseCharacterFile(), checkFileContent() (+17 more)

### Community 136 - "writer"
Cohesion: 0.27
Nodes (9): Links, pmMark, pmNode, writer, TestMarkdown(), applyMarks(), escape(), Markdown() (+1 more)

### Community 139 - "tabs_templ.go"
Cohesion: 0.12
Nodes (33): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+25 more)

### Community 140 - ".Entry"
Cohesion: 0.09
Nodes (27): MonsterAction, addEntry(), setStat(), MonsterData, ValidKind(), TestTokensReadAsLabels(), HomebrewInput, HomebrewInputFor() (+19 more)

### Community 141 - "popover_templ.go"
Cohesion: 0.10
Nodes (31): Content(), Description(), Header(), Popover(), state(), Title(), Trigger(), triggerID() (+23 more)

### Community 143 - "run.sh"
Cohesion: 0.56
Nodes (8): alive(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged(), unlock()

### Community 145 - "run"
Cohesion: 0.19
Nodes (13): TestLoopbackHostOnly(), Config, lookupFunc, describe(), fromLookup(), Load(), newValidator(), Player() (+5 more)

### Community 148 - "main"
Cohesion: 0.15
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 150 - "Merge"
Cohesion: 0.16
Nodes (18): sheetMap, finish(), GroupDiff, GroupKeys(), GroupLabel(), Merge(), signature(), TakeBuild() (+10 more)

### Community 157 - "writeBook"
Cohesion: 0.29
Nodes (5): saveSettings(), TestSettingsFile(), TestStartUpBrokenSettings(), TestStartUpRedownloads(), writeBook()

### Community 175 - "DecodeData"
Cohesion: 0.11
Nodes (17): DecodeData(), Character, applyHomebrew(), homebrewSpellClass(), checkSkillPick(), classSkillPick(), postedSkills(), isChoice() (+9 more)

### Community 176 - "ftDuration"
Cohesion: 0.67
Nodes (4): ftDistance, ftAmount(), ftDuration(), ftRange()

### Community 177 - "Pending"
Cohesion: 0.16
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

### Community 184 - "LinkTarget"
Cohesion: 0.20
Nodes (10): LinkTarget, saveFieldLinks(), linkTarget(), docLinks(), TestDocLinks(), badStep(), hasUnsafeHref(), unsafeHref() (+2 more)

### Community 185 - "Redirect"
Cohesion: 0.11
Nodes (5): Redirect(), cloneHomeCampaign(), homebrewTabURL(), nextStep(), wizardPath()

### Community 187 - ".deleteUnused"
Cohesion: 0.21
Nodes (6): ListAttachmentFilesRow, attachmentRefs(), fresh(), inCampaign(), TestAttachmentRefs(), FileUse

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 189 - "CompendiumPath"
Cohesion: 0.04
Nodes (79): ListEntryCopiesRow, ListMonstersByNameRow, SearchCompendiumRow, Habitat, Cell(), CompendiumPath(), ctxCampaign(), EntryHref() (+71 more)

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 192 - "csvImports"
Cohesion: 0.08
Nodes (30): buildReview(), categoryKey(), cell(), columnOverview(), csvSource(), guessMapping(), headerScore(), httpHost() (+22 more)

### Community 193 - "ftRec"
Cohesion: 0.24
Nodes (10): ftRec, ftCopyTargets(), ftDecode(), ftRecords(), TestFiveToolsCopy(), ftMod(), ftName(), ftReplaceText() (+2 more)

### Community 194 - "dev:generate"
Cohesion: 0.29
Nodes (7): cmd, if, cmds, generates, internal, sources, dev:generate

### Community 195 - "lint"
Cohesion: 0.50
Nodes (4): cmds, desc, silent, lint

### Community 197 - "NoteKind"
Cohesion: 0.09
Nodes (14): Note, NoteKind, fileBlock(), tblBlock(), TestNotesGroupShowsCounts(), TestPlanNotes(), TestPlanNotesNewCharacter(), note (+6 more)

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

### Community 211 - "BuilderExtra"
Cohesion: 0.13
Nodes (15): EquipmentItem, CoreTraits(), EquipmentOptions(), EquipmentOption, TestEquipmentOptions(), TestFiveToolsClasses(), builderVariant(), compendiumWeapon() (+7 more)

### Community 212 - "SourceIssue"
Cohesion: 0.36
Nodes (7): pinnedRefs(), sourceIssue(), featKey(), pinFeat(), SourceCopy, SourceIssue, sheetRef

### Community 213 - "names"
Cohesion: 0.33
Nodes (6): ftRaceAbility(), SwitchFeature, SwitchPlan, names(), TestPlanSourceSwitch(), SourcePreviewView

### Community 214 - ".homeFileAccept"
Cohesion: 0.10
Nodes (17): allowSource(), formField(), applyExtras(), applyRenames(), mapsOf(), claimMadeAtHome(), noteTopics(), replaceLevelUps() (+9 more)

### Community 217 - ".coreTraits"
Cohesion: 0.33
Nodes (5): ftProfTexts(), ftSkillNames(), TestFiveToolsCoreTraitsShapes(), withCoreTraits(), ArmorKindNamed()

### Community 218 - "Campaign"
Cohesion: 0.12
Nodes (9): Campaign, lanHostname(), shortHost(), userAgentSummary(), joinPath(), TestShortHost(), visitorOnly(), JoinQRSrc() (+1 more)

### Community 224 - "ParseSheet"
Cohesion: 0.09
Nodes (41): Completions(), TestCompletions(), ParseSheet(), TestLevelUpEpicBoon(), TestLevelUpFeatRaisesCon(), TestLevelUpFeats(), TestLevelUpFeatWithoutASI(), TestLevelUpGoneSubclass() (+33 more)

### Community 226 - "takehome.go"
Cohesion: 0.12
Nodes (25): HomeManifest, TakeHomeBaseCharacter, TakeHomeCampaign, TakeHomeFallback, TakeHomeLevelUp, TakeHomeManifest, DropMissing(), Kind (+17 more)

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
Cohesion: 0.17
Nodes (12): hrefQuery(), TestFacetGroupsClear(), TestFacetGroupsNoClearWhenNothingPicked(), TestFacetOptsKeepStalePick(), TestKindOptionsAll(), TestPicked(), facetOptions(), kindSet() (+4 more)

### Community 243 - "GetImageRow"
Cohesion: 0.11
Nodes (10): GetImageRow, ImageVersion(), formIntQuery(), ensureCategory(), imageItem(), imageSource(), nullString(), TestImageEditorKeepsOtherChanges() (+2 more)

### Community 244 - ".facetOpts"
Cohesion: 0.20
Nodes (13): facetCond, FacetMatch, Facet, CountFacetValuesRow, testFacet(), TestFacetDomainsHaveColors(), TestFacetOptions(), TestFacetTallyWords() (+5 more)

### Community 251 - ".combatantHP"
Cohesion: 0.31
Nodes (5): Combatant, combatantRow(), FormInt(), hpCommand(), damageArgs()

### Community 253 - "cert_test.go"
Cohesion: 0.29
Nodes (9): Fingerprint(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname(), TestKeyFileIsPrivate(), TestLoadOrCreateCert() (+1 more)

### Community 263 - ".fiveToolsRemove"
Cohesion: 0.31
Nodes (4): RemoveSourceDir(), TestRemoveSourceDir(), sourceInUseMsg(), sourceUsers()

### Community 266 - "run"
Cohesion: 0.29
Nodes (7): main(), parseFlags(), run(), TestParseFlags(), bookFolder(), CleanDownloads(), TestCleanDownloads()

### Community 269 - "net.IP"
Cohesion: 0.52
Nodes (5): LANAddresses(), PreferDefaultRoute(), preferFirst(), TestPreferFirst(), handoffIPs()

### Community 271 - "Campaign"
Cohesion: 0.33
Nodes (4): Campaign(), CharacterFileName(), fileSlug(), TestCampaignSkipsMissingAttachment()

### Community 276 - "ImportProgress"
Cohesion: 0.21
Nodes (9): sourceFormat, formatOf(), Report, ImportProgress(), importSource(), readSource(), ImportSummary(), fiveToolsKey() (+1 more)

### Community 279 - ".renderCompendium"
Cohesion: 0.24
Nodes (5): CountCompendiumRow, browsePageSize(), TestBrowsePageSize(), CompendiumURL(), CopyKey()

## Knowledge Gaps
- **46 isolated node(s):** `npx`, `@playwright/mcp`, `DATA_DIR`, `gm-session-manager`, `testEnv` (+41 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 617 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **76 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Path()` connect `Path` to `compendium_templ.go`, `dialog_templ.go`, `SheetView`, `TakeHomeFile`, `writer`, `Who`, `database/sql.NullInt64`, `tabs_templ.go`, `Condition`, `popover_templ.go`, `Campaign`, `perm.go`, `github.com/a-h/templ.Attributes`, `Queries`, `CombatantView`, `TestBringBackAccept`, `nullID`, `net/http/httptest.ResponseRecorder`, `github.com/a-h/templ.Component`, `applyNotes`, `viewerCampaign`, `CampaignSources`, `alert_templ.go`, `newTestEnv`, `testing.T`, `Redirect`, `Session`, `.deleteUnused`, `WizardView`, `CompendiumPath`, `entityForm`, `csvImports`, `github.com/gin-gonic/gin.Context`, `ImportView`, `DownloadOpen5e`, `BuilderPickItems`, `ParseWiki`, `Import`, `Player`, `Campaign`, `ParseSheet`, `newPlayerEnv`, `.importCharacter`, `Input`, `Client`, `.reports`, `GetImageRow`, `NewUserError`, `Values Go and JS share`, `applyNotes`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _46 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.14492785793562707 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `Values Go and JS share` to `Command`, `Path`, `notes.js`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **Should `CountEntriesBySourceRow` be split into smaller, more focused modules?**
  _Cohesion score 0.07657657657657657 - nodes in this community are weakly interconnected._
- **Why does `routePath()` connect `notes.js` to `notes.js`, `BlockEditor`, `Values Go and JS share`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._