package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/nicholasjackson/tcgreplay/internal/importreports"
	"github.com/nicholasjackson/tcgreplay/internal/savedgames"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/oauth2"

	"github.com/nicholasjackson/tcgreplay/internal/cacheadmin"
	"github.com/nicholasjackson/tcgreplay/internal/cards"
	"github.com/nicholasjackson/tcgreplay/internal/game"
	"github.com/nicholasjackson/tcgreplay/internal/hostauth"
	"github.com/nicholasjackson/tcgreplay/internal/mcpserver"
	"github.com/nicholasjackson/tcgreplay/internal/observe"
	"github.com/nicholasjackson/tcgreplay/internal/site"
	"github.com/nicholasjackson/tcgreplay/internal/spaces"
	"github.com/nicholasjackson/tcgreplay/internal/state"
	"github.com/nicholasjackson/tcgreplay/internal/telemetry"
	"github.com/nicholasjackson/tcgreplay/internal/usergames"
	"github.com/nicholasjackson/tcgreplay/internal/webanalytics"
	"github.com/nicholasjackson/tcgreplay/internal/webui"
)

// mcpSessionTimeout closes MCP sessions that have been idle this long, so
// abandoned sessions do not pile up, while still covering a long review
// with idle gaps.
const mcpSessionTimeout = 4 * time.Hour

// hostedListen resolves the listen address: the flag if set, else the port
// the platform assigns in $PORT, else :8080.
func hostedListen(flagValue string) string {
	if flagValue != "" {
		return flagValue
	}
	if p := os.Getenv("PORT"); p != "" {
		return ":" + p
	}
	return ":8080"
}

// hostedPublicURL parses and validates the public address the playmat is
// reached at. It must be an http or https URL with a host and no path,
// query or fragment; a trailing slash is dropped. With no address it
// falls back to http://localhost:<port of listen> and logs a warning.
func hostedPublicURL(raw, listen string) (*url.URL, error) {
	if raw == "" {
		port := "8080"
		if _, p, err := net.SplitHostPort(listen); err == nil && p != "" {
			port = p
		}
		u := &url.URL{Scheme: "http", Host: "localhost:" + port}
		log.Printf("warning: no public URL set (-public-url or TCGREPLAY_PUBLIC_URL); using %s", u)
		return u, nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("public URL %q: %v", raw, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("public URL %q: scheme must be http or https", raw)
	}
	if u.Host == "" {
		return nil, fmt.Errorf("public URL %q: no host", raw)
	}
	if (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return nil, fmt.Errorf("public URL %q: must be a scheme and host only, with no path, query or fragment", raw)
	}
	return &url.URL{Scheme: u.Scheme, Host: u.Host}, nil
}

// envInt reads a whole-number setting from the environment, falling back
// to def when it is unset or not a number (which is logged).
func envInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		log.Printf("warning: %s=%q is not a whole number; using %d", key, v, def)
		return def
	}
	return n
}

// envDuration reads a duration setting (Go syntax, e.g. 2m or 1h; "0"
// for none) from the environment, falling back to def when it is unset.
// An invalid or negative value is an error.
func envDuration(key string, def time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		return def, fmt.Errorf("%s: invalid duration %q (use e.g. 2m, 60m or 1h; 0 to never drop)", key, v)
	}
	return d, nil
}

// hostedAuth builds the sign-in service from the settings: the Google
// client ID (flag or TCGREPLAY_GOOGLE_CLIENT_ID), the secret (only from
// TCGREPLAY_GOOGLE_CLIENT_SECRET, so it never shows in a process listing),
// the signing key that keeps sign-ins across restarts (only from
// TCGREPLAY_SIGNING_KEY, for the same reason), the request limit and the
// public URL, and the cache admins (TCGREPLAY_ADMINS, a comma-separated
// list of Google account emails). places keeps the user cap (nil for
// none); rec records sign-ins and refusals. Hosted mode must not run open,
// so missing credentials are an error. google is Google's endpoints; the
// zero value means the real Google. Calls to Google go through tel's
// tracing client (nil tel: untraced).
func hostedAuth(c config, public *url.URL, google oauth2.Endpoint, places hostauth.Places, rec *telemetry.Recorder, tel *observe.Telemetry) (*hostauth.Auth, error) {
	secret := os.Getenv("TCGREPLAY_GOOGLE_CLIENT_SECRET")
	if c.googleClientID == "" || secret == "" {
		return nil, errors.New("hosted mode needs Google sign-in: set TCGREPLAY_GOOGLE_CLIENT_ID and TCGREPLAY_GOOGLE_CLIENT_SECRET")
	}
	// The parse error names the entry and the rule, never the value.
	accounts, err := hostauth.ParsePasswordAccounts(c.passwordAccounts)
	if err != nil {
		return nil, fmt.Errorf("TCGREPLAY_PASSWORD_ACCOUNTS: %v", err)
	}
	return hostauth.New(hostauth.Config{
		Public:           public,
		GoogleClientID:   c.googleClientID,
		GoogleSecret:     secret,
		SigningKey:       os.Getenv("TCGREPLAY_SIGNING_KEY"),
		RateLimit:        c.rateLimit,
		Places:           places,
		Google:           google,
		Admins:           strings.Split(os.Getenv("TCGREPLAY_ADMINS"), ","),
		Recorder:         rec,
		HTTPClient:       tel.Client(nil),
		PasswordAccounts: accounts,
	})
}

