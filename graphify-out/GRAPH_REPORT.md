# Graph Report - gm-session-manager  (2026-12-09)

## Corpus Check
- 464 files · ~804,805 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 68 file(s) not represented in the graph (top: .templ 54, (none) 4, .css 4)

## Summary
- 6028 nodes · 31482 edges · 212 communities (148 shown, 64 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 2250 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `9b91645f`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- combobox_templ.go
- context.Context
- takehome.go
- createProvider
- dialog_templ.go
- SheetView
- combobox.js
- database/sql.NullInt64
- github.com/a-h/templ.Component
- encoding/json.RawMessage
- select.js
- Encounter
- Sheet
- NewUserError
- floating_ui_dom.js
- Viewer
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- CompendiumView
- EntityView
- notes.js
- CustomMod
- popover.js
- github.com/a-h/templ.Attributes
- Project Rules (CLAUDE.md, README)
- CompendiumEntry
- CombatantView
- TestBringBackAccept
- app.js
- tabbable.js
- useDismiss
- nullID
- seeder
- command.js
- dialog.js
- planSwitch
- ParseAidedd
- tooltip.js
- handoff
- writer
- planExtras
- cert_test.go
- composite.js
- viewerCtx
- CoreTraits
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
- run
- WizardView
- radiogroup.js
- .q
- mirror
- booksUsed
- sqlc Config
- github.com/gin-gonic/gin.Context
- SourceIssue
- Claude Settings
- Command
- use_transition_status.js
- playwright
- .features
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
- storeSource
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
- Entity
- mounted
- newPlayerEnv
- Store
- cert.go
- report
- Slugify
- ftBook
- Book
- BlockEditor
- time.Time
- FormSelect
- Client
- .reports
- notes.js
- buildReview
- vars
- Defenses
- sourceUsers
- looseString
- assetETags
- buildMigratedDB
- task
- Before/after pairs
- env
- jsconfig.json
- open5e.go
- ASIError
- TakeHomeFile
- DownloadFiveTools
- IMPORT_LINK_ROW
- IMPORT_LINK_FIELD
- tooltip_templ.go
- .Entry
- .deleteUnused
- sourceUsedError
- run.sh
- MAX_SUB_BLOCKS
- run
- .facetOpts
- main
- net.IP
- shared.d.ts
- CMD_FIELD
- CONSOLE_LEVELS
- CONSOLE_MSG
- CONSOLE_PAGE
- CONSOLE_SIZE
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
- Browser check
- dev:changed
- release.sh
- Queries
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- IMPORT_CAT_SOURCE
- dev:build
- Button
- build.sh
- before
- errBodyWriter
- dev:generate
- lint
- experiments
- use_collapsible_panel.js
- tasks
- lint.sh
- Merge
- run:before
- collapsible.js
- IMPORT_CAT_TARGET
- dev:migrations
- run
- run:test-player
- db/CLAUDE.md
- IMPORT_STATUS_SHARED
- IMPORT_NOT_SAVED
- prepare
- run:player
- run:test
- setup
- setup.sh
- start.sh
- core/CLAUDE.md

## God Nodes (most connected - your core abstractions)
1. `Path()` - 360 edges
2. `newTestEnv()` - 217 edges
3. `Button()` - 149 edges
4. `Sheet` - 142 edges
5. `CN()` - 121 edges
6. `SheetView` - 103 edges
7. `NullID()` - 100 edges
8. `Queries` - 98 edges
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

## Communities (212 total, 64 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.14
Nodes (62): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+54 more)

