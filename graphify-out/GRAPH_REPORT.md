# Graph Report - gm-session-manager  (2026-12-10)

## Corpus Check
- 475 files · ~826,446 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 67 file(s) not represented in the graph (top: .templ 53, (none) 4, .css 4)

## Summary
- 6194 nodes · 33016 edges · 234 communities (157 shown, 77 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 2341 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `a3bff8ed`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- .effectSpell
- context.Context
- HandoffPanel
- createProvider
- Client
- SheetView
- combobox.js
- database/sql.NullInt64
- ftPrerequisite
- Button
- select.js
- NewUserError
- database/sql.NullString
- CountEntriesBySourceRow
- floating_ui_dom.js
- perm.go
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- CompendiumView
- HomeFileReview
- notes.js
- WizardView
- popover.js
- github.com/a-h/templ.Attributes
- Project Rules (CLAUDE.md, README)
- handoff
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
- CompendiumPath
- github.com/a-h/templ.Component
- Queries
- Spell
- composite.js
- viewerCtx
- encoding/json.RawMessage
- vendorjs/main.go
- connListener
- newTestEnv
- testing.T
- floating_focus_manager.js
- Release Workflow
- useListNavigation
- ParseWikidot
- shadcn-templ Config
- ParseArmorTraining
- golangci-lint Config
- DownloadFiveTools
- Session
- radiogroup.js
- NameDesc
- .reports
- Sheet
- sqlc Config
- github.com/gin-gonic/gin.Context
- report
- Claude Settings
- Command
- use_transition_status.js
- playwright
- Entity
- DecodeData
- checkbox.js
- DBTX
- switch.js
- app
- tabs.js
- portal.js
- useClick
- ParseWiki
- useFocus
- mark_others.js
- run
- Lint and Release Rules
- Note
- .addEffect
- useTypeahead
- Player
- Validator Rule
- Go Module
- fields.js
- live.js
- internal_backdrop.js
- .equipmentChoices
- mounted
- newPlayerEnv
- buildReview
- mirror
- NewClient
- State
- ftBook
- notes.js
- BlockEditor
- errBodyWriter
- Input
- run
- empty_templ.go
- Hub
- ParseEffects
- vars
- ListSharedWithRow
- compendiumSummary
- CountSharedByKindRow
- tooltip_templ.go
- net/http/httptest.ResponseRecorder
- task
- ListCompendiumByKindRow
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
- ListCompendiumBySlugsParams
- CompendiumKind
- run.sh
- MAX_SUB_BLOCKS
- ListSharedEntriesRow
- ListSharedOrderRow
- main
- Topic
- shared.d.ts
- CMD_FIELD
- CONSOLE_LEVELS
- CONSOLE_MSG
- CONSOLE_PAGE
- CONSOLE_SIZE
- DownloadOpen5e
- KEY
- MAX_STEP_BYTES
- MAX_STEPS
- MSG
- ROUTES
- SAFE_SCHEMES
- WIKILINK
- ImportProgress
- IMPORT_FILTER_ALL
- IMPORT_FILTER_CATEGORY
- IMPORT_FILTER_NONE
- IMPORT_FILTER_STATUS
- IMPORT_ROWS_FIELD
- IMPORT_STATUS_ANY
- IMPORT_STATUS_BROKEN
- IMPORT_STATUS_TICKED
- IMPORT_STATUS_UNTICKED
- popover_templ.go
- reqLog
- Running on a server (Debian, Docker)
- Browser check
- dev:changed
- release.sh
- fmt
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- Book
- pause_windows.go
- IMPORT_CAT_SOURCE
- dev:build
- capReader
- build.sh
- before
- csvImports
- serveSplit
- dev:generate
- lint
- experiments
- normalize_test.go
- use_collapsible_panel.js
- buildMigratedDB
- tasks
- HomeCopy
- lint.sh
- seed
- Attachment
- run:before
- collapsible.js
- IMPORT_CAT_TARGET
- fmt.sh
- dev:migrations
- gofiles.sh
- SearchReadableBlocksRow
- rosterCard
- CustomMod
- ListEntrySourcesBySlugsParams
- Pending
- db/CLAUDE.md
- looseString
- IMPORT_STATUS_SHARED
- KindFacets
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
2. `newTestEnv()` - 223 edges
3. `Button()` - 150 edges
4. `Sheet` - 141 edges
5. `CN()` - 122 edges
6. `NullID()` - 114 edges
7. `SheetView` - 107 edges
8. `Queries` - 102 edges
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
- `internal/compendium` --references--> `Slugify()`  [INFERRED]
  internal/compendium/CLAUDE.md → internal/compendium/entry.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Server-side visibility enforcement** — claude_server_side_visibility, claude_permissions_table, claude_note_block_visibility, claude_table_driven_tests [EXTRACTED 1.00]
- **Device identity and admin access model** — claude_session_tokens, claude_admin_rule, claude_identity_rule, claude_sessions_vs_game_sessions, readme_gm_other_device [INFERRED 0.85]
- **Command to live-view patch pipeline** — claude_commands_not_sheets, claude_minimal_ws_patches, claude_live_views, claude_ui_conventions [INFERRED 0.85]

## Communities (234 total, 77 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.14
Nodes (63): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+55 more)