// passwordAccountsText describes the password accounts for the start-up
// log: how many, never who.
func passwordAccountsText(n int) string {
	switch n {
	case 0:
		return "no password accounts (TCGREPLAY_PASSWORD_ACCOUNTS)"
	case 1:
		return "1 password account"
	}
	return fmt.Sprintf("%d password accounts", n)
}

// hostedRecorder builds hosted mode's recorder: one JSON record per line
// on standard output (c.events in tests), naming players by an ID keyed
// with TCGREPLAY_PLAYER_ID_KEY. The key is read only from the environment,
// so it never shows in a process listing, and it is required: without the
// same key on every start, a player's ID would change on every redeploy.
func hostedRecorder(c config) (*telemetry.Recorder, error) {
	ids, err := telemetry.NewIDs(os.Getenv("TCGREPLAY_PLAYER_ID_KEY"))
	if err != nil {
		return nil, fmt.Errorf("hosted mode needs a player-ID key: set TCGREPLAY_PLAYER_ID_KEY to a secret of at least %d characters (for example from openssl rand -base64 48)", telemetry.MinKey)
	}
	w := c.events
	if w == nil {
		w = os.Stdout
	}
	return telemetry.NewRecorder(w, ids, c.now), nil
}

// adminText describes the cache admins for the start-up log: how many,
// never who.
func adminText(n int) string {
	if n == 0 {
		return "no cache admins (TCGREPLAY_ADMINS)"
	}
	return fmt.Sprintf("%d cache admins", n)
}

// hostedAdmin builds the admin page's service over the card catalogue
// and, when the shared store is on, the image cache. Admins are named by
// rec's player IDs, and their actions recorded through it. The caller
// runs it.
func hostedAdmin(cat cacheadmin.Catalog, images *cards.ImageCache, rec *telemetry.Recorder) *cacheadmin.Service {
	svc := &cacheadmin.Service{Catalog: cat, Recorder: rec}
	if rec != nil {
		svc.PlayerID = rec.ID
	}
	// A nil *ImageCache in the interface would not be nil.
	if images != nil {
		svc.Images = images
	}
	return svc
}

// signInText describes, for the start-up log, whether sign-ins outlast a
// restart.
func signInText() string {
	if os.Getenv("TCGREPLAY_SIGNING_KEY") == "" {
		return "Google sign-in (ends on restart: no TCGREPLAY_SIGNING_KEY)"
	}
	return "Google sign-in (kept across restarts)"
}

// openAIChallengePath is where OpenAI checks a plugin's domain for its
// verification token.
const openAIChallengePath = "/.well-known/openai-apps-challenge"

// openAIChallengeHandler answers OpenAI's domain verification: exactly
// token, as plain text with no newline, to anyone, never cached. With no
// token it is not found (a plain 404, not the website's page).
func openAIChallengeHandler(token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token == "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, token)
	})
}

// challengeText describes the OpenAI domain token for the start-up log:
// whether it is set, never its value.
func challengeText(token string) string {
	if token == "" {
		return "no OpenAI domain token (TCGREPLAY_OPENAI_CHALLENGE)"
	}
	return "OpenAI domain token set"
}

// idleText describes the idle setting for the start-up log.
func idleText(d time.Duration) string {
	if d <= 0 {
		return "idle games never dropped"
	}
	return fmt.Sprintf("idle games dropped after %s", d)
}

