package httpserver

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/keller-cc/ihope/gameserver/internal/auth"
	"github.com/keller-cc/ihope/gameserver/internal/houzhang"
	"github.com/keller-cc/ihope/gameserver/internal/identity"
	"github.com/keller-cc/ihope/gameserver/internal/manila"
	"github.com/keller-cc/ihope/gameserver/internal/scores"
	"github.com/keller-cc/ihope/gameserver/internal/turnstile"
	"github.com/keller-cc/ihope/gameserver/internal/users"
)

type Server struct {
	jwtSecret          string
	jwtTTL             time.Duration
	adminToken         string
	cors               string
	webDist            string
	uploadDir          string
	idp                *identity.Client
	users              *users.Service
	scores             *scores.Service
	manilaStore        *manila.Store
	manilaMgr          *manila.Manager
	hzStore            *houzhang.Store
	hzMgr              *houzhang.Manager
	turnstileSiteKey   string
	turnstileSecretKey string
	upg                websocket.Upgrader
}

func New(jwtSecret string, jwtTTL time.Duration, adminToken, cors, webDist, uploadDir string, idp *identity.Client, userSvc *users.Service, scoreSvc *scores.Service, manilaStore *manila.Store, manilaMgr *manila.Manager, hzStore *houzhang.Store, hzMgr *houzhang.Manager) *Server {
	if jwtTTL <= 0 {
		jwtTTL = auth.DefaultAccessTTL
	}
	s := &Server{
		jwtSecret: jwtSecret, jwtTTL: jwtTTL, adminToken: strings.TrimSpace(adminToken), cors: cors, webDist: webDist,
		uploadDir: strings.TrimSpace(uploadDir),
		idp:       idp, users: userSvc, scores: scoreSvc, manilaStore: manilaStore, manilaMgr: manilaMgr, hzStore: hzStore, hzMgr: hzMgr,
	}
	s.upg = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool {
		return allowOrigin(cors, r.Header.Get("Origin")) != ""
	}}
	return s
}

