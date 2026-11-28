# Graph Report - gm-session-manager  (2026-11-28)

## Corpus Check
- 444 files · ~774,753 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 65 file(s) not represented in the graph (top: .templ 51, (none) 4, .css 4)

## Summary
- 5776 nodes · 31026 edges · 203 communities (140 shown, 63 thin omitted)
- Extraction: 90% EXTRACTED · 10% INFERRED · 0% AMBIGUOUS · INFERRED: 3061 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `c3a145b7`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- LinkTarget
- context.Context
- takehome_test.go
- createProvider
- report
- SheetView
- combobox.js
- Weapon
- Store
- encoding/json.RawMessage
- select.js
- Condition
- ParseArmorTraining
- DownloadFiveTools
- floating_ui_dom.js
- perm.go
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- Client
- CompendiumPath
- wikilink.js
- CompendiumKind
- popover.js
- github.com/a-h/templ.Attributes
- Project Rules (CLAUDE.md, README)
- popover_templ.go
- CombatantView
- TestBringBackAccept
- app.js
- tabbable.js
- useDismiss
- newEffectFix
- Topic
- command.js
- dialog.js
- handoff
- ParseWikidot
- tooltip.js
- Input
- tabs_templ.go
- WizardView
- Pending
- composite.js
- State
- Feature
- vendorjs/main.go
- HomeFileReview
- Path
- testing.T
- floating_focus_manager.js
- Release Workflow
- useListNavigation
- Sheet
- shadcn-templ Config
- ParseEffects
- golangci-lint Config
- ftRec
- github.com/a-h/templ.Component
- radiogroup.js
- .source
- Hub
- Part
- sqlc Config
- App
- parseHP
- Claude Settings
- Command
- use_transition_status.js
- playwright
- ftPrerequisite
- database/sql.NullInt64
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
- .Router
- Lint and Release Rules
- sourcesEnv
- pause_windows.go
- useTypeahead
- Player
- Validator Rule
- Go Module
- fields.js
- live.js
- internal_backdrop.js
- names
- mounted
- newPlayerEnv
- Store
- EquipmentOption
- cert.go
- NewClient
- ftBook
- Book
- BlockEditor
- planBringBack
- mirror
- config.go
- buildReview
- vars
- condMods
- ParseSheet
- looseString
- errBodyWriter
- spellCounts
- task
- Before/after pairs
- env
- jsconfig.json
- open5e.go
- testing.M
- Queries
- HandoffPanel
- .ListItemsByCategory
- .ListSpellsForClass
- .ListBlockStepsSince
- .Entry
- .ListSubracesOf
- run.sh
- capReader
- .ListImageLookAccess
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
- parseCommand
- sourceUsedError
- Browser check
- dev:changed
- release.sh
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- planSwitch
- TestPagesRender
- dev:build
- build.sh
- before
- release
- dev:generate
- lint
- experiments
- test
- tasks
- Input
- lint.sh
- WeaponKind
- run:before
- dev:migrations
- run
- run:test-player

## God Nodes (most connected - your core abstractions)
1. `App` - 463 edges
2. `Path()` - 347 edges
3. `newTestEnv()` - 204 edges
4. `Button()` - 147 edges
5. `Sheet` - 142 edges
6. `CN()` - 114 edges
7. `Queries` - 97 edges
8. `SheetView` - 83 edges
9. `IfElse()` - 68 edges
10. `ParseSheet()` - 64 edges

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

## Communities (203 total, 63 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.14
Nodes (59): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+51 more)