// hostedHandler serves the hosted playmat's routes, with a's sign-in in
// front:
//   - a's own routes (metadata, client registration, authorize, token,
//     Google's callback, /healthz) are open;
//   - /.well-known/openai-apps-challenge is open: it answers OpenAI's
//     domain verification with challenge, exactly, as plain text, and is
//     not found when challenge is empty (see openAIChallengeHandler);
//   - /mcp serves MCP over Streamable HTTP, every session sharing srv, and
//     needs an access token;
//   - /admin is the card sets and images admin page, admin, for admins only (see
//     hostauth.RequireAdmin);
//   - the board page is at /board and needs a session. It goes through
//     reg's front door to the signed-in account's own board, which still
//     sees itself at /. /board/ redirects to /board;
//   - the board's own files (/assets/), live connection (/ws) and card
//     lookups (/api/) stay at the root, where the built board asks for
//     them, behind the same session;
//   - every other path is the public website (package site): no sign-in,
//     no cookies.
//
// counted wraps the pages people read, the website and the board page,
// and nothing else: with visitor analytics on it adds Cloudflare's beacon
// to them (see hostedAnalytics); otherwise it is the identity.
//
// tel carries each MCP request's trace into its tool calls (nil: none).
func hostedHandler(srv *mcp.Server, reg *usergames.Registry, a *hostauth.Auth, admin *cacheadmin.Service, counted func(http.Handler) http.Handler, challenge string, tel *observe.Telemetry) http.Handler {
	mux := http.NewServeMux()
	a.Routes(mux)
	mux.Handle("GET "+openAIChallengePath, openAIChallengeHandler(challenge))
	mux.Handle("/mcp", a.RequireToken(tel.CarryContext(mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv }, &mcp.StreamableHTTPOptions{
		SessionTimeout: mcpSessionTimeout,
		// Hosted mode is public; the request's Host is the proxy's business.
		DisableLocalhostProtection: true,
	}))))
	adminPage := a.RequireAdmin(admin.Handler())
	mux.Handle("/admin", adminPage)
	mux.Handle("/admin/", adminPage)
	board := reg.Board()
	// The rewrite sits inside RequireSession so a signed-out page load
	// returns to /board?…, not to /. counted sits outside it, so the
	// sign-in redirect passes through untouched.
	mux.Handle("GET /board", counted(a.RequireSession(atRoot(board))))
	mux.Handle("GET /board/{$}", toBoard())
	session := a.RequireSession(board)
	mux.Handle("/assets/", session)
	mux.Handle("/ws", session)
	mux.Handle("/api/", session)
	mux.Handle("/", counted(site.Handler()))
	return mux
}

// atRoot hands next the request with its path set to /, keeping the
// query, so the board's server and front door see their page load at the
// root (with its ?board= handle) when the page is served at /board.
func atRoot(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/"
		r2.URL.RawPath = ""
		next.ServeHTTP(w, r2)
	})
}

// toBoard redirects /board/ to /board, keeping the query.
func toBoard() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		target := "/board"
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, target, http.StatusMovedPermanently)
	})
}