func (s *Server) ConfigureTurnstile(siteKey, secretKey string) {
	s.turnstileSiteKey = strings.TrimSpace(siteKey)
	s.turnstileSecretKey = strings.TrimSpace(secretKey)
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/public/config", s.handlePublicConfig)
	mux.HandleFunc("POST /api/admin/session", s.handleAdminSession)
	mux.HandleFunc("POST /api/auth/ihope", s.handleIHopeLogin)
	mux.HandleFunc("GET /api/me", s.withAuth(s.handleMe))
	mux.HandleFunc("PATCH /api/me", s.withAuth(s.handlePatchMe))
	mux.HandleFunc("POST /api/me/avatar", s.withAuth(s.handleUploadAvatar))
	mux.HandleFunc("GET /media/", s.handleMedia)
	mux.HandleFunc("GET /api/games/dino/leaderboard", s.handleDinoLeaderboard)
	mux.HandleFunc("POST /api/games/dino/score", s.withAuth(s.handleDinoSubmitScore))
	mux.HandleFunc("GET /api/games/dino/me", s.withAuth(s.handleDinoMyBest))

	mux.HandleFunc("POST /api/games/manila/rooms", s.withAuth(s.handleManilaCreateRoom))
	mux.HandleFunc("GET /api/games/manila/rooms", s.withAuth(s.handleManilaListRooms))
	mux.HandleFunc("POST /api/games/manila/rooms/{code}/join", s.withAuth(s.handleManilaJoinRoom))
	mux.HandleFunc("GET /api/games/manila/rooms/{code}", s.withAuth(s.handleManilaGetRoom))
	mux.HandleFunc("GET /api/games/manila/history", s.withAuth(s.handleManilaMyHistory))
	mux.HandleFunc("GET /ws/games/manila/{roomId}", s.handleManilaWS)

	mux.HandleFunc("POST /api/games/houzhang/rooms", s.withAuth(s.handleHZCreateRoom))
	mux.HandleFunc("GET /api/games/houzhang/rooms", s.withAuth(s.handleHZListRooms))
	mux.HandleFunc("POST /api/games/houzhang/rooms/{code}/join", s.withAuth(s.handleHZJoinRoom))
	mux.HandleFunc("GET /api/games/houzhang/rooms/{code}", s.withAuth(s.handleHZGetRoom))
	mux.HandleFunc("GET /api/games/houzhang/history", s.withAuth(s.handleHZMyHistory))
	mux.HandleFunc("GET /ws/games/houzhang/{roomId}", s.handleHZWS)

	mux.HandleFunc("GET /api/admin/games/manila/rooms", s.withAdmin(s.handleAdminManilaListRooms))
	mux.HandleFunc("POST /api/admin/games/manila/rooms/{id}/end", s.withAdmin(s.handleAdminManilaEndRoom))
	mux.HandleFunc("GET /api/admin/games/manila/results", s.withAdmin(s.handleAdminManilaListResults))
	mux.HandleFunc("GET /api/admin/games/dino/leaderboard", s.withAdmin(s.handleAdminDinoLeaderboard))
	mux.HandleFunc("PUT /api/admin/games/dino/scores/{userId}", s.withAdmin(s.handleAdminDinoSetScore))
	mux.HandleFunc("DELETE /api/admin/games/dino/scores/{userId}", s.withAdmin(s.handleAdminDinoDeleteScores))
	mux.HandleFunc("GET /api/admin/games/houzhang/rooms", s.withAdmin(s.handleAdminHZListRooms))
	mux.HandleFunc("POST /api/admin/games/houzhang/rooms/{id}/end", s.withAdmin(s.handleAdminHZEndRoom))
	mux.HandleFunc("GET /api/admin/games/houzhang/results", s.withAdmin(s.handleAdminHZListResults))

	if s.webDist != "" {
		if st, err := os.Stat(s.webDist); err == nil && st.IsDir() {
			mux.Handle("/", spa(s.webDist))
		}
	}
	return cors(s.cors, mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handlePublicConfig(w http.ResponseWriter, _ *http.Request) {
	enabled := s.turnstileSecretKey != "" && s.turnstileSiteKey != ""
	writeJSON(w, http.StatusOK, map[string]any{
		"turnstile": map[string]any{
			"enabled": enabled,
			"siteKey": s.turnstileSiteKey,
		},
	})
}

func (s *Server) requireTurnstile(r *http.Request, token string) error {
	if s.turnstileSecretKey == "" || s.turnstileSiteKey == "" {
		return nil
	}
	return turnstile.Verify(s.turnstileSecretKey, token, clientIP(r))
}

func (s *Server) handleAdminSession(w http.ResponseWriter, r *http.Request) {
	if s.adminToken == "" {
		writeErr(w, http.StatusServiceUnavailable, "admin disabled")
		return
	}
	var body struct {
		TurnstileToken string `json:"turnstileToken"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	authz := r.Header.Get("Authorization")
	token := strings.TrimPrefix(authz, "Bearer ")
	ok := strings.HasPrefix(authz, "Bearer ") &&
		subtle.ConstantTimeCompare([]byte(token), []byte(s.adminToken)) == 1
	if !ok {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err := s.requireTurnstile(r, body.TurnstileToken); err != nil {
		if errors.Is(err, turnstile.ErrMissingToken) {
			writeErr(w, http.StatusBadRequest, "turnstile required")
			return
		}
		writeErr(w, http.StatusBadRequest, "turnstile failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "ok"})
}

func clientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	host, _, _ := strings.Cut(r.RemoteAddr, ":")
	if host != "" {
		return host
	}
	return r.RemoteAddr
}

func (s *Server) username(r *http.Request, userID string) (string, error) {
	return s.users.Username(r.Context(), userID)
}

func (s *Server) handleIHopeLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Ticket string `json:"ticket"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid json")
		return
	}
	ticket := strings.TrimSpace(body.Ticket)
	if ticket == "" {
		writeErr(w, 400, "missing ticket")
		return
	}
	grant, err := s.idp.ExchangeTicket(r.Context(), ticket)
	if err != nil {
		writeErr(w, 401, "invalid ticket")
		return
	}
	u, err := s.users.LoginWithIHope(r.Context(), grant)
	if err != nil {
		writeErr(w, 500, "login failed")
		return
	}
	token, err := auth.IssueToken(s.jwtSecret, u.ID, s.jwtTTL)
	if err != nil {
		writeErr(w, 500, "token failed")
		return
	}
	writeJSON(w, 200, map[string]any{"user": u, "token": token})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request, userID string) {
	u, err := s.users.Get(r.Context(), userID)
	if err != nil {
		writeErr(w, 401, "unauthorized")
		return
	}
	writeJSON(w, 200, u)
}

func (s *Server) handlePatchMe(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		Username *string `json:"username"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid json")
		return
	}
	if body.Username == nil {
		writeErr(w, 400, "username required")
		return
	}
	u, err := s.users.SetUsername(r.Context(), userID, *body.Username)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, u)
}

func (s *Server) handleUploadAvatar(w http.ResponseWriter, r *http.Request, userID string) {
	if s.uploadDir == "" {
		writeErr(w, 500, "upload disabled")
		return
	}
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		writeErr(w, 400, "文件过大")
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		writeErr(w, 400, "缺少文件")
		return
	}
	defer file.Close()
	ext := strings.ToLower(filepath.Ext(hdr.Filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif":
	default:
		writeErr(w, 400, "仅支持图片")
		return
	}
	dir := filepath.Join(s.uploadDir, "avatars")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		writeErr(w, 500, "无法保存头像")
		return
	}
	name := userID + ext
	dst := filepath.Join(dir, name)
	out, err := os.Create(dst)
	if err != nil {
		writeErr(w, 500, "无法保存头像")
		return
	}
	defer out.Close()
	if _, err := io.Copy(out, file); err != nil {
		writeErr(w, 500, "无法保存头像")
		return
	}
	u, err := s.users.SetAvatarURL(r.Context(), userID, "/media/avatars/"+name)
	if err != nil {
		writeErr(w, 500, "无法更新头像")
		return
	}
	writeJSON(w, 200, u)
}

func (s *Server) handleMedia(w http.ResponseWriter, r *http.Request) {
	if s.uploadDir == "" {
		http.NotFound(w, r)
		return
	}
	rel := strings.TrimPrefix(r.URL.Path, "/media/")
	full := filepath.Join(s.uploadDir, filepath.Clean(rel))
	root, err := filepath.Abs(s.uploadDir)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	abs, err := filepath.Abs(full)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	relToRoot, err := filepath.Rel(root, abs)
	if err != nil || strings.HasPrefix(relToRoot, "..") {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, abs)
}

func (s *Server) handleDinoLeaderboard(w http.ResponseWriter, r *http.Request) {
	list, err := s.scores.ListDinoLeaderboard(r.Context(), 20)
	if err != nil {
		writeErr(w, 500, "list failed")
		return
	}
	if list == nil {
		list = []scores.ScoreRow{}
	}
	writeJSON(w, 200, map[string]any{"scores": list})
}

func (s *Server) handleDinoSubmitScore(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		Score int `json:"score"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid json")
		return
	}
	name, err := s.username(r, userID)
	if err != nil {
		writeErr(w, 401, "user not found")
		return
	}
	best, improved, err := s.scores.SubmitDinoScore(r.Context(), userID, name, body.Score)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"best": best, "improved": improved, "score": body.Score})
}

