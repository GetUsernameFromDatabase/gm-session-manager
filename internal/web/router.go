// Package web holds the HTTP handlers, templ components and static assets.
package web

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"gm-session-manager/internal/auth"
	"gm-session-manager/internal/hub"
	"gm-session-manager/internal/route"
	"gm-session-manager/internal/web/core"
	"gm-session-manager/internal/web/views"
)

// UnstampedVersion is main.version in a plain go build (task run); the GM footer shows the commit
// Go recorded instead.
const UnstampedVersion = "dev"

// App is the web layer: the router and the websocket hub it renders for.
type App struct {
	*core.App
	imports   csvImports
	homeFiles homeFiles
	reqs      reqLog
	fiveTools fiveToolsJob
	state     appState
	handoffMu sync.Mutex
	handoff   *handoff
	// handoffIPsFn replaces the network detection in tests.
	handoffIPsFn func() []net.IP
	// handoffTTL and handoffLinger are the handoff timings; tests shorten them.
	handoffTTL, handoffLinger time.Duration
}

// New builds the app. The hub renders fragments through the app.
func New(d core.Deps) *App {
	a := &App{
		App:           &core.App{Deps: d},
		handoffTTL:    defaultHandoffTTL,
		handoffLinger: defaultHandoffLinger,
	}
	a.Hub = hub.New(a)
	a.GMLayout = a.gmLayout
	a.imports.dir = filepath.Join(d.DataDir, ImportsDir)
	if err := a.imports.load(); err != nil {
		slog.Error("load unfinished imports", "err", err)
	}
	return a
}

// gmLayout adds what only the GM's frame shows: join requests, update status
// and stale books ([core.App.GMLayout]).
func (a *App) gmLayout(l *views.Layout) {
	l.Requests = a.pendingViews()
	if l.CampaignID != 0 {
		// A failure leaves the marker empty: the live view fills it in again.
		l.Display, _ = a.displayView(context.Background(), l.CampaignID)
		l.Display.CampaignID = l.CampaignID
	}
	l.Version = a.Version
	l.UpdateStatus, l.UpdateDetail = a.updateStatus()
	if l.Version == UnstampedVersion {
		l.Version = appBuild()
	}
	// While an import runs, it is downloading them already.
	if !a.fiveTools.get().Running {
		var st settings
		st, l.StaleBooks = a.state.get()
		l.AutoRedownload = st.FiveToolsAutoRedownload
	}
}

// Close disconnects all websockets.
func (a *App) Close() {
	a.stopHandoff()
	a.Hub.Close()
}

