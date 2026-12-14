# Graph Report - gm-session-manager  (2026-12-14)

## Corpus Check
- 476 files · ~828,103 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 67 file(s) not represented in the graph (top: .templ 53, (none) 4, .css 4)

## Summary
- 6212 nodes · 33042 edges · 239 communities (172 shown, 67 thin omitted)
- Extraction: 93% EXTRACTED · 7% INFERRED · 0% AMBIGUOUS · INFERRED: 2343 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `0b093f6a`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- compendium_templ.go
- EffectEnd
- context.Context
- CustomMod
- createProvider
- popover_templ.go
- SheetView
- combobox.js
- IfElse
- ftPrerequisite
- Button
- select.js
- Command
- GetImageRow
- CountEntriesBySourceRow
- floating_ui_dom.js
- .blockFor
- use_hover.js
- floating_ui_core.js
- scroll_lock.js
- CompendiumView
- db/db.go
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
- names
- ParseAidedd
- tooltip.js
- Campaign
- github.com/a-h/templ.Component
- DownloadFiveTools
- Attachment
- composite.js
- viewerCtx
- encoding/json.RawMessage
- vendorjs/main.go
- CompendiumKind
- newTestEnv
- testing.T
- floating_focus_manager.js
- Release Workflow
- useListNavigation
- ParseWikidot
- shadcn-templ Config
- ParseArmorTraining
- golangci-lint Config
- .facetOpts
- alert_templ.go
- radiogroup.js
- Sheet
- .reports
- Weapon
- sqlc Config
- github.com/gin-gonic/gin.Context
- FromContext
- Claude Settings
- compendiumSummary
- use_transition_status.js
- playwright
- Entity
- NewUserError
- checkbox.js
- ftItemData
- switch.js
- app
- tabs.js
- portal.js
- useClick
- ParseWiki
- useFocus
- mark_others.js
- config.go
- Lint and Release Rules
- .renderCompendium
- DecodeData
- useTypeahead
- Player
- Validator Rule
- Go Module
- fields.js
- live.js
- internal_backdrop.js
- Who
- mounted
- newPlayerEnv
- TestNewCharacterFromGM
- Site
- NewClient
- Client
- ftBook
- notes.js
- BlockEditor
- errBodyWriter
- ImportView
- buildMigratedDB
- writer
- cert.go
- WornArmor
- vars
- cert_test.go
- reportNames
- homeFile
- CampaignSources
- net/http/httptest.ResponseRecorder
- task
- starterEnv
- Before/after pairs
- env
- jsconfig.json
- open5e.go
- viewerCampaign
- Queries
- redirect.go
- IMPORT_LINK_ROW
- IMPORT_LINK_FIELD
- tabs_templ.go
- .Entry
- Book
- looseString
- run.sh
- MAX_SUB_BLOCKS
- facetPicked
- .facetLineOf
- main
- ftRec
- shared.d.ts
- CMD_FIELD
- CONSOLE_LEVELS
- CONSOLE_MSG
- CONSOLE_PAGE
- CONSOLE_SIZE
- deathFix
- KEY
- MAX_STEP_BYTES
- MAX_STEPS
- MSG
- ROUTES
- SAFE_SCHEMES
- WIKILINK
- Import
- IMPORT_FILTER_ALL
- IMPORT_FILTER_CATEGORY
- IMPORT_FILTER_NONE
- IMPORT_FILTER_STATUS
- IMPORT_ROWS_FIELD
- IMPORT_STATUS_ANY
- IMPORT_STATUS_BROKEN
- IMPORT_STATUS_TICKED
- IMPORT_STATUS_UNTICKED
- .source
- time.Time
- App
- Browser check
- dev:changed
- release.sh
- fmt
- systemd-units.sh
- IMPORT_FILTER_CAT_PREFIX
- mirror
- booksUsed
- IMPORT_CAT_SOURCE
- .fiveToolsRemove
- dev:build
- github.com/gin-gonic/gin.HandlerFunc
- build.sh
- before
- net/url.Values
- checkTemplate
- dev:generate
- Viewer
- experiments
- run
- use_collapsible_panel.js
- .combatantHP
- tasks
- planBringBack
- lint.sh
- seed
- .resolvePick
- run:before
- collapsible.js
- IMPORT_CAT_TARGET
- fmt.sh
- dev:migrations
- gofiles.sh
- net.IP
- refresh.sh
- Pending
- .deleteUnused
- HandoffPanel
- db/CLAUDE.md
- Verbs
- IMPORT_STATUS_SHARED
- Visibility
- GetImageRow
- IMPORT_NOT_SAVED
- run:player
- run:test
- setup.sh
- start.sh
- countWriter
- core/CLAUDE.md
- sourceUsedError
- deploy:update
- prepare
- release
- run
- run:test-player

## God Nodes (most connected - your core abstractions)
1. `Path()` - 369 edges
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
- `internal/compendium` --references--> `DecodeData()`  [INFERRED]
  internal/compendium/CLAUDE.md → internal/compendium/entry.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Server-side visibility enforcement** — claude_server_side_visibility, claude_permissions_table, claude_note_block_visibility, claude_table_driven_tests [EXTRACTED 1.00]