func (s *Server) handleDinoMyBest(w http.ResponseWriter, r *http.Request, userID string) {
	best, err := s.scores.MyDinoBest(r.Context(), userID)
	if err != nil {
		writeErr(w, 500, "query failed")
		return
	}
	writeJSON(w, 200, map[string]any{"best": best})
}

func (s *Server) handleManilaCreateRoom(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		MaxPlayers int  `json:"maxPlayers"`
		Private    bool `json:"private"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	name, err := s.username(r, userID)
	if err != nil {
		writeErr(w, 401, "user not found")
		return
	}
	room, err := s.manilaMgr.Create(r.Context(), userID, name, body.MaxPlayers, body.Private)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, room.Public())
}

func (s *Server) handleManilaListRooms(w http.ResponseWriter, r *http.Request, userID string) {
	writeJSON(w, 200, map[string]any{"rooms": s.manilaMgr.ListLobby(userID)})
}

func (s *Server) handleManilaJoinRoom(w http.ResponseWriter, r *http.Request, userID string) {
	code := strings.ToLower(strings.TrimSpace(r.PathValue("code")))
	room := s.manilaMgr.GetByCode(code)
	if room == nil {
		writeErr(w, 404, "room not found")
		return
	}
	name, err := s.username(r, userID)
	if err != nil {
		writeErr(w, 401, "user not found")
		return
	}
	if err := room.Join(userID, name); err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	room.Broadcast()
	writeJSON(w, 200, room.PublicFor(userID))
}

func (s *Server) handleManilaGetRoom(w http.ResponseWriter, r *http.Request, userID string) {
	code := strings.ToLower(strings.TrimSpace(r.PathValue("code")))
	room := s.manilaMgr.GetByCode(code)
	if room == nil {
		writeErr(w, 404, "room not found")
		return
	}
	writeJSON(w, 200, room.PublicFor(userID))
}

func (s *Server) handleManilaMyHistory(w http.ResponseWriter, r *http.Request, userID string) {
	list, err := s.manilaStore.ListResultsForUser(r.Context(), userID, queryLimit(r, 30))
	if err != nil {
		writeErr(w, 500, "list failed")
		return
	}
	writeJSON(w, 200, map[string]any{"results": list})
}

func (s *Server) handleManilaWS(w http.ResponseWriter, r *http.Request) {
	s.serveWS(w, r, func(userID, roomID string) (joinWS, error) {
		room := s.manilaMgr.GetByID(roomID)
		if room == nil {
			room = s.manilaMgr.GetByCode(strings.ToLower(roomID))
		}
		if room == nil {
			return nil, errNotFound
		}
		name, err := s.users.Username(r.Context(), userID)
		if err != nil {
			return nil, err
		}
		_ = room.Join(userID, name)
		return manilaWS{room}, nil
	})
}

type joinWS interface {
	Subscribe(userID string) (<-chan []byte, func())
	Broadcast()
	Apply(userID string, msg map[string]any) error
}

type manilaWS struct{ r *manila.Room }

func (m manilaWS) Subscribe(userID string) (<-chan []byte, func()) { return m.r.Subscribe(userID) }
func (m manilaWS) Broadcast()                                      { m.r.Broadcast() }
func (m manilaWS) Apply(userID string, msg map[string]any) error {
	return m.r.ApplyAction(userID, msg)
}

type hzWS struct{ r *houzhang.Room }

func (m hzWS) Subscribe(userID string) (<-chan []byte, func()) { return m.r.Subscribe(userID) }
func (m hzWS) Broadcast()                                      { m.r.Broadcast() }
func (m hzWS) Apply(userID string, msg map[string]any) error   { return m.r.Apply(userID, msg) }

var errNotFound = errors.New("not found")

func (s *Server) serveWS(w http.ResponseWriter, r *http.Request, open func(userID, roomID string) (joinWS, error)) {
	token := r.URL.Query().Get("token")
	userID, err := auth.ParseToken(s.jwtSecret, token)
	if err != nil {
		writeErr(w, 401, "unauthorized")
		return
	}
	if _, err := s.users.Get(r.Context(), userID); err != nil {
		writeErr(w, 401, "unauthorized")
		return
	}
	room, err := open(userID, r.PathValue("roomId"))
	if err != nil {
		writeErr(w, 404, "room not found")
		return
	}
	conn, err := s.upg.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	ch, unsub := room.Subscribe(userID)
	defer unsub()
	room.Broadcast()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var msg map[string]any
			if err := json.Unmarshal(data, &msg); err != nil {
				continue
			}
			if typ, _ := msg["type"].(string); typ == "ping" {
				_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"pong"}`))
				continue
			}
			if err := room.Apply(userID, msg); err != nil {
				_ = conn.WriteMessage(websocket.TextMessage, manila.EncodeError(err.Error()))
			} else {
				room.Broadcast()
			}
		}
	}()
	for {
		select {
		case <-done:
			return
		case payload, ok := <-ch:
			if !ok {
				return
			}
			if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		}
	}
}