// newHosted builds the per-account game registry, the sign-in service and
// the MCP server for hosted mode. Each signed-in account gets its own game
// manager (sharing one card database) and its own board server; every
// tool call acts on the caller's game, and its board link names the
// caller's own board on the public URL, from which the board also accepts
// live connections. The registry keeps the user cap, so a place follows
// activity. Every MCP request and board action counts against its
// account's request limit, and tool calls, board actions and board page
// loads count as the account's activity. src is the card catalogue every
// account's games pin their snapshots from (a *catalog.Loader); images,
// when not nil, is where every board loads card images from (see
// hostedImages). google is as for hostedAuth.
func newHosted(c config, src game.CardSource, images *cards.ImageCache, public *url.URL, google oauth2.Endpoint, tel *observe.Telemetry) (*usergames.Registry, *mcp.Server, *hostauth.Auth, error) {
	human := state.Seat(c.seat).Other()
	rec, err := hostedRecorder(c)
	if err != nil {
		return nil, nil, nil, err
	}
	var reg *usergames.Registry
	var a *hostauth.Auth // set below, before any board is built
	// Failed imports the player agrees to send are kept in a private
	// prefix of the shared store, so only with it.
	var reports *importreports.Service
	if images != nil && images.Spaces != nil {
		reports = &importreports.Service{Store: images.Spaces, Now: c.now}
		log.Printf("import reports: kept in the shared store under %s for %s, with the player's agreement", importreports.Prefix, humanDays(importreports.DefaultKeep))
	} else {
		log.Printf("import reports: off (no shared store)")
	}
	// Saved games are kept privately per player in the shared store, so
	// only with it.
	var saved *savedgames.Service
	if images != nil && images.Spaces != nil {
		saved = &savedgames.Service{Store: images.Spaces, Now: c.now}
		log.Printf("saved games: kept privately per player in the shared store under %s for 12 months after last use", savedgames.Prefix)
	} else {
		log.Printf("saved games: off (no shared store)")
	}
	reg = usergames.New(usergames.Config{
		NewManager: func() *game.Manager {
			m := game.NewManager(c.dataDir, src)
			m.Timing = c.timing
			return m
		},
		NewBoard: func(m *game.Manager) *webui.Server {
			ui := hostedBoard(m, human, public, reg.BoardLimit(a.BoardLimit), reg.BoardError, images)
			if tel.Enabled() {
				ui.Trace = func(ctx context.Context, verb string) (context.Context, func(error)) {
					acct, _ := hostauth.AccountFrom(ctx)
					return tel.BoardSpan(ctx, verb, rec.ID(acct.PlayerKey()))
				}
			}
			return ui
		},
		Public:   public,
		Idle:     c.idleTimeout,
		MaxUsers: c.maxUsers,
		Now:      c.now,
		Recorder: rec,
		Reports:  reports,
		Saved:    saved,
	})
	a, err = hostedAuth(c, public, google, reg, rec, tel)
	if err != nil {
		return nil, nil, nil, err
	}
	// BoardURL keeps the instructions' board-link line; each result's link
	// comes from Resolve.
	ms := &mcpserver.Server{ClaudeSeat: state.Seat(c.seat), Version: version, BoardURL: public.String() + "/board", Resolve: reg.ResolveMCP, ResolveQuiet: reg.ResolveMCPQuiet, Account: reg.AccountID}
	if reports != nil {
		ms.ReportImport = reg.ReportImport
	}
	if saved != nil {
		ms.SavedGames = reg.SavedGames
	}
	srv := ms.MCP()
	// One call, so tracing is outermost (the limit, the recorder and the
	// tools run inside each call's span) and the tool-call recorder runs
	// inside the rate limit: a later AddReceivingMiddleware call would wrap
	// outside it, and a refused request would be recorded as a tool call.
	srv.AddReceivingMiddleware(tel.MCPMiddleware(mcpCaller(rec)), a.MCPMiddleware(), reg.MCPMiddleware())
	if tel.Enabled() {
		// The tool-call counter's tool label is a closed set: these names.
		names, err := toolNames(srv)
		if err != nil {
			log.Printf("warning: telemetry export: tool names not read (%v); tool calls count as other", err)
		}
		tel.SetTools(names)
	}
	return reg, srv, a, nil
}

// toolNames lists the tools srv serves, over an in-memory session.
func toolNames(srv *mcp.Server) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	st, ct := mcp.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		return nil, err
	}
	defer ss.Close()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "tcgreplay-tools"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		return nil, err
	}
	defer cs.Close()
	var names []string
	for tool, err := range cs.Tools(ctx, nil) {
		if err != nil {
			return names, err
		}
		names = append(names, tool.Name)
	}
	return names, nil
}

// mcpCaller names an MCP request's player, by pseudonymous ID from the
// request's token, and its assistant, from its session's client name, for
// the tool call's span.
func mcpCaller(rec *telemetry.Recorder) func(mcp.Request) (string, string) {
	return func(req mcp.Request) (player, assistant string) {
		if extra := req.GetExtra(); extra != nil {
			if acct, ok := hostauth.AccountFromToken(extra.TokenInfo); ok {
				player = rec.ID(acct.PlayerKey())
			}
		}
		if s, ok := req.GetSession().(*mcp.ServerSession); ok && s != nil {
			if p := s.InitializeParams(); p != nil && p.ClientInfo != nil {
				assistant = mcpserver.AssistantName(p.ClientInfo.Name)
			}
		}
		return player, assistant
	}
}

// hostedBoard builds one account's board server: on the public address,
// with the account's request limit, telling onError of each failed board
// action, and loading card images through images when it is not nil.
func hostedBoard(m *game.Manager, human state.Seat, public *url.URL, limit func(context.Context) error, onError func(context.Context, string, error), images *cards.ImageCache) *webui.Server {
	ui := webui.New(m, human)
	ui.Public = public
	ui.Limit = limit
	ui.OnError = onError
	// A nil *ImageCache in the interface would not be nil.
	if images != nil {
		ui.Images = images
	}
	return ui
}