### Community 1 - "LinkTarget"
Cohesion: 0.24
Nodes (12): LinkTarget, docLinks(), fromHomeMentions(), homeMentions(), invert(), rewriteDocMentions(), tableMentions(), TestDocLinks() (+4 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (93): keepAwake(), HomebrewOwner, sourceFormat, TestHomebrew(), bindFiveToolsImages(), ftsQuery(), SaveHomebrew(), Search() (+85 more)

### Community 3 - "takehome_test.go"
Cohesion: 0.14
Nodes (29): readLimited(), ReadTakeHome(), plainTakeHome(), rewriteZip(), sampleBringBack(), sampleFallback(), sampleNewCharacter(), sampleStarter() (+21 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "report"
Cohesion: 0.14
Nodes (16): Links, pmMark, pmNode, writer, applyMarks(), escape(), Markdown(), plain() (+8 more)

### Community 6 - "SheetView"
Cohesion: 0.06
Nodes (107): Slot, Signed(), Button(), Variant, Action(), Card(), Content(), Description() (+99 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "Weapon"
Cohesion: 0.23
Nodes (7): findItem(), ArmorEffect(), TestGearCommands(), ensureItem(), Item, WornArmor, armorDetail()

### Community 9 - "Store"
Cohesion: 0.13
Nodes (32): copySource(), importOnce(), newStore(), TestImportIsIdempotent(), TestImportRefusesHomebrewKey(), TestMonsterImageBinding(), TestNormalizedShapes(), TestSearch() (+24 more)

### Community 10 - "encoding/json.RawMessage"
Cohesion: 0.07
Nodes (44): ftClass, ftEntry, ftFeat, ftItem, ftModOp, ftMonster, ftNamed, ftRace (+36 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "Condition"
Cohesion: 0.08
Nodes (27): Combatant, Condition, ListCombatantsRow, combatantRow(), passTurn(), rollFor(), stepTurn(), combatantKind() (+19 more)

### Community 13 - "ParseArmorTraining"
Cohesion: 0.16
Nodes (9): armorGrants(), armorKinds(), armorOnly(), armorSourceKey(), ArmorTrainingText(), ParseArmorTraining(), TestArmorTrainingTextReadsBack(), TestParseArmorTraining() (+1 more)

### Community 14 - "DownloadFiveTools"
Cohesion: 0.12
Nodes (25): habitatsFrom(), FiveToolsImages(), parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets(), TestFiveToolsEdition(), TestFiveToolsMagicVariants() (+17 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - "perm.go"
Cohesion: 0.05
Nodes (50): ListCharacterNamesRow, GetBlockRow, Visibility, internal/perm, Fields, ParseFields(), VisibleEntity(), VisibleLooks() (+42 more)

### Community 17 - "use_hover.js"
Cohesion: 0.09
Nodes (41): applySafePolygonPointerEventsMutation(), clearSafePolygonPointerEventsMutation(), createHoverInteraction(), emitClosed(), getDelay(), getRestMs(), hasIntersectingEdge(), isClickLikeOpenEvent() (+33 more)

### Community 18 - "floating_ui_core.js"
Cohesion: 0.13
Nodes (37): arrowMiddleware(), getLogicalSide(), hideMiddleware(), isRtlAt(), roundByDPR(), useAnchorPositioning(), getOffsetData(), middleware() (+29 more)

### Community 19 - "scroll_lock.js"
Cohesion: 0.11
Nodes (15): anchoredPopupScrollLock(), AnimationFrame, getViewportScroller(), hasInsetScrollbars(), isOverflowElement(), isPageScrollLocked(), preventScrollInsetScrollbars(), cleanup() (+7 more)

### Community 20 - "Client"
Cohesion: 0.16
Nodes (4): countingHandler, fakeHandler, message, Client

### Community 21 - "CompendiumPath"
Cohesion: 0.03
Nodes (120): Props, CountEntriesBySourceRow, CountHabitatsRow, CountSharedBySourceRow, ListEntryCopiesRow, ListHomebrewLinksRow, ListMonstersByNameRow, ListSharedWithRow (+112 more)

### Community 22 - "wikilink.js"
Cohesion: 0.08
Nodes (27): attachedPicture(), ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, links(), nodeActions(), openWeb() (+19 more)

### Community 23 - "CompendiumKind"
Cohesion: 0.04
Nodes (45): Site, dataFor(), DecodeData(), ValidKind(), fiveToolsPage(), SiteByKey(), CompendiumEntry, SourceRef (+37 more)

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (178): Props, Props, Size, ActionProps, ContentProps, DescriptionProps, FooterProps, HeaderProps (+170 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "popover_templ.go"
Cohesion: 0.10
Nodes (32): Entity, Look, Content(), Description(), Header(), state(), Title(), Trigger() (+24 more)

### Community 28 - "CombatantView"
Cohesion: 0.10
Nodes (38): Props, Variant, Badge(), badgeClasses(), addCombatantForm(), addCombatants(), beingBadge(), combatantChip() (+30 more)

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

### Community 33 - "newEffectFix"
Cohesion: 0.10
Nodes (38): DeathSaves, nullID(), TestCombatantNamesFollowSource(), TestEncounterTransitions(), TestMonsterPortrait(), deathFix(), effectFix, TestDeathClearsConditions() (+30 more)

### Community 34 - "Topic"
Cohesion: 0.15
Nodes (9): Entity, Topic, TopicKind, entityTopics(), heldCollected(), noteTopics(), csvImport, csvImports (+1 more)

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
Cohesion: 0.12
Nodes (26): block, ClassFeature, ClassData, dnd5eFeatures(), TestFiveToolsCoreTraitsShapes(), withCoreTraits(), cellAt(), classTable() (+18 more)

### Community 39 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 40 - "Input"
Cohesion: 0.05
Nodes (77): Coins, Defenses, Field, UI conventions, Description(), Field(), Group(), Label() (+69 more)

### Community 41 - "tabs_templ.go"
Cohesion: 0.08
Nodes (44): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+36 more)

### Community 42 - "WizardView"
Cohesion: 0.09
Nodes (52): Footer(), Combobox(), Content(), Input(), Item(), List(), state(), Label() (+44 more)

### Community 43 - "Pending"
Cohesion: 0.14
Nodes (4): PendingState, randomID(), Pending, PendingKind

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "State"
Cohesion: 0.12
Nodes (10): Handler, patchMessage, stateHandler, viewPatch, Diff(), State, manyKeys(), TestDiff() (+2 more)

### Community 46 - "Feature"
Cohesion: 0.07
Nodes (25): FeatureEffects, findMod(), newMod(), parseFeatureSet(), parseMod(), parseUses(), SaveFeature(), UsesLabel() (+17 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.11
Nodes (29): canonical(), changedPaths(), check(), checkSums(), crawl(), fetch(), fetchURL(), highestVersions() (+21 more)

### Community 48 - "HomeFileReview"
Cohesion: 0.10
Nodes (25): initialValue(), Item(), RadioGroup(), state(), campaignLink(), PendingRequests(), PendingGroup, bringBackCard() (+17 more)

### Community 49 - "Path"
Cohesion: 0.03
Nodes (121): TestMarkdown(), Path(), TestPath(), TestPathPanicsOnWrongIDCount(), activeFight(), TestConditionExpiresOnTurn(), TestDeleteActiveCombatant(), TestDeleteActiveCombatantLast() (+113 more)

### Community 50 - "testing.T"
Cohesion: 0.02
Nodes (166): TestUpdateHandsOverToMain(), TestNamesMatchGo(), normalize(), TestNormalize(), Defense, TestDecode(), EquipmentOptions(), TestCoreTraits() (+158 more)

### Community 51 - "floating_focus_manager.js"
Cohesion: 0.23
Nodes (17): addPreviouslyFocusedElement(), clearDisconnectedPreviouslyFocusedElements(), createFocusGuard(), enqueueFocus(), getEventType(), getFirstTabbableElement(), getFloatingFocusElement(), getPreviouslyFocusedElement() (+9 more)

### Community 52 - "Release Workflow"
Cohesion: 0.10
Nodes (19): GH_TOKEN, VERSION, jobs, release, name, permissions, contents, tags (+11 more)

### Community 53 - "useListNavigation"
Cohesion: 0.24
Nodes (12): doSwitch(), isCrossOrientationCloseKey(), isCrossOrientationOpenKey(), isMainOrientationKey(), isMainOrientationToEndKey(), isVirtualClick(), isVirtualPointerEvent(), useListNavigation() (+4 more)

### Community 54 - "Sheet"
Cohesion: 0.03
Nodes (110): LevelUpChoice, internal/compendium, Cantrips(), CoreTraits(), firstTable(), LevelSpells(), OptionPrerequisite(), Options() (+102 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseEffects"
Cohesion: 0.10
Nodes (15): TestArmorGrants(), TestSlotMaxima(), armorCondition(), columnInts(), ParseEffects(), parseProfs(), TestParseEffects(), TestParseProfs() (+7 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.06
Nodes (35): deny, files, rules, generated, paths, rules, formatters, enable (+27 more)

### Community 58 - "ftRec"
Cohesion: 0.24
Nodes (9): ftCopyRef, ftRec, ftCopyTargets(), ftDecode(), ftMod(), ftName(), ftReplaceText(), ftResolve() (+1 more)

### Community 59 - "github.com/a-h/templ.Component"
Cohesion: 0.04
Nodes (143): ListImageCharactersRow, ListEntityFieldBacklinksRow, ListImageEntitiesRow, ImageCategory, ListBacklinksRow, SearchReadableBlocksRow, Input(), Content() (+135 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - ".source"
Cohesion: 0.07
Nodes (26): ParsePageURL(), TestParsePageURL(), UpsertCompendiumEntryParams, testEnv, TestEntryAlsoInAndCrossRefs(), TestFiveToolsGMOnly(), TestFiveToolsImportRunning(), TestFiveToolsRemove() (+18 more)

### Community 62 - "Hub"
Cohesion: 0.24
Nodes (5): ClientInfo, event, goneDevice, Hub, TestCloseSessionAndCharacter()

### Community 63 - "Part"
Cohesion: 0.07
Nodes (17): Part, Skill, ItemData, TestCustomMods(), TestModifier(), skillByKey(), Sum(), TestDualWield() (+9 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "App"
Cohesion: 0.03
Nodes (55): FromContext(), FetchPage(), CountCompendiumRow, Campaign, CanChangeSubclass(), CanCharacter(), browsePageSize(), compendiumBack() (+47 more)

### Community 66 - "parseHP"
Cohesion: 0.22
Nodes (7): Amount, userText, CritDamage(), Damage(), parseRevive(), Set(), TestApplyHPDeath()

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "Command"
Cohesion: 0.08
Nodes (45): CondOpKind, Effects, parseFeature(), parseProf(), parseProfSet(), parseSet(), parseSpell(), setIn() (+37 more)

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - "ftPrerequisite"
Cohesion: 0.13
Nodes (13): ArmorData, ftClassFeature, ftClassRefs, o5eArmor, ftArmor(), ftCode(), ftItemData(), TestFiveToolsItemMastery() (+5 more)

### Community 72 - "database/sql.NullInt64"
Cohesion: 0.01
Nodes (99): ListHomebrewByOwnerRow, ListHomebrewRow, ListAttachmentFilesRow, GetImageRow, ListImagesRow, Attachment, Note, NoteBlock (+91 more)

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

### Community 83 - ".Router"
Cohesion: 0.33
Nodes (3): RequireAdmin(), sameOriginOnly(), useValidateTag()

### Community 85 - "sourcesEnv"
Cohesion: 0.24
Nodes (8): testEnv, sourcesEnv(), TestCampaignSourcePicks(), TestCampaignSourcesSet(), TestCampaignSourceVisibility(), TestCompendiumAddresses(), TestSourceOverlap(), TestSubclassPickBySlug()

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.07
Nodes (41): Player(), TestCanAddSources(), TestCanRemoveCondition(), reload(), BenchmarkCompendiumList(), BenchmarkCompendiumSearch(), BenchmarkEncounterState(), BenchmarkImportReview() (+33 more)

### Community 96 - "fields.js"
Cohesion: 0.18
Nodes (14): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+6 more)

### Community 98 - "live.js"
Cohesion: 0.40
Nodes (3): bindings(), roots(), within()

### Community 100 - "names"
Cohesion: 0.33
Nodes (6): ftRaceAbility(), SwitchFeature, SwitchPlan, names(), TestPlanSourceSwitch(), SourcePreviewView

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.06
Nodes (50): eventually(), testEnv, phoneGet(), phoneUpload(), shortLinger(), TestAtHomeNoteRules(), TestBringBack(), TestHandoffExpiresAndReplaces() (+42 more)

### Community 103 - "Store"
Cohesion: 0.04
Nodes (67): fixture, tokens, loopbackHostOnly(), main(), parseFlags(), run(), TestLoopbackHostOnly(), TestParseFlags() (+59 more)

### Community 104 - "EquipmentOption"
Cohesion: 0.40
Nodes (5): EquipmentItem, EquipmentOption, TestOptionText(), EquipmentChoice, optionText()

### Community 105 - "cert.go"
Cohesion: 0.07
Nodes (24): Fingerprint(), generate(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname(), TestKeyFileIsPrivate() (+16 more)

### Community 106 - "NewClient"
Cohesion: 0.20
Nodes (20): isDevice(), New(), NewClient(), drain(), TestApprovedSurvivesDisconnect(), TestCatchUp(), TestCompendiumReachesEveryCampaign(), TestDeviceAnnouncements() (+12 more)

### Community 107 - "ftBook"
Cohesion: 0.17
Nodes (20): ftBook, ftDistance, each(), ftAmount(), ftCastingTime(), ftDuration(), ftParts(), ftPrerequisite() (+12 more)

### Community 108 - "Book"
Cohesion: 0.10
Nodes (28): rawBook, bookGroup(), fetchBooks(), FiveTools2024Set(), FiveToolsBooks(), Book, ImportedFiveTools(), normalizeBooks() (+20 more)

### Community 109 - "BlockEditor"
Cohesion: 0.23
Nodes (5): BlockEditor, json(), randomID(), sync(), routePath()

### Community 111 - "planBringBack"
Cohesion: 0.15
Nodes (19): sheetMap, addedRemoved(), describe(), diffNames(), finish(), GroupDiff, GroupKeys(), GroupLabel() (+11 more)

### Community 112 - "mirror"
Cohesion: 0.15
Nodes (17): bookWriter, mirror, downloadBook(), fetchJSON(), filterDoc(), filterSource(), replaceDir(), TestMirrorGetMissingFile() (+9 more)

### Community 113 - "config.go"
Cohesion: 0.22
Nodes (12): Config, lookupFunc, describe(), fromLookup(), Load(), newValidator(), Player(), lookupMap() (+4 more)

### Community 116 - "buildReview"
Cohesion: 0.10
Nodes (26): buildReview(), categoryKey(), cell(), columnOverview(), formValues(), guessMapping(), headerScore(), httpHost() (+18 more)

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - "condMods"
Cohesion: 0.40
Nodes (4): isToggle(), condMods(), effectChip(), hasEffect()

### Community 119 - "ParseSheet"
Cohesion: 0.06
Nodes (59): TestRealSource(), Import(), TestUpgradeSheet(), ParseSheet(), homeTableSheet(), joinHabitats(), TestCompendiumHabitatFilter(), TestEntryBackKeepsFilters() (+51 more)

### Community 123 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 124 - "errBodyWriter"
Cohesion: 0.43
Nodes (3): errorText(), TestErrorText(), errBodyWriter

### Community 125 - "spellCounts"
Cohesion: 0.50
Nodes (4): SpellColumn(), TestSpellCounts(), sortedColumns(), spellCounts()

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
Cohesion: 0.09
Nodes (28): Entry, fixture, fixtures, normalizer, o5eProperty, Source, TestOpen5eHabitats(), TestOpen5eMastery() (+20 more)

### Community 135 - "Queries"
Cohesion: 0.03
Nodes (128): HomeManifest, TakeHomeCampaign, TakeHomeFallback, TakeHomeLevelUp, TakeHomeManifest, ListCharacterImagesRow, Queries, Character (+120 more)

### Community 136 - "HandoffPanel"
Cohesion: 0.08
Nodes (32): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+24 more)

### Community 140 - ".Entry"
Cohesion: 0.10
Nodes (26): MonsterAction, addEntry(), setStat(), MonsterData, TestTokensReadAsLabels(), HomebrewInput, HomebrewInputFor(), InputForEntry() (+18 more)

### Community 143 - "run.sh"
Cohesion: 0.56
Nodes (8): alive(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged(), unlock()

### Community 147 - "CampaignSources"
Cohesion: 0.09
Nodes (28): campaignSourceRow(), CampaignSources(), CampaignSourcesLive(), sourceGroupButton(), CampaignSourcesView, sourceRowTitle(), CampaignOverview(), CampaignRoster() (+20 more)

### Community 148 - "main"
Cohesion: 0.15
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 176 - "parseCommand"
Cohesion: 0.40
Nodes (5): coinCommand(), commandText(), hpCommand(), parseCommand(), damageArgs()

### Community 178 - "Browser check"
Cohesion: 0.29
Nodes (6): Browser check, Roles, Saved states, The test instance, What to check, You are alone

### Community 179 - "dev:changed"
Cohesion: 0.40
Nodes (5): cmds, method, sources, exclude, dev:changed

### Community 180 - "release.sh"
Cohesion: 0.83
Nodes (3): die(), newer(), release.sh script

### Community 182 - "systemd-units.sh"
Cohesion: 0.83
Nodes (3): die(), render(), systemd-units.sh script

### Community 185 - "planSwitch"
Cohesion: 0.13
Nodes (9): featureSwitch, Pin, featureNames(), SubclassRef, planSwitch(), sameSlug(), booksUsed(), TestBooksUsed() (+1 more)

### Community 186 - "TestPagesRender"
Cohesion: 0.15
Nodes (10): Gotchas, Handlers, internal/web, TestKeepsBodyNewCharacter(), TestKeepsBodyBringBack(), TestPagesRender(), keepsBody(), fieldError (+2 more)

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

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

### Community 200 - "tasks"
Cohesion: 0.11
Nodes (18): cmds, cmds, desc, cmds, desc, cmds, internal, cmds (+10 more)

### Community 201 - "Input"
Cohesion: 0.13
Nodes (40): ctxKey, ctxState, Props, Dialog(), Close(), CloseFor(), Content(), Description() (+32 more)

### Community 204 - "WeaponKind"
Cohesion: 0.67
Nodes (3): parseMastery(), TestWeaponKind(), WeaponKind()

### Community 205 - "run:before"
Cohesion: 0.27
Nodes (6): cmds, desc, cmds, desc, run:before, run:test

### Community 209 - "dev:migrations"
Cohesion: 0.50
Nodes (4): cmds, method, sources, dev:migrations

### Community 210 - "run"
Cohesion: 0.67
Nodes (3): cmds, desc, run

### Community 211 - "run:test-player"
Cohesion: 0.67
Nodes (3): cmds, desc, run:test-player

## Knowledge Gaps
- **38 isolated node(s):** `npx`, `@playwright/mcp`, `DATA_DIR`, `gm-session-manager`, `testEnv` (+33 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 565 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **63 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `App` connect `App` to `compendium_templ.go`, `context.Context`, `Queries`, `Condition`, `perm.go`, `CampaignSources`, `CompendiumKind`, `Topic`, `handoff`, `Pending`, `testing.T`, `Sheet`, `.source`, `Hub`, `Command`, `database/sql.NullInt64`, `.Router`, `Store`, `cert.go`, `Book`?**
  _High betweenness centrality (0.047) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _38 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.14387262210030413 - nodes in this community are weakly interconnected._
- **Why does `Path()` connect `Path` to `compendium_templ.go`, `report`, `SheetView`, `Queries`, `HandoffPanel`, `Condition`, `perm.go`, `CampaignSources`, `CompendiumPath`, `CompendiumKind`, `popover_templ.go`, `CombatantView`, `TestBringBackAccept`, `newEffectFix`, `Input`, `tabs_templ.go`, `WizardView`, `HomeFileReview`, `testing.T`, `Sheet`, `TestPagesRender`, `github.com/a-h/templ.Component`, `.source`, `App`, `database/sql.NullInt64`, `Input`, `ParseWiki`, `sourcesEnv`, `Player`, `newPlayerEnv`, `ParseSheet`?**
  _High betweenness centrality (0.043) - this node is a cross-community bridge._
- **Should `context.Context` be split into smaller, more focused modules?**
  _Cohesion score 0.009924065859709796 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `Path`, `TestPagesRender`, `Command`, `BlockEditor`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._