func (s *Server) handleHZCreateRoom(w http.ResponseWriter, r *http.Request, userID string) {
	var body struct {
		Private    bool `json:"private"`
		MaxPlayers int  `json:"maxPlayers"`
		Rounds     int  `json:"rounds"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	name, err := s.username(r, userID)
	if err != nil {
		writeErr(w, 401, "user not found")
		return
	}
	room, err := s.hzMgr.Create(r.Context(), userID, name, body.Private, body.MaxPlayers, body.Rounds)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 201, room.PublicFor(userID))
}
func (s *Server) handleHZListRooms(w http.ResponseWriter, r *http.Request, userID string) {
	writeJSON(w, 200, map[string]any{"rooms": s.hzMgr.ListLobby(userID)})
}
func (s *Server) handleHZJoinRoom(w http.ResponseWriter, r *http.Request, userID string) {
	code := strings.ToLower(strings.TrimSpace(r.PathValue("code")))
	room := s.hzMgr.GetByCode(code)
	if room == nil {
		writeErr(w, 404, "room not found")
		return
	}
	name, err := s.username(r, userID)
	if err != nil {
		writeErr(w, 401, "user not found")
		return
	}
	if err := room.Join(userID, name); err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	room.Broadcast()
	writeJSON(w, 200, room.PublicFor(userID))
}
func (s *Server) handleHZGetRoom(w http.ResponseWriter, r *http.Request, userID string) {
	room := s.hzMgr.GetByCode(strings.ToLower(strings.TrimSpace(r.PathValue("code"))))
	if room == nil {
		writeErr(w, 404, "room not found")
		return
	}
	writeJSON(w, 200, room.PublicFor(userID))
}
func (s *Server) handleHZMyHistory(w http.ResponseWriter, r *http.Request, userID string) {
	list, err := s.hzStore.ListResultsForUser(r.Context(), userID, queryLimit(r, 30))
	if err != nil {
		writeErr(w, 500, "list failed")
		return
	}
	if list == nil {
		list = []houzhang.HistoryRow{}
	}
	writeJSON(w, 200, map[string]any{"results": list})
}

func (s *Server) handleHZWS(w http.ResponseWriter, r *http.Request) {
	s.serveWS(w, r, func(userID, roomID string) (joinWS, error) {
		room := s.hzMgr.GetByID(roomID)
		if room == nil {
			room = s.hzMgr.GetByCode(strings.ToLower(roomID))
		}
		if room == nil {
			return nil, errNotFound
		}
		name, err := s.users.Username(r.Context(), userID)
		if err != nil {
			return nil, err
		}
		_ = room.Join(userID, name)
		return hzWS{room}, nil
	})
}

func (s *Server) handleAdminManilaListRooms(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]any{"rooms": s.manilaMgr.AdminList(), "maxAge": manila.RoomMaxAge.String()})
}
func (s *Server) handleAdminManilaEndRoom(w http.ResponseWriter, r *http.Request) {
	if err := s.manilaMgr.ForceClose(r.PathValue("id"), "admin"); err != nil {
		if errors.Is(err, manila.ErrNotFound) {
			writeErr(w, 404, "room not found")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"message": "ended"})
}
func (s *Server) handleAdminManilaListResults(w http.ResponseWriter, r *http.Request) {
	list, err := s.manilaStore.ListRecentResults(r.Context(), queryLimit(r, 50))
	if err != nil {
		writeErr(w, 500, "list failed")
		return
	}
	writeJSON(w, 200, map[string]any{"results": list})
}
func (s *Server) handleAdminDinoLeaderboard(w http.ResponseWriter, r *http.Request) {
	list, err := s.scores.AdminListDinoLeaderboard(r.Context(), queryLimit(r, 100))
	if err != nil {
		writeErr(w, 500, "list failed")
		return
	}
	writeJSON(w, 200, map[string]any{"scores": list})
}
func (s *Server) handleAdminDinoSetScore(w http.ResponseWriter, r *http.Request) {
	userID := r.PathValue("userId")
	var body struct {
		Score int `json:"score"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, 400, "invalid body")
		return
	}
	name, _ := s.users.Username(r.Context(), userID)
	if err := s.scores.AdminSetDinoScore(r.Context(), userID, name, body.Score); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"message": "ok", "score": body.Score})
}
func (s *Server) handleAdminDinoDeleteScores(w http.ResponseWriter, r *http.Request) {
	n, err := s.scores.AdminDeleteDinoScores(r.Context(), r.PathValue("userId"))
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"message": "ok", "deleted": n})
}
func (s *Server) handleAdminHZListRooms(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]any{"rooms": s.hzMgr.AdminList(), "maxAge": houzhang.RoomMaxAge.String()})
}
func (s *Server) handleAdminHZEndRoom(w http.ResponseWriter, r *http.Request) {
	if err := s.hzMgr.ForceClose(r.PathValue("id")); err != nil {
		if errors.Is(err, houzhang.ErrNotFound) {
			writeErr(w, 404, "room not found")
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"message": "ended"})
}
func (s *Server) handleAdminHZListResults(w http.ResponseWriter, r *http.Request) {
	list, err := s.hzStore.ListRecentResults(r.Context(), queryLimit(r, 50))
	if err != nil {
		writeErr(w, 500, "list failed")
		return
	}
	writeJSON(w, 200, map[string]any{"results": list})
}