// hostedImages builds hosted mode's card image cache. With all four
// TCGREPLAY_SPACES_* settings present and the playmat online, card images
// are copied to the bucket under images/ and boards load them from its
// public (CDN) address; the caller runs the cache. It is nil otherwise,
// and boards load images from their sources. Partial or invalid settings
// are a warning, not an error: image copies are optional and must never
// stop play. With TCGREPLAY_SPACES_CDN_TOKEN set too, an admin's image
// clear also purges the bucket's CDN; the token is ignored without the
// image cache. Card data never comes from these settings: it is published
// separately (see -cardsets-url). Its calls to the card source, the bucket
// and the CDN go through tel's tracing clients (nil tel: untraced).
func hostedImages(c config, tel *observe.Telemetry) *cards.ImageCache {
	token := strings.TrimSpace(os.Getenv("TCGREPLAY_SPACES_CDN_TOKEN"))
	ignored := func() {
		if token != "" {
			log.Printf("card images: TCGREPLAY_SPACES_CDN_TOKEN ignored without the shared store")
		}
	}
	cfg, set, err := spaces.FromEnv(os.Getenv)
	switch {
	case !set:
		log.Printf("card images: not copied, loaded from their sources (no TCGREPLAY_SPACES_* settings)")
		ignored()
		return nil
	case err != nil:
		log.Printf("warning: card images: %s; loading images from their sources", strings.ReplaceAll(err.Error(), "\n", "; "))
		ignored()
		return nil
	case c.offline:
		log.Printf("card images: offline, shared store %s not used", cfg)
		ignored()
		return nil
	}
	cfg.HTTP = tel.Client(&http.Client{Timeout: 30 * time.Second})
	sc, err := spaces.New(cfg)
	if err != nil {
		log.Printf("warning: card images: %v; loading images from their sources", err)
		ignored()
		return nil
	}
	images := cards.NewImageCache(sc, cfg.PublicBase())
	images.HTTP = tel.Client(images.HTTP)
	if c.imageBase != "" {
		images.Source = c.imageBase
	}
	log.Printf("card images: copied from the card source to the shared store %s, served from %s/%s", cfg, images.Public, cards.ImagePrefix)
	if token != "" {
		cdn := spaces.NewCDN(cfg, token)
		if c.cdnAPI != "" {
			cdn.API = c.cdnAPI
		}
		cdn.HTTP = tel.Client(cdn.HTTP)
		images.CDN = cdn
		log.Printf("card images: CDN purge on clear: on")
	} else {
		log.Printf("card images: CDN purge on clear: off (no TCGREPLAY_SPACES_CDN_TOKEN)")
	}
	return images
}

// privacyDescribesCounting reports whether the embedded privacy page
// describes visitor counting; tests swap it, because the Go tests embed
// whatever website happens to be built.
var privacyDescribesCounting = site.DescribesVisitorCounting

// hostedAnalytics decides whether visitor counting is on and returns the
// wrapper for counted pages (the identity when it is off). Counting needs
// a well-formed TCGREPLAY_WEB_ANALYTICS_TOKEN and an embedded privacy page
// that describes it, and adds the beacon only for the public host. It logs
// whether counting is on, or off and why, never the token. A bad token is
// a warning, not an error: counting is optional and must never stop play.
func hostedAnalytics(c config, public *url.URL) func(http.Handler) http.Handler {
	wrap, status := webanalytics.Setup(webanalytics.Settings{
		Token:            c.webAnalyticsToken,
		Host:             public.Hostname(),
		PrivacyDescribes: privacyDescribesCounting(),
	})
	log.Print(status)
	return wrap
}

// hostedTelemetry starts sending to Grafana Cloud from the TCGREPLAY_GRAFANA_*
// settings (c.telemetry in tests). Export is optional and must never stop
// play: missing or bad settings leave it off, with a warning line for bad
// ones. With export on, the std log package's lines also go to Grafana,
// beside what it already writes to, starting with c.earlyLog (the lines
// logged before); the recorder's sink is set by the caller once the
// recorder exists. It returns the start-up line's export and usage
// history text, never naming the token.
func hostedTelemetry(ctx context.Context, c config) (*observe.Telemetry, string) {
	s := observe.SettingsFromEnv(os.Getenv)
	if c.telemetry != nil {
		s = *c.telemetry
	}
	s.Version, s.Now, s.Stderr = version, c.now, os.Stderr
	tel := observe.Start(ctx, s)
	if tel.Enabled() {
		w := tel.LogWriter()
		w.Write(c.earlyLog)
		log.SetOutput(io.MultiWriter(log.Writer(), w))
	}
	export, history := s.Status()
	for _, st := range []*string{&export, &history} {
		if strings.HasPrefix(*st, "warning: ") {
			log.Print(*st)
			*st = strings.TrimPrefix(*st, "warning: ")
		}
	}
	return tel, export + ", " + history
}