- **Device identity and admin access model** — claude_session_tokens, claude_admin_rule, claude_identity_rule, claude_sessions_vs_game_sessions, readme_gm_other_device [INFERRED 0.85]
- **Command to live-view patch pipeline** — claude_commands_not_sheets, claude_minimal_ws_patches, claude_live_views, claude_ui_conventions [INFERRED 0.85]

## Communities (239 total, 67 thin omitted)

### Community 0 - "compendium_templ.go"
Cohesion: 0.14
Nodes (67): contextKey, classRef, ftBookInfo, indexed, o5eAssignment, o5eChild, o5eClass, o5eDescribes (+59 more)

### Community 1 - "EffectEnd"
Cohesion: 0.04
Nodes (70): ListCharacterImagesRow, Condition, EffectPreset, CreateConditionParams, EffectEnd, TakeHomeBaseLook, TakeHomeEntry, TakeHomeLook (+62 more)

### Community 2 - "context.Context"
Cohesion: 0.01
Nodes (131): keepAwake(), keepAwake(), SortSources(), writeOrder(), ListImageCharactersRow, ListImageEntitiesRow, ListImagesRow, LevelUp (+123 more)

### Community 3 - "CustomMod"
Cohesion: 0.06
Nodes (34): FeatureEffects, ItemData, findMod(), newMod(), parseFeatureSet(), parseMod(), parseUses(), UsesLabel() (+26 more)

### Community 4 - "createProvider"
Cohesion: 0.08
Nodes (26): applyDirectionalDamping(), applyLimited(), createProvider(), flushMouseLeave(), handleFocusGuard(), handleWindowBlur(), handleWindowFocus(), provider (+18 more)

### Community 5 - "popover_templ.go"
Cohesion: 0.11
Nodes (28): Content(), Description(), Header(), Popover(), state(), Title(), Trigger(), triggerID() (+20 more)

### Community 6 - "SheetView"
Cohesion: 0.05
Nodes (111): Coins, Slot, Signed(), Variant, Action(), Card(), Content(), Description() (+103 more)

### Community 7 - "combobox.js"
Cohesion: 0.12
Nodes (55): afterSelectionChange(), allContents(), anchorFor(), applyFilter(), byId(), clearSelection(), close(), contentFor() (+47 more)

### Community 8 - "IfElse"
Cohesion: 0.06
Nodes (66): Props, Variant, SeedHabitats(), ListEntryCopiesRow, ListMonstersByNameRow, Habitat, Badge(), badgeClasses() (+58 more)

### Community 9 - "ftPrerequisite"
Cohesion: 0.22
Nodes (8): ftClassFeature, ftClassRefs, ftCode(), ftWeaponVariant(), TestFiveToolsWeaponVariant(), keepReferencedFeatures(), featuresSearchText(), ftFeatureKey()

### Community 10 - "Button"
Cohesion: 0.04
Nodes (132): ListEntityFieldBacklinksRow, ListBacklinksRow, Defenses, Field, UI conventions, Button(), Checkbox(), Dialog() (+124 more)

### Community 11 - "select.js"
Cohesion: 0.10
Nodes (53): allContents(), armCancelOpen(), arrowScrollStep(), clamp(), close(), closeAll(), commitValue(), contentFor() (+45 more)

### Community 12 - "Command"
Cohesion: 0.04
Nodes (69): Amount, CondOpKind, Effects, featureSwitch, userText, parseFeature(), parseProf(), parseProfSet() (+61 more)

### Community 13 - "GetImageRow"
Cohesion: 0.08
Nodes (11): GetImageRow, ImageLook, ensureCategory(), imageSource(), nullString(), seenBy(), SetCharacterCurrentImageParams, ToggleCharacterImageRevealedParams (+3 more)

### Community 14 - "CountEntriesBySourceRow"
Cohesion: 0.11
Nodes (20): sortedKeys(), undated(), CountEntriesBySourceRow, CountSharedBySourceRow, CompendiumSource, lostDot(), sourceCountLink(), emptySourceKeys() (+12 more)

### Community 15 - "floating_ui_dom.js"
Cohesion: 0.13
Nodes (51): autoUpdate(), frameLoop(), convertOffsetParentRelativeRectToViewportRelativeRect(), getBoundingClientRect(), getClientRectFromClippingAncestor(), getClippingElementAncestors(), getClippingRect(), getComputedStyle$1() (+43 more)

### Community 16 - ".blockFor"
Cohesion: 0.10
Nodes (22): ListCharacterNamesRow, GetBlockRow, CanEditBlock(), CanManageBlock(), CanManageNote(), CanReadAttachment(), CanReadBlock(), Block (+14 more)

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
Cohesion: 0.13
Nodes (17): ListHomebrewLinksRow, ListSharedWithRow, CompendiumURL(), TestHrefKeepsPicksOfSelectedKinds(), CompendiumBrowse(), compendiumClear(), compendiumFilterCount(), compendiumQState() (+9 more)