### Community 1 - ".effectSpell"
Cohesion: 0.21
Nodes (5): Named, EffectFieldsURL(), EffectID(), effectQuery(), EffectTarget

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (71): keepAwake(), ListImageCharactersRow, ListImageEntitiesRow, CreateCombatantParams, AddBlockAudienceParams, AddHabitatByNameParams, AddMonsterHabitatParams, AllowCampaignSourceParams (+63 more)

### Community 3 - "HandoffPanel"
Cohesion: 0.06
Nodes (37): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+29 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "Client"
Cohesion: 0.16
Nodes (4): countingHandler, fakeHandler, message, Client

### Community 6 - "SheetView"
Cohesion: 0.05
Nodes (91): Signed(), Variant, Action(), Card(), Content(), Description(), Header(), Title() (+83 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "database/sql.NullInt64"
Cohesion: 0.02
Nodes (60): Defense, Condition, Encounter, CreateConditionParams, ListCombatantsRow, ListHomeCharactersRow, ParseDefenses(), EncounterStatus (+52 more)

### Community 9 - "ftPrerequisite"
Cohesion: 0.11
Nodes (17): ArmorData, ftClassFeature, ftClassRefs, ftItem, o5eArmor, ftArmor(), ftBonus(), ftCode() (+9 more)

### Community 10 - "Button"
Cohesion: 0.12
Nodes (48): ContentProps, ctxKey, ctxState, DescriptionProps, FooterProps, HeaderProps, OverlayProps, PortalProps (+40 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "NewUserError"
Cohesion: 0.07
Nodes (25): Character, Campaign(), CharacterFileName(), fileSlug(), NewCharacterFile(), writeFile(), NewUserError(), TestHandlerErrors() (+17 more)

### Community 13 - "database/sql.NullString"
Cohesion: 0.06
Nodes (18): GetImageRow, ImageVersion(), imageItem(), imageSource(), BindMonsterImageParams, CompendiumFt, CreateImageParams, CurrentCampaignEntityLooksRow (+10 more)

### Community 14 - "CountEntriesBySourceRow"
Cohesion: 0.09
Nodes (24): CountEntriesBySourceRow, CountSharedBySourceRow, CompendiumSource, booksUsed(), TestBooksUsed(), TestSourceOrigin(), lostDot(), sourceCountLink() (+16 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "perm.go"
Cohesion: 0.05
Nodes (62): ListCharacterNamesRow, GetBlockRow, Visibility, internal/perm, NewLook(), VisibleEntity(), VisibleLooks(), BlockVisibilities() (+54 more)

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
Cohesion: 0.10
Nodes (21): CountCompendiumRow, ListHomebrewByOwnerRow, ListHomebrewLinksRow, ListHomebrewRow, browsePageSize(), TestBrowsePageSize(), CompendiumURL(), TestHrefKeepsPicksOfSelectedKinds() (+13 more)

### Community 21 - "HomeFileReview"
Cohesion: 0.10
Nodes (31): sheetMap, finish(), GroupDiff, GroupLabel(), Merge(), signature(), TakeBuild(), takeGroup() (+23 more)

### Community 22 - "notes.js"
Cohesion: 0.15
Nodes (20): nodeActions(), closeMenu(), imagesIn(), imageSrc(), isGM(), isImage(), KeepImages, LAYOUTS (+12 more)

### Community 23 - "WizardView"
Cohesion: 0.08
Nodes (49): Props, Checkbox(), initialChecked(), Label(), initialValue(), Item(), RadioGroup(), state() (+41 more)

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (209): Props, Size, ActionProps, ContentProps, DescriptionProps, FooterProps, HeaderProps, Props (+201 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "handoff"
Cohesion: 0.23
Nodes (3): closeServers(), removeFile(), handoff

### Community 28 - "CombatantView"
Cohesion: 0.10
Nodes (37): Props, Variant, Badge(), badgeClasses(), addCombatantForm(), addCombatants(), beingBadge(), combatantChip() (+29 more)

### Community 29 - "TestBringBackAccept"
Cohesion: 0.13
Nodes (23): TakeHome, GetNewCharacterByTokenRow, testEnv, mentionDoc(), newExtrasEnv(), TestBringBackAcceptExtras(), TestBringBackAcceptFiles(), TestBringBackStaleExtras() (+15 more)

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
Cohesion: 0.04
Nodes (88): Combatant, DeathSaves, TakeHomeCondition, TakeHomePreset, combatantRow(), passTurn(), stepTurn(), TestCombatantNamesFollowSource() (+80 more)

### Community 34 - "takehome_test.go"
Cohesion: 0.17
Nodes (31): HomeManifest, TakeHomeCampaign, TakeHomeManifest, Kind, ManifestKind(), ReadTakeHome(), effectsTakeHome(), plainTakeHome() (+23 more)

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

### Community 40 - "CompendiumPath"
Cohesion: 0.04
Nodes (58): SeedHabitats(), ListEntryCopiesRow, ListMonstersByNameRow, Habitat, Empty(), Body(), Cell(), Head() (+50 more)

### Community 41 - "github.com/a-h/templ.Component"
Cohesion: 0.05
Nodes (110): What to check, UI conventions, Scripts(), Separator(), Spinner(), campaignLink(), PendingRequests(), PendingGroup (+102 more)

### Community 42 - "Queries"
Cohesion: 0.07
Nodes (42): Decode(), ItemData, Queries, CompendiumEntry, TestSlotMaxima(), ClassInfo, Character, ClassLevel (+34 more)

### Community 43 - "Spell"
Cohesion: 0.08
Nodes (22): ListSubclassesOfRow, FreeCast(), SwapFeatSpell(), LevelUpPlan, Spell, addClassSpells(), spellNeed(), TestSubclassPanels() (+14 more)

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.19
Nodes (8): CanAddSources(), NotFoundIsNil(), parseLiveKey(), WithCampaign(), liveKey, liveKind, liveView, viewerCtx

### Community 46 - "encoding/json.RawMessage"
Cohesion: 0.06
Nodes (43): ftClass, ftCopyRef, ftEntry, ftFeat, ftModOp, ftMonster, ftNamed, ftRace (+35 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.19
Nodes (20): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+12 more)

### Community 48 - "connListener"
Cohesion: 0.26
Nodes (5): newConnListener(), route(), SplitTLS(), connListener, peekedConn

### Community 49 - "newTestEnv"
Cohesion: 0.02
Nodes (175): TestRealSource(), Import(), UpsertCompendiumEntryParams, TestUpgradeSheet(), ParseSheet(), TestMarkdown(), Path(), TestPath() (+167 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (173): TestUpdateHandsOverToMain(), TestNamesMatchGo(), commitAll(), git(), newCheckout(), readFile(), requireTools(), TestUpdateTagsAndRollsBack() (+165 more)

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
Cohesion: 0.07
Nodes (35): block, ClassFeature, Site, ClassData, dnd5eFeatures(), TestFiveToolsCoreTraitsShapes(), fiveToolsPage(), withCoreTraits() (+27 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseArmorTraining"
Cohesion: 0.15
Nodes (10): ftProfTexts(), ftSkillNames(), armorGrants(), ArmorKindNamed(), armorKinds(), armorSourceKey(), ArmorTrainingText(), ParseArmorTraining() (+2 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - "DownloadFiveTools"
Cohesion: 0.15
Nodes (21): FiveToolsImages(), parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets(), TestFiveToolsEdition(), TestFiveToolsMagicVariants(), TestFiveToolsMagicWeapons() (+13 more)

### Community 59 - "Session"
Cohesion: 0.06
Nodes (30): fixture, tokens, constantTimeEqual(), credentialsMatch(), isCleared(), newFixture(), serve(), TestCredentialsMatch() (+22 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "NameDesc"
Cohesion: 0.08
Nodes (42): Cantrips(), firstTable(), LevelSpells(), OptionPrerequisite(), Options(), TestOptions(), NameDesc, TextData (+34 more)

### Community 62 - ".reports"
Cohesion: 0.22
Nodes (16): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+8 more)

### Community 63 - "Sheet"
Cohesion: 0.04
Nodes (41): Part, Skill, parseMastery(), TestCustomMods(), TestModifier(), TestResistances(), TestWeaponKind(), ArmorEffect() (+33 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "github.com/gin-gonic/gin.Context"
Cohesion: 0.02
Nodes (73): IsLoopback(), TestIsLoopback(), FromContext(), RemoveSourceDir(), TestRemoveSourceDir(), ListAttachmentFilesRow, Campaign, LinkTarget (+65 more)

### Community 66 - "report"
Cohesion: 0.08
Nodes (21): Links, pmMark, pmNode, writer, applyMarks(), escape(), Markdown(), plain() (+13 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "Command"
Cohesion: 0.06
Nodes (56): Amount, CondOpKind, Effects, userText, parseFeature(), parseProf(), parseProfSet(), parseSet() (+48 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - "Entity"
Cohesion: 0.16
Nodes (8): Entity, EntityKind, entityTopics(), linkEntityLook(), CreateEntityParams, SetEntityCurrentImageParams, ToggleEntityImageRevealedParams, UnlinkEntityImageParams

### Community 72 - "DecodeData"
Cohesion: 0.07
Nodes (28): internal/compendium, SkillChoice(), TestSkillChoice(), DecodeData(), SpellData, AbilityKeys(), AddFeat(), SkillKeys() (+20 more)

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

### Community 83 - "run"
Cohesion: 0.05
Nodes (72): main(), run(), linkTarget, migration, copySource(), importOnce(), newStore(), TestHomebrew() (+64 more)

### Community 85 - "Note"
Cohesion: 0.07
Nodes (26): Note, NoteBlock, NoteKind, TakeHomeBlock, TakeHomeBlockFile, TakeHomeNote, filesToSave(), ownerBlocks() (+18 more)

### Community 86 - ".addEffect"
Cohesion: 0.13
Nodes (16): IsConditionSlug(), EndsConcentration(), TestEndsConcentration(), removeCondition(), applyCondOps(), endConcentration(), endRest(), damageHP() (+8 more)

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.08
Nodes (35): Player(), TestCanAddSources(), TestCanRemoveCondition(), BenchmarkSheetState(), testEnv, Websocket and live views, newDisplayFixture(), TestDisplayFollowsImage() (+27 more)

### Community 96 - "fields.js"
Cohesion: 0.21
Nodes (14): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+6 more)

### Community 98 - "live.js"
Cohesion: 0.33
Nodes (4): bindings(), reload(), roots(), within()

### Community 100 - ".equipmentChoices"
Cohesion: 0.19
Nodes (10): EquipmentItem, CoreTraits(), EquipmentOptions(), EquipmentOption, TestCoreTraits(), TestEquipmentOptions(), TestFiveToolsClasses(), applyEquipment() (+2 more)

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.07
Nodes (50): TestDeleteRestoreImport(), eventually(), testEnv, phoneGet(), phoneUpload(), TestAtHomeNoteRules(), TestBringBack(), TestHandoffExpiresAndReplaces() (+42 more)

### Community 103 - "buildReview"
Cohesion: 0.13
Nodes (21): buildReview(), categoryKey(), cell(), columnOverview(), guessMapping(), headerScore(), httpHost(), isHTTPLink() (+13 more)

### Community 104 - "mirror"
Cohesion: 0.32
Nodes (5): bookWriter, mirror, downloadBook(), filterDoc(), filterSource()

### Community 105 - "NewClient"
Cohesion: 0.21
Nodes (21): New(), NewClient(), drain(), TestApprovedSurvivesDisconnect(), TestCatchUp(), TestCloseSessionAndCharacter(), TestCompendiumReachesEveryCampaign(), TestDeviceAnnouncements() (+13 more)

### Community 106 - "State"
Cohesion: 0.13
Nodes (10): patchMessage, stateHandler, viewPatch, Diff(), State, manyKeys(), TestDiff(), isRandomID() (+2 more)

### Community 107 - "ftBook"
Cohesion: 0.12
Nodes (30): ftBook, each(), ftBaseKey(), ftCastingTime(), ftCell(), ftFeatIncrease(), ftParts(), ftPrerequisite() (+22 more)

### Community 108 - "notes.js"
Cohesion: 0.08
Nodes (12): ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, json(), openWeb(), randomID(), sync() (+4 more)

### Community 109 - "BlockEditor"
Cohesion: 0.27
Nodes (3): attachedPicture(), BlockEditor, links()

### Community 111 - "errBodyWriter"
Cohesion: 0.43
Nodes (3): errorText(), TestErrorText(), errBodyWriter

### Community 112 - "Input"
Cohesion: 0.05
Nodes (74): ImageCategory, Coins, Defenses, Description(), Field(), Group(), Label(), Title() (+66 more)

### Community 113 - "run"
Cohesion: 0.11
Nodes (23): loopbackHostOnly(), main(), parseFlags(), run(), TestLoopbackHostOnly(), TestParseFlags(), Config, lookupFunc (+15 more)

### Community 114 - "empty_templ.go"
Cohesion: 0.04
Nodes (85): ContentProps, DescriptionProps, HeaderProps, MediaProps, MediaVariant, Props, TitleProps, ListEntityFieldBacklinksRow (+77 more)

### Community 115 - "Hub"
Cohesion: 0.22
Nodes (4): ClientInfo, goneDevice, Hub, isDevice()

### Community 116 - "ParseEffects"
Cohesion: 0.10
Nodes (14): LevelUpChoice, TestArmorGrants(), armorCondition(), columnInts(), ParseEffects(), parseProfs(), TestParseEffects(), TestParseProfs() (+6 more)

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 119 - "compendiumSummary"
Cohesion: 0.23
Nodes (8): hrefQuery(), TestCompendiumSummary(), TestFacetGroupsClear(), TestFacetOptsKeepStalePick(), TestKindOptionsAll(), compendiumSummary(), facetGroup, facetOption

### Community 124 - "tooltip_templ.go"
Cohesion: 0.10
Nodes (39): SearchCompendiumRow, Content(), DisableTrigger(), state(), Tooltip(), Trigger(), ConditionTip(), importRows() (+31 more)

### Community 125 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.28
Nodes (7): heroInitiative(), lastID(), refusal(), hero, npc, seeder, seedError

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
Cohesion: 0.10
Nodes (27): Entry, fixture, fixtures, ftDistance, normalizer, o5eProperty, Source, TestOpen5eHabitats() (+19 more)

### Community 135 - "Queries"
Cohesion: 0.03
Nodes (78): CharacterFile, DropMissing(), HomeIDMaps, TakeHome, TakeHomeBase, TakeHomeFile, TakeHomeSource, nonNil() (+70 more)

### Community 136 - "cert.go"
Cohesion: 0.18
Nodes (15): Fingerprint(), generate(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname(), TestKeyFileIsPrivate() (+7 more)

### Community 139 - "tabs_templ.go"
Cohesion: 0.08
Nodes (47): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+39 more)

### Community 140 - ".Entry"
Cohesion: 0.09
Nodes (29): HomebrewOwner, MonsterAction, addEntry(), setStat(), MonsterData, ValidKind(), TestTokensReadAsLabels(), HomebrewInput (+21 more)

### Community 142 - "CompendiumKind"
Cohesion: 0.08
Nodes (26): dataFor(), FacetDefs(), KindFacets(), CompendiumKind, renderFragment(), TestCompendiumBrowseHasShell(), TestCompendiumSearchSlots(), TestFacetGroupsNoClearWhenNothingPicked() (+18 more)

### Community 143 - "run.sh"
Cohesion: 0.49
Nodes (9): alive(), claim(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged() (+1 more)

### Community 148 - "main"
Cohesion: 0.14
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 150 - "Topic"
Cohesion: 0.15
Nodes (6): heldTopics, event, Handler, Topic, TopicKind, heldCollected()

### Community 157 - "DownloadOpen5e"
Cohesion: 0.21
Nodes (13): fetchJSON(), replaceDir(), TestFiveToolsBooks(), DownloadOpen5e(), open5eFiles(), serveOpen5e(), TestDownloadOpen5e(), TestDownloadOpen5eBadName() (+5 more)

### Community 165 - "ImportProgress"
Cohesion: 0.21
Nodes (8): sourceFormat, formatOf(), Report, ImportProgress(), importSource(), readSource(), ImportSummary(), TestImportSummary()

### Community 175 - "popover_templ.go"
Cohesion: 0.13
Nodes (23): Field, Description(), Header(), state(), Title(), Trigger(), triggerID(), combatCondition() (+15 more)

### Community 176 - "reqLog"
Cohesion: 0.06
Nodes (18): ListImagesRow, LevelUp, ListHomeStartersRow, sentText(), TestSentText(), App, ImportPending, BlockStep (+10 more)

### Community 177 - "Running on a server (Debian, Docker)"
Cohesion: 0.18
Nodes (10): Backups, Day to day, Feedback, Folders, Own account, Rehearse, Rollback, Running on a server (Debian, Docker) (+2 more)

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
Nodes (26): rawBook, bookGroup(), fetchBooks(), FiveTools2024Set(), FiveToolsBooks(), Book, ImportedFiveTools(), normalizeBooks() (+18 more)

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 192 - "csvImports"
Cohesion: 0.15
Nodes (12): reviewForm(), importFiles(), TestCSVImportsEvictDeletesFiles(), TestCSVImportsPersist(), TestCSVImportsSetCell(), TestTakeHomeCarriesMadeAtHomeToken(), hasBlock(), readZip() (+4 more)

### Community 193 - "serveSplit"
Cohesion: 0.50
Nodes (3): serveSplit(), TestSplitTLS(), TestSplitTLSSilentConn()

### Community 194 - "dev:generate"
Cohesion: 0.29
Nodes (7): cmd, if, cmds, generates, internal, sources, dev:generate

### Community 195 - "lint"
Cohesion: 0.50
Nodes (4): cmds, desc, silent, lint

### Community 197 - "normalize_test.go"
Cohesion: 0.33
Nodes (3): openBrowser(), normalize(), TestNormalize()

### Community 198 - "use_collapsible_panel.js"
Cohesion: 0.53
Nodes (8): close(), getAnimationType(), getDimensions(), measureWithoutLayoutStyles(), mount(), open(), setDimensions(), statusOf()

### Community 199 - "buildMigratedDB"
Cohesion: 0.50
Nodes (3): TestMain(), buildMigratedDB(), TestMain()

### Community 200 - "tasks"
Cohesion: 0.08
Nodes (24): cmds, cmds, desc, cmds, desc, cmds, internal, cmds (+16 more)

### Community 203 - "seed"
Cohesion: 0.67
Nodes (3): cmds, desc, seed

### Community 204 - "Attachment"
Cohesion: 0.10
Nodes (7): Attachment, saveSniffed(), saveSettings(), CreateAttachmentParams, displayFile, displayPick, hookReader

### Community 205 - "run:before"
Cohesion: 0.67
Nodes (3): cmds, desc, run:before

### Community 206 - "collapsible.js"
Cohesion: 0.52
Nodes (6): apply(), isTrigger(), panelFor(), setOpen(), toggle(), triggerOf()

### Community 209 - "dev:migrations"
Cohesion: 0.50
Nodes (4): cmds, method, sources, dev:migrations

### Community 212 - "rosterCard"
Cohesion: 0.31
Nodes (11): CampaignOverview(), CampaignRoster(), deviceRow(), rosterCard(), devicesWhere(), Roster, agoTime(), deviceLabel() (+3 more)

### Community 213 - "CustomMod"
Cohesion: 0.07
Nodes (30): FeatureEffects, findMod(), newMod(), parseFeatureSet(), parseMod(), parseUses(), SaveFeature(), UsesLabel() (+22 more)

### Community 216 - "Pending"
Cohesion: 0.14
Nodes (4): PendingState, randomID(), Pending, PendingKind

### Community 220 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 226 - "Character"
Cohesion: 0.05
Nodes (51): ListCharacterImagesRow, EffectPreset, EffectEnd, TakeHomeBaseLook, TakeHomeEntry, TakeHomeLook, checkFileEffects(), compactJSON() (+43 more)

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
Nodes (18): facetCond, FacetMatch, Facet, CountFacetValuesRow, testFacet(), TestFacetDomainsHaveColors(), TestFacetOptions(), TestFacetTallyWords() (+10 more)

## Knowledge Gaps
- **46 isolated node(s):** `npx`, `@playwright/mcp`, `DATA_DIR`, `gm-session-manager`, `testEnv` (+41 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 625 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **77 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Path()` connect `newTestEnv` to `compendium_templ.go`, `.effectSpell`, `HandoffPanel`, `SheetView`, `Queries`, `database/sql.NullInt64`, `Button`, `tabs_templ.go`, `NewUserError`, `perm.go`, `WizardView`, `github.com/a-h/templ.Attributes`, `CombatantView`, `TestBringBackAccept`, `NullID`, `CompendiumPath`, `github.com/a-h/templ.Component`, `Spell`, `popover_templ.go`, `testing.T`, `.reports`, `csvImports`, `github.com/gin-gonic/gin.Context`, `report`, `ParseWiki`, `run`, `rosterCard`, `Player`, `newPlayerEnv`, `Input`, `empty_templ.go`, `tooltip_templ.go`, `net/http/httptest.ResponseRecorder`?**
  _High betweenness centrality (0.055) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _46 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.14148892110167738 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `newTestEnv`, `Command`, `notes.js`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._
- **Should `context.Context` be split into smaller, more focused modules?**
  _Cohesion score 0.009512299715410705 - nodes in this community are weakly interconnected._
- **Why does `routePath()` connect `notes.js` to `testing.T`, `notes.js`, `BlockEditor`?**
  _High betweenness centrality (0.030) - this node is a cross-community bridge._