### Community 1 - "combobox_templ.go"
Cohesion: 0.06
Nodes (64): Align, ChipProps, ChipsInputProps, ChipsProps, ContentProps, ctxKey, ctxState, EmptyProps (+56 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (123): keepAwake(), sourceFormat, formatOf(), Report, ImportProgress(), importSource(), readSource(), sortedKeys() (+115 more)

### Community 3 - "takehome.go"
Cohesion: 0.07
Nodes (52): HomeManifest, TakeHomeBaseCharacter, TakeHomeCampaign, TakeHomeFallback, TakeHomeLevelUp, TakeHomeManifest, Campaign(), CharacterFileName() (+44 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "dialog_templ.go"
Cohesion: 0.08
Nodes (60): ContentProps, ctxKey, ctxState, DescriptionProps, FooterProps, HeaderProps, OverlayProps, PortalProps (+52 more)

### Community 6 - "SheetView"
Cohesion: 0.05
Nodes (100): Signed(), Look, Variant, Action(), Card(), Content(), Description(), Header() (+92 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "database/sql.NullInt64"
Cohesion: 0.02
Nodes (67): ListHomebrewByOwnerRow, ListHomebrewRow, GetImageRow, ListImagesRow, Attachment, Condition, CreateConditionParams, ListHomeCharactersRow (+59 more)

### Community 9 - "github.com/a-h/templ.Component"
Cohesion: 0.06
Nodes (68): Scripts(), Spinner(), Toast(), Toaster(), toastIcon(), toastListItem(), campaignLink(), deviceRow() (+60 more)

### Community 10 - "encoding/json.RawMessage"
Cohesion: 0.08
Nodes (40): ftClass, ftEntry, ftFeat, ftItem, ftModOp, ftMonster, ftNamed, ftRace (+32 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "Encounter"
Cohesion: 0.07
Nodes (20): Combatant, Encounter, EncounterStatus, combatantRow(), uniqueName(), NoteHeld(), FormInt(), concentrationIDs() (+12 more)

### Community 13 - "Sheet"
Cohesion: 0.04
Nodes (37): Part, Skill, findItem(), parseArmor(), parseItem(), TestCustomMods(), TestModifier(), TestResistances() (+29 more)

### Community 14 - "NewUserError"
Cohesion: 0.06
Nodes (35): ListSubclassesOfRow, FreeCast(), SwapFeatSpell(), ClassFeature, LevelUpPlan, Spell, UserError, NewUserError() (+27 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "Viewer"
Cohesion: 0.03
Nodes (81): ListCharacterNamesRow, GetBlockRow, ListCombatantsRow, Visibility, internal/perm, Entity, Fields, NewLook() (+73 more)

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
Cohesion: 0.04
Nodes (65): CountCompendiumRow, SearchCompendiumRow, Campaign, browsePageSize(), compendiumBack(), compendiumPath(), pathCampaign(), viewerCampaign() (+57 more)

### Community 21 - "EntityView"
Cohesion: 0.20
Nodes (14): ListEntityFieldBacklinksRow, ListBacklinksRow, attrString(), generateSVG(), getIconContent(), Props, Icon(), EntityDetail() (+6 more)

### Community 22 - "notes.js"
Cohesion: 0.11
Nodes (24): nodeActions(), openWeb(), closeMenu(), imagesIn(), imageSrc(), isGM(), isImage(), KEEP_IMAGES (+16 more)

### Community 23 - "CustomMod"
Cohesion: 0.07
Nodes (30): FeatureEffects, SpellData, findMod(), newMod(), parseFeatureSet(), parseMod(), parseUses(), AddFeat() (+22 more)

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (199): Props, Props, Size, ActionProps, ContentProps, DescriptionProps, FooterProps, HeaderProps (+191 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "CompendiumEntry"
Cohesion: 0.06
Nodes (38): Decode(), CompendiumEntry, TestSlotMaxima(), ClassInfo, ClassLevel, CasterLevel(), SlotMaxima(), SourceRef (+30 more)

### Community 28 - "CombatantView"
Cohesion: 0.06
Nodes (58): Props, Variant, Badge(), badgeClasses(), Description(), Header(), state(), Title() (+50 more)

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

### Community 33 - "nullID"
Cohesion: 0.07
Nodes (48): DeathSaves, TestCombatantNamesFollowSource(), TestEncounterTransitions(), TestMonsterPortrait(), NullID(), deathFix(), effectFix, TestDeathClearsConditions() (+40 more)

### Community 34 - "seeder"
Cohesion: 0.31
Nodes (6): heroInitiative(), lastID(), refusal(), npc, seeder, seedError

### Community 35 - "command.js"
Cohesion: 0.18
Nodes (24): activateItem(), commandScore(), commandScoreInner(), filterItems(), findNextSibling(), findPreviousSibling(), formatInput(), getSelectedItem() (+16 more)

### Community 36 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 37 - "planSwitch"
Cohesion: 0.13
Nodes (12): featureSwitch, ftRaceAbility(), featureNames(), SubclassRef, SwitchFeature, SwitchPlan, PlanSourceSwitch(), planSwitch() (+4 more)

### Community 38 - "ParseAidedd"
Cohesion: 0.20
Nodes (19): abilityMod(), ParseAidedd(), statLabel(), textLines(), firstInt(), TestParseAidedd(), ParsePlainPage(), attr() (+11 more)

### Community 39 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 40 - "handoff"
Cohesion: 0.23
Nodes (3): closeServers(), removeFile(), handoff

### Community 41 - "writer"
Cohesion: 0.31
Nodes (8): Links, pmMark, pmNode, writer, applyMarks(), escape(), Markdown(), plain()

### Community 42 - "planExtras"
Cohesion: 0.04
Nodes (51): ListCharacterImagesRow, Note, NoteBlock, NoteKind, TakeHomeBlock, TakeHomeBlockFile, TakeHomeEntry, TakeHomeNote (+43 more)

### Community 43 - "cert_test.go"
Cohesion: 0.29
Nodes (9): Fingerprint(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname(), TestKeyFileIsPrivate(), TestLoadOrCreateCert() (+1 more)

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.07
Nodes (21): heldTopics, countingHandler, event, fakeHandler, Handler, patchMessage, stateHandler, viewPatch (+13 more)

### Community 46 - "CoreTraits"
Cohesion: 0.18
Nodes (8): ItemData, ArmorEffect(), WornArmor, compendiumWeapon(), TestCompendiumWeapon(), applyEquipment(), armorDetail(), gear

### Community 47 - "vendorjs/main.go"
Cohesion: 0.11
Nodes (30): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+22 more)

### Community 48 - "alert_templ.go"
Cohesion: 0.09
Nodes (22): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+14 more)

### Community 49 - "newTestEnv"
Cohesion: 0.02
Nodes (169): TestRealSource(), Import(), UpsertCompendiumEntryParams, TestUpgradeSheet(), ParseSheet(), TestMarkdown(), ImageVersion(), Path() (+161 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (130): TestUpdateHandsOverToMain(), TestNamesMatchGo(), TestDecode(), feature(), TestPageClientRedirect(), TestArmorTrainingGrantsAndRemoval(), TestArmorUntrained(), TestCatchUpArmorTraining() (+122 more)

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
Cohesion: 0.07
Nodes (22): LevelUpChoice, armorGrants(), armorKinds(), armorOnly(), armorSourceKey(), ArmorTrainingText(), ParseArmorTraining(), TestArmorGrants() (+14 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - "run"
Cohesion: 0.04
Nodes (62): fixture, tokens, loopbackHostOnly(), main(), run(), TestLoopbackHostOnly(), main(), run() (+54 more)

### Community 59 - "WizardView"
Cohesion: 0.08
Nodes (45): Footer(), initialValue(), Item(), RadioGroup(), state(), DirectionAttributes(), homeFileGroup(), homeFileSource() (+37 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - ".q"
Cohesion: 0.09
Nodes (28): TestSourceDeleteMany(), testEnv, mustJSON(), pendingSecret(), TestBlockDocGone(), TestClaimNeedsApproval(), TestCollabConflict(), TestCommandBuilder() (+20 more)

### Community 62 - "mirror"
Cohesion: 0.18
Nodes (14): bookWriter, mirror, downloadBook(), filterDoc(), replaceDir(), DownloadOpen5e(), open5eFiles(), serveOpen5e() (+6 more)

### Community 63 - "booksUsed"
Cohesion: 0.25
Nodes (4): Pin, booksUsed(), TestBooksUsed(), BookUse

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "github.com/gin-gonic/gin.Context"
Cohesion: 0.02
Nodes (39): Identity, FromContext(), Handlers, CollectHeld(), Who, IsHTMX(), Redirect(), downloadNames() (+31 more)

### Community 66 - "SourceIssue"
Cohesion: 0.36
Nodes (7): pinnedRefs(), sourceIssue(), featKey(), pinFeat(), SourceCopy, SourceIssue, sheetRef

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

### Community 71 - ".features"
Cohesion: 0.13
Nodes (14): ArmorData, ftClassFeature, ftClassRefs, o5eArmor, ftArmor(), ftCode(), ftItemData(), ftPrerequisite() (+6 more)

### Community 73 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 74 - "normalize_test.go"
Cohesion: 0.33
Nodes (3): openBrowser(), normalize(), TestNormalize()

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

### Community 83 - "storeSource"
Cohesion: 0.13
Nodes (14): Site, Source, TestStoreSourceRollsBackOnAfterSave(), fiveToolsPage(), storeSource(), upsert(), FetchPage(), Page (+6 more)

### Community 85 - "redirect.go"
Cohesion: 0.26
Nodes (5): newConnListener(), route(), SplitTLS(), connListener, peekedConn

### Community 86 - "github.com/gin-gonic/gin.HandlerFunc"
Cohesion: 0.15
Nodes (5): IsLoopback(), TestIsLoopback(), RequireAdmin(), sameOriginOnly(), useValidateTag()

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.07
Nodes (40): Player(), TestCanAddSources(), TestCanRemoveCondition(), BenchmarkCompendiumFacets(), BenchmarkCompendiumList(), BenchmarkEncounterState(), BenchmarkImportReview(), BenchmarkSheetState() (+32 more)

### Community 96 - "fields.js"
Cohesion: 0.25
Nodes (13): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+5 more)

### Community 98 - "live.js"
Cohesion: 0.33
Nodes (4): bindings(), reload(), roots(), within()

### Community 100 - "Entity"
Cohesion: 0.16
Nodes (7): Entity, EntityKind, entityTopics(), CreateEntityParams, SetEntityCurrentImageParams, ToggleEntityImageRevealedParams, UnlinkEntityImageParams

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.07
Nodes (48): eventually(), testEnv, phoneGet(), phoneUpload(), TestAtHomeNoteRules(), TestBringBack(), TestHandoffExpiresAndReplaces(), TestHandoffNoNetwork() (+40 more)

### Community 103 - "Store"
Cohesion: 0.08
Nodes (38): copySource(), importOnce(), newStore(), TestHomebrew(), TestImportIsIdempotent(), TestImportRefusesHomebrewKey(), TestMonsterImageBinding(), TestNormalizedShapes() (+30 more)

### Community 104 - "cert.go"
Cohesion: 0.15
Nodes (4): generate(), serveSplit(), TestSplitTLS(), TestSplitTLSSilentConn()

### Community 105 - "report"
Cohesion: 0.09
Nodes (16): firstLine(), folderName(), mdCell(), mdLinkText(), oneLine(), parseConsole(), reportNames(), saveScreenshot() (+8 more)

### Community 106 - "Slugify"
Cohesion: 0.07
Nodes (51): internal/compendium, Cantrips(), firstTable(), LevelSpells(), OptionPrerequisite(), Options(), TestOptions(), NameDesc (+43 more)

### Community 107 - "ftBook"
Cohesion: 0.10
Nodes (30): ftBook, ftCopyRef, ftDistance, ftRec, each(), ftAmount(), ftCastingTime(), ftCopyTargets() (+22 more)

### Community 108 - "Book"
Cohesion: 0.10
Nodes (27): rawBook, bookGroup(), fetchBooks(), fetchJSON(), FiveTools2024Set(), FiveToolsBooks(), Book, ImportedFiveTools() (+19 more)

### Community 111 - "time.Time"
Cohesion: 0.04
Nodes (32): LevelUp, ListHomeStartersRow, App, Deps, reviewForm(), importFiles(), TestCSVImportsEvictDeletesFiles(), TestCSVImportsPersist() (+24 more)

### Community 112 - "FormSelect"
Cohesion: 0.05
Nodes (70): ImageCategory, Description(), Field(), Group(), Label(), Textarea(), FormSelect(), hpSetField() (+62 more)

### Community 113 - "Client"
Cohesion: 0.07
Nodes (35): ClientInfo, goneDevice, message, PendingState, dnd5eFeatures(), TestFiveToolsClassLevelUp(), Client, Hub (+27 more)

### Community 114 - ".reports"
Cohesion: 0.22
Nodes (16): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+8 more)

### Community 115 - "notes.js"
Cohesion: 0.10
Nodes (8): ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, json(), links(), randomID(), sync()

### Community 116 - "buildReview"
Cohesion: 0.10
Nodes (26): buildReview(), categoryKey(), cell(), columnOverview(), guessMapping(), headerScore(), httpHost(), importCategories() (+18 more)

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - "Defenses"
Cohesion: 0.33
Nodes (6): Defense, Defenses, ParseDefenses(), combatantDefenses(), damageChoice(), petrified()

### Community 119 - "sourceUsers"
Cohesion: 0.38
Nodes (4): RemoveSourceDir(), TestRemoveSourceDir(), sourceInUseMsg(), sourceUsers()

### Community 123 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 125 - "buildMigratedDB"
Cohesion: 0.50
Nodes (3): TestMain(), buildMigratedDB(), TestMain()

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
Cohesion: 0.06
Nodes (34): CharacterFile, TakeHomeFile, TakeHomeSource, readLimited(), Userf(), parseCharacterFile(), checkFileContent(), fileSheets() (+26 more)

### Community 136 - "DownloadFiveTools"
Cohesion: 0.12
Nodes (24): FiveToolsImages(), parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets(), TestFiveToolsEdition(), TestFiveToolsMagicVariants(), TestParseFiveToolsBook() (+16 more)

### Community 139 - "tooltip_templ.go"
Cohesion: 0.09
Nodes (36): Content(), DisableTrigger(), state(), Tooltip(), Trigger(), campaignSourceRow(), CampaignSources(), CampaignSourcesLive() (+28 more)

### Community 140 - ".Entry"
Cohesion: 0.08
Nodes (31): HomebrewOwner, MonsterAction, addEntry(), setStat(), MonsterData, ValidKind(), TestTokensReadAsLabels(), TestFiveToolsCoreTraitsShapes() (+23 more)

### Community 141 - ".deleteUnused"
Cohesion: 0.23
Nodes (5): ListAttachmentFilesRow, attachmentRefs(), fresh(), inCampaign(), FileUse

### Community 143 - "run.sh"
Cohesion: 0.56
Nodes (8): alive(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged(), unlock()

### Community 145 - "run"
Cohesion: 0.18
Nodes (14): parseFlags(), TestParseFlags(), Config, lookupFunc, describe(), fromLookup(), Load(), newValidator() (+6 more)

### Community 147 - ".facetOpts"
Cohesion: 0.11
Nodes (24): facetCond, FacetMatch, Facet, KindFacets(), CountFacetValuesRow, TestCatchUpResistances(), testFacet(), TestFacetDomainsHaveColors() (+16 more)

### Community 148 - "main"
Cohesion: 0.15
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 150 - "net.IP"
Cohesion: 0.52
Nodes (5): LANAddresses(), PreferDefaultRoute(), preferFirst(), TestPreferFirst(), handoffIPs()

### Community 175 - "DecodeData"
Cohesion: 0.09
Nodes (27): EquipmentItem, CoreTraits(), EquipmentOptions(), EquipmentOption, SkillChoice(), TestCoreTraits(), TestEquipmentOptions(), TestSkillChoice() (+19 more)

### Community 178 - "Browser check"
Cohesion: 0.33
Nodes (5): Browser check, Roles, Saved states, The test instance, You are alone

### Community 179 - "dev:changed"
Cohesion: 0.40
Nodes (5): cmds, method, sources, exclude, dev:changed

### Community 180 - "release.sh"
Cohesion: 0.83
Nodes (3): die(), newer(), release.sh script

### Community 181 - "Queries"
Cohesion: 0.06
Nodes (54): Queries, Character, GetNewCharacterByTokenRow, Character, EndsConcentration(), TestEndsConcentration(), LinkTarget, HomeIDMaps (+46 more)

### Community 182 - "systemd-units.sh"
Cohesion: 0.83
Nodes (3): die(), render(), systemd-units.sh script

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 189 - "Button"
Cohesion: 0.04
Nodes (137): What to check, SeedHabitats(), ListEntryCopiesRow, ListMonstersByNameRow, Habitat, Field, UI conventions, Button() (+129 more)

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 192 - "errBodyWriter"
Cohesion: 0.43
Nodes (3): errorText(), TestErrorText(), errBodyWriter

### Community 194 - "dev:generate"
Cohesion: 0.29
Nodes (7): cmd, if, cmds, generates, internal, sources, dev:generate

### Community 195 - "lint"
Cohesion: 0.50
Nodes (4): cmds, desc, silent, lint

### Community 198 - "use_collapsible_panel.js"
Cohesion: 0.53
Nodes (8): close(), getAnimationType(), getDimensions(), measureWithoutLayoutStyles(), mount(), open(), setDimensions(), statusOf()

### Community 200 - "tasks"
Cohesion: 0.11
Nodes (18): cmds, cmds, desc, cmds, desc, cmds, desc, cmds (+10 more)

### Community 203 - "Merge"
Cohesion: 0.14
Nodes (22): sheetMap, finish(), GroupDiff, GroupKeys(), GroupLabel(), Merge(), signature(), TakeBuild() (+14 more)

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
- **45 isolated node(s):** `npx`, `@playwright/mcp`, `DATA_DIR`, `gm-session-manager`, `testEnv` (+40 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 607 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **64 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Path()` connect `newTestEnv` to `compendium_templ.go`, `combobox_templ.go`, `context.Context`, `takehome.go`, `dialog_templ.go`, `SheetView`, `TakeHomeFile`, `github.com/a-h/templ.Component`, `tooltip_templ.go`, `Encounter`, `.deleteUnused`, `NewUserError`, `Viewer`, `CompendiumView`, `EntityView`, `github.com/a-h/templ.Attributes`, `CombatantView`, `TestBringBackAccept`, `nullID`, `seeder`, `writer`, `alert_templ.go`, `testing.T`, `Queries`, `WizardView`, `Button`, `.q`, `github.com/gin-gonic/gin.Context`, `ParseWiki`, `Player`, `newPlayerEnv`, `Store`, `report`, `time.Time`, `FormSelect`, `.reports`?**
  _High betweenness centrality (0.047) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _45 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.14326079859508506 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `newTestEnv`, `Command`, `notes.js`?**
  _High betweenness centrality (0.020) - this node is a cross-community bridge._
- **Should `combobox_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.060764587525150904 - nodes in this community are weakly interconnected._
- **Why does `routePath()` connect `notes.js` to `testing.T`, `notes.js`, `BlockEditor`?**
  _High betweenness centrality (0.020) - this node is a cross-community bridge._