### Community 21 - "db/db.go"
Cohesion: 0.10
Nodes (29): main(), run(), linkTarget, migration, apply(), loadMigrations(), Migrate(), Open() (+21 more)

### Community 22 - "notes.js"
Cohesion: 0.12
Nodes (22): nodeActions(), openWeb(), closeMenu(), imagesIn(), imageSrc(), isGM(), isImage(), KEEP_IMAGES (+14 more)

### Community 23 - "WizardView"
Cohesion: 0.08
Nodes (48): SpellColumn(), Label(), AddedAtHome(), AddedAtHomeIcon(), HomeLabel(), homeSource(), BuilderPickItems(), BuilderPicks() (+40 more)

### Community 24 - "popover.js"
Cohesion: 0.22
Nodes (29): allContents(), close(), closeAll(), closeNearest(), contentFor(), destroy(), idOf(), init() (+21 more)

### Community 25 - "github.com/a-h/templ.Attributes"
Cohesion: 0.02
Nodes (224): Props, Size, ActionProps, ContentProps, DescriptionProps, FooterProps, HeaderProps, Props (+216 more)

### Community 26 - "Project Rules (CLAUDE.md, README)"
Cohesion: 0.06
Nodes (28): graphify skill trigger, Admin via Loopback or .env Credentials, Collaborative Note Blocks (server authority, 409 rebase), graphify Usage Rules, HTTPS only with self-signed certificate, Device Identity (one role per device, logout = kick), Live Views (live kind, liveAffects, loadLive, Hot/Shape, bind), Note Block Visibility (gm, players, listed, owner) (+20 more)

### Community 27 - "handoff"
Cohesion: 0.23
Nodes (3): closeServers(), removeFile(), handoff

### Community 28 - "CombatantView"
Cohesion: 0.11
Nodes (35): addCombatantForm(), addCombatants(), beingBadge(), combatantChip(), combatantName(), combatantRow(), conditionDialog(), conditionList() (+27 more)

### Community 29 - "TestBringBackAccept"
Cohesion: 0.28
Nodes (14): TakeHome, TestNewCharacterTableSources(), testEnv, homeSheet(), TestBringBackAccept(), TestBringBackPlayerUpload(), TestBringBackReject(), TestBringBackSources() (+6 more)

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
Cohesion: 0.07
Nodes (53): TakeHomeCondition, passTurn(), stepTurn(), TestCombatantNamesFollowSource(), TestEncounterTransitions(), TestMonsterPortrait(), NoteHeld(), NullID() (+45 more)

### Community 34 - "takehome_test.go"
Cohesion: 0.17
Nodes (31): HomeManifest, TakeHomeCampaign, TakeHomeManifest, Kind, ManifestKind(), ReadTakeHome(), effectsTakeHome(), plainTakeHome() (+23 more)

### Community 35 - "command.js"
Cohesion: 0.18
Nodes (24): activateItem(), commandScore(), commandScoreInner(), filterItems(), findNextSibling(), findPreviousSibling(), formatInput(), getSelectedItem() (+16 more)

### Community 36 - "dialog.js"
Cohesion: 0.20
Nodes (23): closeDialog(), createInternalBackdrop(), destroyDialog(), dialogFor(), ensureDialog(), getDialog(), init(), isDialogOpen() (+15 more)

### Community 37 - "names"
Cohesion: 0.33
Nodes (6): ftRaceAbility(), SwitchFeature, SwitchPlan, names(), TestPlanSourceSwitch(), SourcePreviewView

### Community 38 - "ParseAidedd"
Cohesion: 0.20
Nodes (19): abilityMod(), ParseAidedd(), statLabel(), textLines(), firstInt(), TestParseAidedd(), ParsePlainPage(), attr() (+11 more)

### Community 39 - "tooltip.js"
Cohesion: 0.26
Nodes (22): arrowOf(), close(), contentFor(), destroy(), emitOpenChange(), init(), joinGroup(), leaveGroup() (+14 more)

### Community 40 - "Campaign"
Cohesion: 0.10
Nodes (11): Campaign, PendingKind, formIntQuery(), lanHostname(), shortHost(), TestUserAgent(), userAgentSummary(), TestShortHost() (+3 more)

### Community 41 - "github.com/a-h/templ.Component"
Cohesion: 0.04
Nodes (123): What to check, Encounter, Input(), Content(), Description(), Empty(), Header(), Media() (+115 more)

### Community 42 - "DownloadFiveTools"
Cohesion: 0.07
Nodes (40): FiveToolsImages(), parseFiveToolsBook(), parseFiveToolsBookReport(), readBook(), TestFiveToolsCopyTargets(), TestFiveToolsEdition(), TestFiveToolsMagicVariants(), TestFiveToolsMagicWeapons() (+32 more)

### Community 43 - "Attachment"
Cohesion: 0.10
Nodes (8): Attachment, csvSource(), parseCSV(), TestGuessMapping(), saveSniffed(), CreateAttachmentParams, capReader, hookReader