// hostedServeHandler is everything hosted mode serves: the router behind
// the moved-host guard, inside tel's tracing wrapper, so every request,
// moved-host redirects included, is a server span named by its route.
func hostedServeHandler(c config, tel *observe.Telemetry, moved movedHosts, public *url.URL, srv *mcp.Server, reg *usergames.Registry, a *hostauth.Auth, admin *cacheadmin.Service) http.Handler {
	return tel.Handler(movedGuard(moved, public, movedMCP(c, public), hostedHandler(srv, reg, a, admin, hostedAnalytics(c, public), c.openAIChallenge, tel)))
}

// runHosted serves MCP and the playmat over one plain-HTTP listener until
// ctx is done, for running in a container behind an HTTPS proxy.
func runHosted(ctx context.Context, c config) error {
	// Telemetry first, so every line logged from here on is sent too.
	tel, exportText := hostedTelemetry(ctx, c)
	defer tel.Shutdown(context.Background())
	go tel.Run(ctx)
	if c.idleErr != nil {
		return fmt.Errorf("hosted mode: %v", c.idleErr)
	}
	if c.idleTimeout < 0 {
		return fmt.Errorf("hosted mode: -idle-timeout %s: must not be negative", c.idleTimeout)
	}
	listen := hostedListen(c.listen)
	public, err := hostedPublicURL(c.publicURL, listen)
	if err != nil {
		return err
	}
	moved, err := parseMovedHosts(c.movedFrom, public)
	if err != nil {
		return err
	}
	images := hostedImages(c, tel)
	loader := newCatalog(c)
	loader.HTTP = tel.Client(loader.HTTP)
	reg, srv, a, err := newHosted(c, loader, images, public, oauth2.Endpoint{}, tel)
	if err != nil {
		return err
	}
	reg.Recorder().SetSink(tel.Sink())
	// Hosted starts with an empty disk on every deploy: wait (bounded) for
	// the published card sets before serving, so the first games do not
	// pin an empty catalogue.
	loader.Start(ctx, startupWait)
	go loader.Run(ctx)
	go reg.Run(ctx)
	if images != nil {
		go images.Run(ctx)
	}
	admin := hostedAdmin(loader, images, reg.Recorder())
	if r := reg.Reports(); r != nil {
		admin.Reports = r
		go r.Run(ctx)
	}
	if sv := reg.Saved(); sv != nil {
		go sv.Run(ctx)
	}
	go admin.Run(ctx)

	ln, err := net.Listen("tcp", listen)
	if err != nil {
		return err
	}
	log.Printf("tcgreplay %s hosted: listening on %s, public %s, %s, data %s, card sets %s (local copy in %s), claude plays %s, %s, %d requests a minute per account, %d users, %s, %s, %s, %s, %s, player IDs on, %s", version, ln.Addr(), public, movedText(moved), c.dataDir, c.cardsetsURL, c.cacheDir, c.seat, signInText(), c.rateLimit, c.maxUsers, idleText(c.idleTimeout), timingText(c.timing), adminText(a.AdminCount()), challengeText(c.openAIChallenge), passwordAccountsText(a.PasswordAccountCount()), exportText)
	// No WriteTimeout: MCP event streams and the board's websocket are long-lived.
	hs := &http.Server{Handler: hostedServeHandler(c, tel, moved, public, srv, reg, a, admin), ReadHeaderTimeout: 10 * time.Second}
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		hs.Shutdown(sctx)
	}()
	if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	// Let in-flight requests finish, and send what is queued (for at most
	// two seconds), before returning.
	<-stopped
	tel.Shutdown(context.Background())
	log.Printf("tcgreplay hosted: stopped")
	return nil
}

// humanDays renders a whole number of days, for the start-up log.
func humanDays(d time.Duration) string {
	return fmt.Sprintf("%d days", int(d/(24*time.Hour)))
}