// Router builds the HTTP handler with session middleware on every route.
func (a *App) Router() *gin.Engine {
	useValidateTag()

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	// Never derive the client address from forwarding headers. Admin
	// detection reads RemoteAddr directly regardless; this keeps ClientIP()
	// honest too.
	if err := r.SetTrustedProxies(nil); err != nil {
		panic(err) // nil is always a valid proxy list
	}
	r.Use(securityHeaders, sameOriginOnly(http.NewCrossOriginProtection()))
	a.mountAssets(r)
	r.Use(a.Auth.Middleware(), a.recordRequest, core.CollectHeld)
	if a.Player {
		r.Use(a.homeSources)
	}

	gm := auth.RequireAdmin(a.GMOnly)

	att := r.Group(route.Attachment)
	block := r.Group(route.Block)
	camp := r.Group(route.Campaign)
	campComp := camp.Group(route.Compendium, a.compendiumCampaign)
	ch := r.Group(route.Character)
	comp := r.Group(route.Compendium, a.compendiumWhole)
	ent := r.Group(route.Entity)
	img := r.Group(route.Image)
	note := r.Group(route.Note)

	// Within each section: sorted by full path, then GET before POST.

	// Joining.
	// The player app has no admin login and no table to join.
	r.GET(route.Home, a.H(a.home))
	r.GET(route.AdminLogin, a.notPlayerApp, a.adminLoginForm)
	r.POST(route.AdminLogin, a.notPlayerApp, a.H(a.adminLogin))
	r.GET(route.AppDownload, a.H(a.appDownload))
	r.GET(route.AtHome, a.H(a.homePage))
	r.POST(route.AtHome, a.H(a.homeImport))
	r.POST(route.AtHomePlay, a.onlyPlayerApp, a.H(a.homePlay))
	r.POST(route.AtHomeMakeCopy, a.onlyPlayerApp, a.H(a.homeMakeCopy))
	r.POST(route.AtHomeFallback, a.onlyPlayerApp, a.H(a.homeFallback))
	r.POST(route.AtHomeNew, a.onlyPlayerApp, a.H(a.homeNew))
	r.POST(route.AtHomeStarterRemove, a.onlyPlayerApp, a.H(a.homeStarterRemove))
	r.POST(route.AtHomeBringBack, a.onlyPlayerApp, a.H(a.homeBringBackCheck))
	r.GET(route.AtHomeBringBack, a.onlyPlayerApp, a.H(a.homeBringBack))
	r.POST(route.AtHomeSendPhone, a.onlyPlayerApp, a.H(a.handoffSend))
	r.POST(route.AtHomeReceive, a.onlyPlayerApp, a.H(a.handoffReceive))
	r.GET(route.AtHomeHandoff, a.onlyPlayerApp, a.H(a.handoffPanel))
	r.POST(route.AtHomeHandoffStop, a.onlyPlayerApp, a.H(a.handoffStopRoute))
	r.POST(route.Feedback, a.H(a.sendFeedback))
	r.GET(route.FeedbackDownload, gm, a.H(a.feedbackDownload))
	r.POST(route.FeedbackRead, gm, a.H(a.feedbackRead))
	r.GET(route.Join, a.notPlayerApp, a.H(a.joinCampaigns))
	r.GET(route.JoinQR, a.notPlayerApp, a.H(a.joinQR))
	r.GET(route.JoinCampaign, a.notPlayerApp, a.joinCharacters)
	r.POST(route.JoinClaim, a.notPlayerApp, a.H(a.joinClaim))
	r.POST(route.JoinCreate, a.notPlayerApp, a.H(a.joinCreate))
	r.POST(route.JoinNewCharacter, a.notPlayerApp, a.H(a.joinNewCharacter))
	r.GET(route.JoinStarter, a.notPlayerApp, a.H(a.joinStarter))
	r.GET(route.Live, a.H(a.liveHTML))
	r.POST(route.Logout, a.H(a.logout))
	r.POST(route.RequestsComplete, a.H(a.completeRequest))
	r.GET(route.WS, a.websocket)

	// Campaigns.
	r.POST(route.Campaigns, gm, a.H(a.createCampaign))
	camp.GET("", gm, a.H(a.campaignOverview))
	camp.POST(route.Delete, gm, a.H(a.deleteCampaign))
	camp.GET(route.HomeFile, gm, a.H(a.homeFilePage))
	camp.GET(route.NewCharacter, gm, a.H(a.newCharacterDialog))
	camp.POST(route.NewCharacter, gm, a.H(a.newCharacterUpload))
	camp.POST(route.HomeFile+route.Accept, gm, a.H(a.homeFileAccept))
	camp.POST(route.HomeFile+route.Reject, gm, a.H(a.homeFileReject))
	camp.GET(route.EffectSpell, a.H(a.effectSpell))
	camp.POST(route.EffectPresetsDel, a.H(a.deleteEffectPreset))
	camp.GET(route.Export, gm, a.H(a.exportCampaign))
	camp.POST(route.OpenJoin, gm, a.H(a.toggleOpenJoin))
	camp.POST(route.Rename, gm, a.H(a.renameCampaign))
	camp.POST(route.RequestDecision, gm, a.decideRequest)
	camp.POST(route.RequestsDecision, gm, a.decideAll)
	camp.POST(route.Sources, a.sourcesAdmin(gm), a.H(a.campaignSourcesSet))
	camp.GET(route.Starter, gm, a.H(a.campaignStarter))
	camp.GET(route.Switcher, a.H(a.switcher))
	r.POST(route.SessionKick, gm, a.H(a.kick))

	// Characters.
	ch.GET("", a.H(a.characterPage))
	ch.GET(route.BringBack, a.H(a.bringBackDialog))
	ch.POST(route.BringBack, a.H(a.bringBackUpload))
	ch.GET(route.Builder, a.H(a.commandBuilder))
	ch.POST(route.Cmd, a.H(a.characterCommand))
	ch.GET(route.Complete, a.H(a.commandCompletions))
	ch.POST(route.Copy, gm, a.H(a.copyCharacter))
	ch.GET(route.Create, a.wizardStart)
	ch.GET(route.CreateStep, a.H(a.wizardPage))
	ch.POST(route.CreateStep, a.H(a.wizardSave))
	ch.POST(route.CreateStepChange, a.H(a.wizardChange))
	ch.POST(route.Delete, gm, a.H(a.deleteCharacter))
	ch.POST(route.Effect, a.H(a.characterEffect))
	ch.GET(route.Download, gm, a.H(a.downloadCharacter))
	ch.POST(route.Images, a.H(a.addCharacterLook))
	ch.POST(route.ImageAction, a.H(a.characterLook))
	ch.GET(route.Levelup, a.H(a.levelUpForm))
	ch.POST(route.Levelup, a.H(a.levelUp))
	ch.POST(route.LevelupRevert, a.H(a.revertLevelUp))
	ch.GET(route.Picks, a.H(a.builderPicks))
	ch.POST(route.Remove, a.H(a.removeCharacter))
	ch.POST(route.Restore, gm, a.H(a.restoreCharacter))
	ch.GET(route.SourcesPreview, a.H(a.sourcePreview))
	ch.GET(route.Subclass, a.H(a.subclassChangeForm))
	ch.POST(route.Subclass, a.H(a.changeSubclass))
	ch.GET(route.TakeHome, a.H(a.takeHomeDialog))
	ch.POST(route.TakeHome, a.H(a.takeHome))
	r.POST(route.ConditionDelete, a.H(a.deleteCondition))

	// Combat.
	camp.GET(route.Combat, a.H(a.combatPage))
	camp.POST(route.Encounters, gm, a.H(a.createEncounter))
	r.POST(route.CombatantAction, gm, a.H(a.combatantAction))
	r.POST(route.EncounterAction, gm, a.H(a.encounterAction))
	r.POST(route.EncounterCombatants, gm, a.H(a.addCombatant))

	// Notes.
	att.GET("", a.attachment)
	block.POST(route.Access, a.H(a.blockAccess))
	block.POST(route.Attachments, a.uploadAttachment)
	block.POST(route.Delete, a.H(a.deleteBlock))
	block.GET(route.Doc, a.H(a.blockDoc))
	block.POST(route.Move, a.H(a.moveBlock))
	block.POST(route.Snapshot, a.H(a.blockSnapshot))
	block.GET(route.Steps, a.H(a.blockSteps))
	block.POST(route.Steps, a.H(a.submitSteps))
	camp.GET(route.Links, a.H(a.linkSuggestions))
	camp.GET(route.Notes, a.H(a.notesPage))
	camp.POST(route.Notes, a.H(a.createNote))
	note.GET("", a.H(a.notePage))
	note.POST(route.Blocks, a.H(a.addBlock))
	note.POST(route.Delete, a.H(a.deleteNote))
	note.POST(route.Rename, a.H(a.renameNote))

	// NPCs.
	camp.GET(route.Entities, a.H(a.entitiesPage))
	camp.POST(route.Entities, gm, a.H(a.createEntity))
	ent.GET("", a.H(a.entityPage))
	ent.POST(route.Rename, gm, a.H(a.renameEntity))
	ent.POST(route.Reveal, gm, a.H(a.revealEntity))
	ent.POST(route.Fields, gm, a.H(a.addEntityField))
	ent.POST(route.FieldsText, gm, a.H(a.setEntityFieldText))
	ent.POST(route.FieldsReveal, gm, a.H(a.revealEntityField))
	ent.POST(route.FieldsRemove, gm, a.H(a.removeEntityField))
	ent.POST(route.Delete, gm, a.H(a.deleteEntity))
	ent.POST(route.Images, gm, a.H(a.addEntityLook))
	ent.POST(route.ImageAction, gm, a.H(a.entityLook))
	ent.POST(route.Link, gm, a.H(a.linkEntity))

	// Images and the display window.
	att.POST(route.ToImage, gm, a.H(a.attachmentToImage))
	// The display window is public: the GM's pick is a reveal to the table.
	camp.GET(route.Display, a.H(a.displayPage))
	camp.POST(route.Display, gm, a.H(a.setDisplayPick))
	camp.GET(route.Display+route.Picture, a.H(a.displayPicture))
	camp.GET(route.Images, gm, a.H(a.imagesPage))
	camp.POST(route.Images, gm, a.H(a.createImage))
	camp.GET(route.ImagesImport, gm, a.importUploadPage)
	camp.POST(route.ImagesImport, gm, a.importUpload)
	camp.GET(route.ImagesImportReview, gm, a.H(a.importReviewPage))
	camp.POST(route.ImagesImportReview, gm, a.H(a.importCommit))
	camp.POST(route.ImagesImportLink, gm, a.H(a.importLink))
	camp.POST(route.ImagesImportState, gm, a.H(a.importState))
	camp.POST(route.ImagesImportDiscard, gm, a.H(a.importDiscard))
	camp.GET(route.ImagesNew, gm, a.H(a.newImagePage))
	img.GET("", a.H(a.imagePage))
	img.POST("", gm, a.H(a.updateImage))
	img.POST(route.Delete, gm, a.H(a.deleteImage))
	img.GET(route.File, a.H(a.imageFile))
	img.POST(route.Npc, gm, a.H(a.imageToEntity))

	// Files: every campaign's, and each campaign's alone.
	for _, base := range []string{route.Files, route.CampaignFiles} {
		r.GET(base, gm, a.H(a.filesPage))
		r.POST(base+route.DeleteUnused, gm, a.H(a.deleteUnusedFiles))
		r.POST(base+route.AttachmentDelete, gm, a.H(a.deleteFile))
	}

	// Compendium: the whole one, and each campaign's (its sources and
	// homebrew), with the same pages under both.
	a.compendiumRoutes(comp, gm)
	a.compendiumRoutes(campComp, gm)

	r.NoRoute(
		func(c *gin.Context) { a.Fail(c, http.StatusNotFound, "There is no page at this address.") },
	)
	return r
}