### Community 44 - "composite.js"
Cohesion: 0.18
Nodes (18): findNonDisabledListIndex(), getMaxListIndex(), getMinListIndex(), getOffset(), getStyles(), isElementDisabled(), isListIndexDisabled(), isModifierKeySet() (+10 more)

### Community 45 - "viewerCtx"
Cohesion: 0.19
Nodes (8): CanAddSources(), NotFoundIsNil(), parseLiveKey(), WithCampaign(), liveKey, liveKind, liveView, viewerCtx

### Community 46 - "encoding/json.RawMessage"
Cohesion: 0.07
Nodes (46): ftClass, ftCopyRef, ftEntry, ftFeat, ftModOp, ftMonster, ftNamed, ftRace (+38 more)

### Community 47 - "vendorjs/main.go"
Cohesion: 0.06
Nodes (42): fixture, tokens, canonical(), changedPaths(), check(), checkSums(), crawl(), fetch() (+34 more)

### Community 48 - "CompendiumKind"
Cohesion: 0.07
Nodes (20): ListHomebrewByOwnerRow, ListHomebrewRow, CompendiumKind, CountSharedByKindParams, CountSharedByKindRow, ListCompendiumByKindParams, ListCompendiumByKindRow, ListCompendiumBySlugsParams (+12 more)

### Community 49 - "newTestEnv"
Cohesion: 0.03
Nodes (157): TestUpgradeSheet(), ParseSheet(), TestMarkdown(), ImageVersion(), Path(), TestPath(), TestPathPanicsOnWrongIDCount(), activeFight() (+149 more)

### Community 50 - "testing.T"
Cohesion: 0.03
Nodes (134): TestUpdateHandsOverToMain(), TestNamesMatchGo(), normalize(), TestNormalize(), commitAll(), git(), newCheckout(), readFile() (+126 more)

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
Nodes (27): block, ClassFeature, CoreTraits(), TestCoreTraits(), ClassData, dnd5eFeatures(), TestFiveToolsCoreTraitsShapes(), withCoreTraits() (+19 more)

### Community 55 - "shadcn-templ Config"
Cohesion: 0.12
Nodes (16): aliases, components, utils, iconLibrary, menuAccent, menuColor, rtl, $schema (+8 more)

### Community 56 - "ParseArmorTraining"
Cohesion: 0.15
Nodes (10): ftProfTexts(), ftSkillNames(), armorGrants(), ArmorKindNamed(), armorKinds(), armorSourceKey(), ArmorTrainingText(), ParseArmorTraining() (+2 more)

### Community 57 - "golangci-lint Config"
Cohesion: 0.05
Nodes (38): deny, files, rules, generated, paths, rules, formatters, enable (+30 more)

### Community 58 - ".facetOpts"
Cohesion: 0.13
Nodes (16): facetCond, FacetMatch, FacetDefs(), Facet, Picks, KindFacets(), CountFacetValuesRow, testFacet() (+8 more)

### Community 59 - "alert_templ.go"
Cohesion: 0.13
Nodes (19): ActionProps, DescriptionProps, Props, TitleProps, Variant, Action(), Alert(), Description() (+11 more)

### Community 60 - "radiogroup.js"
Cohesion: 0.28
Nodes (10): groupOf(), initGroup(), inputOf(), itemOf(), itemsOf(), requestValueChange(), setupItem(), syncByInput() (+2 more)

### Community 61 - "Sheet"
Cohesion: 0.03
Nodes (113): LevelUpChoice, internal/compendium, Cantrips(), EquipmentOptions(), firstTable(), LevelSpells(), OptionPrerequisite(), Options() (+105 more)

### Community 62 - ".reports"
Cohesion: 0.22
Nodes (16): bugForm(), testEnv, reportParams(), TestAutoReport(), TestBadConsole(), TestBugReport(), TestFeedbackAccess(), TestFeedbackBadNames() (+8 more)

### Community 63 - "Weapon"
Cohesion: 0.05
Nodes (29): Part, Skill, TestArmorGrants(), TestCustomMods(), TestModifier(), armorCondition(), columnInts(), ParseEffects() (+21 more)

### Community 64 - "sqlc Config"
Cohesion: 0.14
Nodes (13): go, emit_empty_slices, out, overrides, package, column, go_type, sql (+5 more)

### Community 65 - "github.com/gin-gonic/gin.Context"
Cohesion: 0.03
Nodes (16): CollectHeld(), Redirect(), downloadNames(), homebrewTabURL(), securityHeaders(), magicBonus(), weaponCommand(), coinCommand() (+8 more)

### Community 66 - "FromContext"
Cohesion: 0.08
Nodes (20): Identity, FromContext(), browserName(), folderName(), mdCell(), oneLine(), parseConsole(), saveScreenshot() (+12 more)

### Community 67 - "Claude Settings"
Cohesion: 0.25
Nodes (7): hooks, PreToolUse, permissions, allow, ask, deny, $schema

### Community 68 - "compendiumSummary"
Cohesion: 0.25
Nodes (7): hrefQuery(), TestCompendiumSummary(), TestFacetGroupsClear(), TestFacetOptsKeepStalePick(), TestKindOptionsAll(), compendiumSummary(), facetOption