type authed func(http.ResponseWriter, *http.Request, string)

func (s *Server) withAuth(h authed) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authz := r.Header.Get("Authorization")
		if !strings.HasPrefix(authz, "Bearer ") {
			writeErr(w, 401, "unauthorized")
			return
		}
		uid, err := auth.ParseToken(s.jwtSecret, strings.TrimPrefix(authz, "Bearer "))
		if err != nil {
			writeErr(w, 401, "unauthorized")
			return
		}
		if _, err := s.users.Get(r.Context(), uid); err != nil {
			writeErr(w, 401, "unauthorized")
			return
		}
		h(w, r, uid)
	}
}

func (s *Server) withAdmin(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.adminToken == "" {
			writeErr(w, http.StatusServiceUnavailable, "admin disabled")
			return
		}
		authz := r.Header.Get("Authorization")
		token := strings.TrimPrefix(authz, "Bearer ")
		ok := strings.HasPrefix(authz, "Bearer ") && subtle.ConstantTimeCompare([]byte(token), []byte(s.adminToken)) == 1
		if !ok {
			writeErr(w, 401, "unauthorized")
			return
		}
		h(w, r)
	}
}

func allowOrigin(configured, origin string) string {
	if origin == "" {
		return strings.TrimSpace(strings.Split(configured, ",")[0])
	}
	for _, part := range strings.Split(configured, ",") {
		if strings.TrimSpace(part) == origin {
			return origin
		}
	}
	cfg, err1 := url.Parse(strings.TrimSpace(strings.Split(configured, ",")[0]))
	got, err2 := url.Parse(origin)
	if err1 != nil || err2 != nil {
		return ""
	}
	loop := func(h string) bool { return h == "localhost" || h == "127.0.0.1" || h == "::1" }
	if loop(cfg.Hostname()) && loop(got.Hostname()) {
		return origin
	}
	return ""
}

func cors(configured string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if allow := allowOrigin(configured, r.Header.Get("Origin")); allow != "" {
			w.Header().Set("Access-Control-Allow-Origin", allow)
		}
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func spa(root string) http.Handler {
	root = filepath.Clean(root)
	fs := http.FileServer(http.Dir(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		full := filepath.Join(root, filepath.Clean(r.URL.Path))
		if st, err := os.Stat(full); err == nil && !st.IsDir() {
			fs.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(root, "index.html"))
	})
}

func queryLimit(r *http.Request, fallback int) int {
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return fallback
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