var validateTagOnce sync.Once

// useValidateTag makes gin's binding read `validate` struct tags, the same
// tag every other struct in the project uses, instead of gin's `binding`.
func useValidateTag() {
	validateTagOnce.Do(func() {
		v, ok := binding.Validator.Engine().(*validator.Validate)
		if !ok {
			// Without this, `validate` tags would be silently ignored.
			panic("gin binding validator is not go-playground/validator")
		}
		v.SetTagName("validate")
	})
}

// sameOriginOnly refuses state-changing requests sent by other sites. The
// host's browser is admin without a cookie, so SameSite cannot protect it.
func sameOriginOnly(cop *http.CrossOriginProtection) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := cop.Check(c.Request); err != nil {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		c.Next()
	}
}

// contentSecurityPolicy: scripts need 'unsafe-inline' (about 40 inline handlers)
// and 'unsafe-eval' (htmx runs hx-on through new Function); nonces cannot cover
// handler attributes. Styles need 'unsafe-inline' (shadcn style= attributes,
// <style> injected by htmx and TipTap). Images may come from https hosts
// (compendium portraits) and blob: (upload previews). The websocket and fetch
// calls are same-origin.
const contentSecurityPolicy = "default-src 'self'; " +
	"script-src 'self' 'unsafe-inline' 'unsafe-eval'; " +
	"style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob: https:; " +
	"connect-src 'self'; " +
	"font-src 'self'; " +
	"object-src 'none'; " +
	"base-uri 'self'; " +
	"form-action 'self'; " +
	"frame-ancestors 'none'"

// securityHeaders applies to every response. Pages only load scripts and
// styles from this host; attachments get stricter headers of their own.
func securityHeaders(c *gin.Context) {
	h := c.Writer.Header()
	h.Set("Content-Security-Policy", contentSecurityPolicy)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("X-Frame-Options", "DENY")
	c.Next()
}