### Community 69 - "use_transition_status.js"
Cohesion: 0.40
Nodes (7): animationsFinished(), close(), open(), reset(), resolve(), setOpen(), whenAnimationsFinish()

### Community 70 - "playwright"
Cohesion: 0.50
Nodes (3): npx, playwright, @playwright/mcp

### Community 71 - "Entity"
Cohesion: 0.21
Nodes (5): Entity, entityTopics(), SetEntityCurrentImageParams, ToggleEntityImageRevealedParams, UnlinkEntityImageParams

### Community 72 - "NewUserError"
Cohesion: 0.04
Nodes (25): CompendiumEntry, UserError, NewUserError(), sourceAllowed(), TestHandlerErrors(), checkEffectModsFile(), checkFileEffects(), conditionName() (+17 more)

### Community 73 - "checkbox.js"
Cohesion: 0.31
Nodes (6): forwardClick(), inputOf(), requestCheckedChange(), setChecked(), setup(), sync()

### Community 74 - "ftItemData"
Cohesion: 0.24
Nodes (9): ArmorData, ftItem, o5eArmor, ftArmor(), ftBonus(), ftItemData(), TestFiveToolsItemMastery(), armorData() (+1 more)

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
Nodes (10): wikiLink(), wikiText(), CompendiumRefs(), ParseWiki(), ReplaceCompendiumLinks(), TestParseWiki(), TestReplaceCompendiumLinks(), WikiLinks() (+2 more)

### Community 81 - "useFocus"
Cohesion: 0.43
Nodes (6): isInsideEnabledTrigger(), matchesFocusVisible(), useFocus(), onBlur(), onFocus(), resetBlockedFocus()

### Community 82 - "mark_others.js"
Cohesion: 0.52
Nodes (6): applyAttributeToOthers(), buildKeepSet(), collectOutsideElements(), correctElements(), markOthers(), unwrapHost()

### Community 83 - "config.go"
Cohesion: 0.22
Nodes (12): Config, lookupFunc, describe(), fromLookup(), Load(), newValidator(), Player(), lookupMap() (+4 more)

### Community 85 - ".renderCompendium"
Cohesion: 0.13
Nodes (13): CountCompendiumRow, SearchCompendiumRow, browsePageSize(), TestBrowsePageSize(), ImportNotice, CompendiumRows(), TestRowFigure(), compareHref() (+5 more)

### Community 86 - "DecodeData"
Cohesion: 0.12
Nodes (16): SkillChoice(), TestSkillChoice(), dataFor(), DecodeData(), checkSkillPick(), classSkillPick(), postedSkills(), skillChoice() (+8 more)

### Community 87 - "useTypeahead"
Cohesion: 0.53
Nodes (4): useTypeahead(), getMatchingIndex(), isItemAvailable(), onKeyDown()

### Community 88 - "Player"
Cohesion: 0.09
Nodes (36): Player(), TestCanAddSources(), TestCanRemoveCondition(), BenchmarkSheetState(), testEnv, Websocket and live views, watchSheets(), TestStarterSets() (+28 more)

### Community 96 - "fields.js"
Cohesion: 0.26
Nodes (14): editors, extensions, focusRow(), mount(), parts(), save(), setValue(), sync() (+6 more)

### Community 98 - "live.js"
Cohesion: 0.32
Nodes (5): bindings(), keepState(), reload(), roots(), within()

### Community 100 - "Who"
Cohesion: 0.11
Nodes (9): TestCampaignExcludesOwnerBlocks(), Handlers, App, Deps, Who, setAudience(), SwitcherResults(), LinkItem (+1 more)

### Community 101 - "mounted"
Cohesion: 0.83
Nodes (3): mounted(), register(), sync()

### Community 102 - "newPlayerEnv"
Cohesion: 0.06
Nodes (53): eventually(), testEnv, phoneGet(), phoneUpload(), TestAtHomeNoteRules(), TestBringBack(), TestHandoffExpiresAndReplaces(), TestHandoffNoNetwork() (+45 more)

### Community 103 - "TestNewCharacterFromGM"
Cohesion: 0.16
Nodes (14): testEnv, mentionDoc(), newExtrasEnv(), TestBringBackAcceptExtras(), TestBringBackAcceptFiles(), TestBringBackStaleExtras(), TestNewCharacterFromGM(), TestNewCharacterFromVisitor() (+6 more)

### Community 104 - "Site"
Cohesion: 0.16
Nodes (9): Site, fiveToolsPage(), Page, pageSource(), PageSourceKey(), SavePage(), SiteByKey(), TestParseWikidotSpecies() (+1 more)

### Community 105 - "NewClient"
Cohesion: 0.19
Nodes (22): isDevice(), New(), NewClient(), drain(), TestApprovedSurvivesDisconnect(), TestCatchUp(), TestCloseSessionAndCharacter(), TestCompendiumReachesEveryCampaign() (+14 more)

### Community 106 - "Client"
Cohesion: 0.06
Nodes (21): heldTopics, ClientInfo, countingHandler, event, fakeHandler, goneDevice, Handler, message (+13 more)

### Community 107 - "ftBook"
Cohesion: 0.17
Nodes (17): ftBook, each(), ftBaseKey(), ftCastingTime(), ftParts(), ftPrerequisite(), ftRecords(), TestFiveToolsCopy() (+9 more)

### Community 108 - "notes.js"
Cohesion: 0.09
Nodes (9): ATTACHMENT_PREFIX, ATTACHMENT_SRC, Collab, editors, json(), links(), randomID(), sync() (+1 more)

### Community 111 - "errBodyWriter"
Cohesion: 0.43
Nodes (3): errorText(), TestErrorText(), errBodyWriter

### Community 112 - "ImportView"
Cohesion: 0.15
Nodes (19): ImageCategory, hxTargetID(), importCategories(), categoryRow(), columnOverview(), ImportCategoriesPart(), importCategoryList(), importFilterBar() (+11 more)

### Community 113 - "buildMigratedDB"
Cohesion: 0.50
Nodes (3): TestMain(), buildMigratedDB(), TestMain()

### Community 114 - "writer"
Cohesion: 0.31
Nodes (8): Links, pmMark, pmNode, writer, applyMarks(), escape(), Markdown(), plain()

### Community 115 - "cert.go"
Cohesion: 0.15
Nodes (4): generate(), serveSplit(), TestSplitTLS(), TestSplitTLSSilentConn()

### Community 116 - "WornArmor"
Cohesion: 0.21
Nodes (8): EquipmentItem, EquipmentOption, ArmorEffect(), WornArmor, applyEquipment(), armorDetail(), EquipmentChoice, gear

### Community 117 - "vars"
Cohesion: 0.22
Nodes (8): env, CGO_ENABLED, GOFLAGS, vars, APP, EXE, PKG, version

### Community 118 - "cert_test.go"
Cohesion: 0.29
Nodes (9): Fingerprint(), LoadOrCreateCert(), seedCert(), seedGarbage(), TestCertNames(), TestCertUsableHostname(), TestKeyFileIsPrivate(), TestLoadOrCreateCert() (+1 more)

### Community 119 - "reportNames"
Cohesion: 0.20
Nodes (4): firstLine(), mdLinkText(), reportNames(), unreadReport

### Community 123 - "homeFile"
Cohesion: 0.27
Nodes (4): TestHomeFilesCap(), TestHomeFilesClaim(), homeFile, homeFiles

### Community 124 - "CampaignSources"
Cohesion: 0.10
Nodes (25): campaignSourceRow(), CampaignSources(), CampaignSourcesLive(), sourceGroupButton(), CampaignSourcesView, sourceRowTitle(), CompendiumBase(), CompendiumRest() (+17 more)

### Community 125 - "net/http/httptest.ResponseRecorder"
Cohesion: 0.12
Nodes (19): heroInitiative(), lastID(), refusal(), isCleared(), newFixture(), serve(), TestLoginAdminRefusedWithoutCredentials(), TestMiddlewareIdentity() (+11 more)

### Community 127 - "task"
Cohesion: 0.22
Nodes (11): cmds, desc, env, cmds, desc, env, task, APP (+3 more)

### Community 128 - "starterEnv"
Cohesion: 0.29
Nodes (10): testEnv, pickerTicks(), serveStarterSets(), starterEnv(), TestImportsTickFromCampaignOnly(), TestPartialDownloadTicks(), TestPickerKeepsJobTicks(), TestSourcesCardStarterSets() (+2 more)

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

### Community 134 - "viewerCampaign"
Cohesion: 0.10
Nodes (15): ReadPicks(), TestReadPicks(), TestFetchFiveToolsPage(), FetchPage(), ParsePageURL(), TestParsePageURL(), compendiumBack(), compendiumPath() (+7 more)

### Community 135 - "Queries"
Cohesion: 0.02
Nodes (116): Queries, Character, GetNewCharacterByTokenRow, Character, EndsConcentration(), TestEndsConcentration(), LinkTarget, Campaign() (+108 more)

### Community 136 - "redirect.go"
Cohesion: 0.26
Nodes (5): newConnListener(), route(), SplitTLS(), connListener, peekedConn

### Community 139 - "tabs_templ.go"
Cohesion: 0.11
Nodes (38): Content(), contentID(), IDFromContext(), initialValue(), List(), listVariant(), listVariantClasses(), orientation() (+30 more)

### Community 140 - ".Entry"
Cohesion: 0.08
Nodes (30): HomebrewOwner, MonsterAction, addEntry(), setStat(), MonsterData, ValidKind(), TestTokensReadAsLabels(), HomebrewInput (+22 more)

### Community 141 - "Book"
Cohesion: 0.12
Nodes (23): rawBook, bookGroup(), fetchBooks(), FiveTools2024Set(), FiveToolsBooks(), Book, ImportedFiveTools(), normalizeBooks() (+15 more)

### Community 142 - "looseString"
Cohesion: 0.50
Nodes (3): looseString, o5eCreature, o5eItem

### Community 143 - "run.sh"
Cohesion: 0.49
Nodes (9): alive(), claim(), lock(), run.sh script, start_server(), stop_server(), superseded(), unchanged() (+1 more)

### Community 145 - "facetPicked"
Cohesion: 0.24
Nodes (10): renderFragment(), TestCompendiumBrowseHasShell(), TestCompendiumSearchSlots(), facetBody(), facetPicked(), facetSlots(), facetBodyID(), facetKeys() (+2 more)

### Community 147 - ".facetLineOf"
Cohesion: 0.24
Nodes (9): TestFacetGroupsNoClearWhenNothingPicked(), TestPicked(), facetLineChips(), facetOptions(), kindSet(), picked(), toggled(), facetGroup (+1 more)

### Community 148 - "main"
Cohesion: 0.14
Nodes (16): die(), backup.sh script, DATA_DIR, lock(), common.sh script, build_and_check(), compose(), healthy() (+8 more)

### Community 150 - "ftRec"
Cohesion: 0.27
Nodes (8): ftRec, ftCopyTargets(), ftDecode(), ftMod(), ftName(), ftReplaceText(), ftResolve(), ftVersions()

### Community 157 - "deathFix"
Cohesion: 0.29
Nodes (7): DeathSaves, deathFix(), effectFix, TestDeathClearsConditions(), TestQuickFormCritAtZeroHP(), TestTrackerCritAtZeroHP(), TestTrackerRefusesWhileDead()

### Community 165 - "Import"
Cohesion: 0.06
Nodes (56): Source, sourceFormat, copySource(), importOnce(), newStore(), TestHomebrew(), TestImportIsIdempotent(), TestImportRefusesHomebrewKey() (+48 more)

### Community 175 - ".source"
Cohesion: 0.07
Nodes (27): UpsertCompendiumEntryParams, Gotchas, internal/web, Tests, testEnv, TestEntryAlsoInAndCrossRefs(), TestFiveToolsGMOnly(), TestFiveToolsImportRunning() (+19 more)

### Community 176 - "time.Time"
Cohesion: 0.08
Nodes (17): ListHomeStartersRow, TestKeepsBodyNewCharacter(), TestKeepsBodyBringBack(), keepsBody(), sentText(), TestSentText(), devicesWhere(), deviceLabel() (+9 more)

### Community 177 - "App"
Cohesion: 0.18
Nodes (3): App, FiveToolsJob, fiveToolsJob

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

### Community 184 - "mirror"
Cohesion: 0.36
Nodes (4): bookWriter, mirror, downloadBook(), filterDoc()

### Community 185 - "booksUsed"
Cohesion: 0.25
Nodes (4): Pin, booksUsed(), TestBooksUsed(), BookUse

### Community 187 - ".fiveToolsRemove"
Cohesion: 0.31
Nodes (4): RemoveSourceDir(), TestRemoveSourceDir(), sourceInUseMsg(), sourceUsers()

### Community 188 - "dev:build"
Cohesion: 0.40
Nodes (5): cmds, deps, requires, vars, dev:build

### Community 189 - "github.com/gin-gonic/gin.HandlerFunc"
Cohesion: 0.12
Nodes (7): IsLoopback(), TestIsLoopback(), RequireAdmin(), assetETags(), immutableAsset(), sameOriginOnly(), useValidateTag()

### Community 191 - "before"
Cohesion: 0.40
Nodes (5): cmds, desc, vars, before, BEFORE_BIN

### Community 192 - "net/url.Values"
Cohesion: 0.09
Nodes (27): buildReview(), categoryKey(), cell(), columnOverview(), guessMapping(), headerScore(), httpHost(), isHTTPLink() (+19 more)

### Community 193 - "checkTemplate"
Cohesion: 0.25
Nodes (5): attrs(), checkTemplate(), idValue(), TestCheckTemplate(), walkElements()

### Community 194 - "dev:generate"
Cohesion: 0.29
Nodes (7): cmd, if, cmds, generates, internal, sources, dev:generate

### Community 195 - "Viewer"
Cohesion: 0.05
Nodes (52): ListCombatantsRow, internal/perm, Entity, Fields, Look, NewLook(), ParseFields(), VisibleEntity() (+44 more)

### Community 197 - "run"
Cohesion: 0.12
Nodes (13): loopbackHostOnly(), main(), parseFlags(), run(), TestLoopbackHostOnly(), TestParseFlags(), openBrowser(), NewPlayerManager() (+5 more)

### Community 198 - "use_collapsible_panel.js"
Cohesion: 0.53
Nodes (8): close(), getAnimationType(), getDimensions(), measureWithoutLayoutStyles(), mount(), open(), setDimensions(), statusOf()

### Community 199 - ".combatantHP"
Cohesion: 0.14
Nodes (8): Combatant, combatantRow(), uniqueName(), FormInt(), damageChoice(), bindEffect(), sheetArmorClass(), effectForm

### Community 200 - "tasks"
Cohesion: 0.11
Nodes (19): cmds, cmds, desc, cmds, desc, cmds, desc, silent (+11 more)

### Community 201 - "planBringBack"
Cohesion: 0.10
Nodes (28): sheetMap, addedRemoved(), describe(), diffNames(), finish(), GroupDiff, GroupLabel(), itemNames() (+20 more)

### Community 203 - "seed"
Cohesion: 0.67
Nodes (3): cmds, desc, seed

### Community 204 - ".resolvePick"
Cohesion: 0.14
Nodes (8): joinPath(), DisplayPage(), DisplaySrc(), DisplayView, JoinQRSrc(), WS, displayFile, displayPick

### Community 205 - "run:before"
Cohesion: 0.67
Nodes (3): cmds, desc, run:before

### Community 206 - "collapsible.js"
Cohesion: 0.52
Nodes (6): apply(), isTrigger(), panelFor(), setOpen(), toggle(), triggerOf()

### Community 209 - "dev:migrations"
Cohesion: 0.50
Nodes (4): cmds, method, sources, dev:migrations

### Community 211 - "net.IP"
Cohesion: 0.52
Nodes (5): LANAddresses(), PreferDefaultRoute(), preferFirst(), TestPreferFirst(), handoffIPs()

### Community 216 - "Pending"
Cohesion: 0.15
Nodes (3): PendingState, randomID(), Pending

### Community 217 - ".deleteUnused"
Cohesion: 0.23
Nodes (5): ListAttachmentFilesRow, attachmentRefs(), fresh(), inCampaign(), FileUse

### Community 218 - "HandoffPanel"
Cohesion: 0.06
Nodes (38): attrString(), generateSVG(), getIconContent(), Props, Icon(), initialValue(), Item(), RadioGroup() (+30 more)

### Community 226 - "Visibility"
Cohesion: 0.07
Nodes (30): NoteKind, Visibility, TakeHomeBlock, TakeHomeBlockFile, TakeHomeNote, attachmentNeeded(), filesToSave(), ownerBlocks() (+22 more)

### Community 227 - "GetImageRow"
Cohesion: 0.14
Nodes (14): newDisplayFixture(), TestDisplayFollowsImage(), TestDisplayLiveState(), TestDisplayPick(), TestDisplayPublic(), loadSettings(), saveSettings(), TestSettingsFile() (+6 more)

### Community 232 - "run:player"
Cohesion: 0.67
Nodes (3): cmds, desc, run:player

### Community 233 - "run:test"
Cohesion: 0.67
Nodes (3): cmds, desc, run:test

### Community 244 - "deploy:update"
Cohesion: 0.50
Nodes (4): cmds, desc, prompt, deploy:update

### Community 250 - "prepare"
Cohesion: 0.67
Nodes (3): cmds, internal, prepare

### Community 251 - "release"
Cohesion: 0.67
Nodes (3): cmds, desc, release

### Community 252 - "run"
Cohesion: 0.67
Nodes (3): cmds, desc, run

### Community 253 - "run:test-player"
Cohesion: 0.67
Nodes (3): cmds, desc, run:test-player

## Knowledge Gaps
- **46 isolated node(s):** `npx`, `@playwright/mcp`, `DATA_DIR`, `gm-session-manager`, `testEnv` (+41 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 634 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **67 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Path()` connect `newTestEnv` to `compendium_templ.go`, `starterEnv`, `popover_templ.go`, `viewerCampaign`, `Queries`, `IfElse`, `SheetView`, `Button`, `tabs_templ.go`, `GetImageRow`, `WizardView`, `github.com/a-h/templ.Attributes`, `CombatantView`, `TestBringBackAccept`, `deathFix`, `NullID`, `Import`, `Campaign`, `github.com/a-h/templ.Component`, `Attachment`, `.source`, `testing.T`, `alert_templ.go`, `Sheet`, `.reports`, `net/url.Values`, `github.com/gin-gonic/gin.Context`, `Viewer`, `Entity`, `.resolvePick`, `ParseWiki`, `.renderCompendium`, `Player`, `.deleteUnused`, `HandoffPanel`, `GetImageRow`, `Who`, `newPlayerEnv`, `TestNewCharacterFromGM`, `ImportView`, `writer`, `homeFile`, `CampaignSources`, `net/http/httptest.ResponseRecorder`?**
  _High betweenness centrality (0.057) - this node is a cross-community bridge._
- **Are the 3 inferred relationships involving `Path()` (e.g. with `TestPath()` and `TestPathPanicsOnWrongIDCount()`) actually correct?**
  _`Path()` has 3 INFERRED edges - model-reasoned connections that need verification._
- **What connects `npx`, `@playwright/mcp`, `DATA_DIR` to the rest of the system?**
  _46 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `compendium_templ.go` be split into smaller, more focused modules?**
  _Cohesion score 0.14295054307708532 - nodes in this community are weakly interconnected._
- **Why does `Values Go and JS share` connect `testing.T` to `newTestEnv`, `Command`, `notes.js`, `.source`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `EffectEnd` be split into smaller, more focused modules?**
  _Cohesion score 0.03506311360448808 - nodes in this community are weakly interconnected._
- **Why does `routePath()` connect `notes.js` to `testing.T`, `notes.js`, `BlockEditor`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._