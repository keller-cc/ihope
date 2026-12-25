package houzhang

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	mathrand "math/rand"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRoomFull   = errors.New("room full")
	ErrRoomClosed = errors.New("room closed")
	ErrNotHost    = errors.New("not host")
	ErrTooFew     = errors.New("人数未满")
	ErrNotFound   = errors.New("room not found")
	ErrAlready    = errors.New("already playing")
	ErrNotMember  = errors.New("not a member")
	ErrSlotTaken  = errors.New("seat taken")
)

const RoomMaxAge = time.Hour

type Directory interface {
	Username(ctx context.Context, userID string) (string, error)
}

type Store struct {
	pool *pgxpool.Pool
	dir  Directory
}

func NewStore(pool *pgxpool.Pool, dir Directory) *Store {
	return &Store{pool: pool, dir: dir}
}

func (s *Store) Username(ctx context.Context, userID string) (string, error) {
	return s.dir.Username(ctx, userID)
}

func (s *Store) InsertRoom(ctx context.Context, id, code, hostID string, private bool, maxPlayers, rounds int) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO houzhang_rooms (id, code, host_user_id, status, is_private, max_players, rounds)
		VALUES ($1, $2, $3, 'open', $4, $5, $6)
	`, id, code, hostID, private, maxPlayers, rounds)
	return err
}

func (s *Store) UpdateStatus(ctx context.Context, id, status string) error {
	_, err := s.pool.Exec(ctx, `UPDATE houzhang_rooms SET status = $2, updated_at = now() WHERE id = $1`, id, status)
	return err
}

func (s *Store) UpdateSettings(ctx context.Context, id string, maxPlayers, rounds int, private bool) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE houzhang_rooms
		SET max_players = $2, rounds = $3, is_private = $4, updated_at = now()
		WHERE id = $1
	`, id, maxPlayers, rounds, private)
	return err
}

func (s *Store) SaveResult(ctx context.Context, roomID, code string, players []Player) error {
	id := uuid.NewString()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `INSERT INTO houzhang_match_results (id, room_id, room_code) VALUES ($1,$2,$3)`, id, roomID, code); err != nil {
		return err
	}
	for _, p := range players {
		if _, err := tx.Exec(ctx, `
			INSERT INTO houzhang_match_result_players (match_id, user_id, username, rank, score, cash, renqing)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
		`, id, p.UserID, p.Username, p.Rank, p.Score, p.Cash, p.Renqing); err != nil {
			return err
		}
		_, _ = tx.Exec(ctx, `
			INSERT INTO game_scores (game_id, user_id, username, score)
			SELECT 'houzhang', $1::uuid, $2, $3
			WHERE $3 > COALESCE((SELECT MAX(score) FROM game_scores WHERE game_id = 'houzhang' AND user_id = $1::uuid), -1)
		`, p.UserID, p.Username, p.Score)
	}
	return tx.Commit(ctx)
}

type HistoryPlayer struct {
	UserID   string `json:"userId"`
	Username string `json:"username"`
	Rank     int    `json:"rank"`
	Score    int    `json:"score"`
	Cash     int    `json:"cash"`
	Renqing  int    `json:"renqing"`
}

type HistoryRow struct {
	ID         string          `json:"id"`
	RoomCode   string          `json:"roomCode"`
	FinishedAt string          `json:"finishedAt"`
	MyRank     int             `json:"myRank,omitempty"`
	MyScore    int             `json:"myScore,omitempty"`
	Players    []HistoryPlayer `json:"players"`
}

func (s *Store) loadResultPlayers(ctx context.Context, matchID string) ([]HistoryPlayer, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT user_id::text, username, rank, score, cash, renqing
		FROM houzhang_match_result_players WHERE match_id = $1::uuid
		ORDER BY rank ASC
	`, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]HistoryPlayer, 0)
	for rows.Next() {
		var p HistoryPlayer
		if err := rows.Scan(&p.UserID, &p.Username, &p.Rank, &p.Score, &p.Cash, &p.Renqing); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) ListResultsForUser(ctx context.Context, userID string, limit int) ([]HistoryRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := s.pool.Query(ctx, `
		SELECT r.id::text, COALESCE(r.room_code, ''), r.finished_at, p.rank, p.score
		FROM houzhang_match_results r
		JOIN houzhang_match_result_players p ON p.match_id = r.id
		WHERE p.user_id = $1::uuid
		ORDER BY r.finished_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]HistoryRow, 0)
	for rows.Next() {
		var h HistoryRow
		var finished time.Time
		if err := rows.Scan(&h.ID, &h.RoomCode, &finished, &h.MyRank, &h.MyScore); err != nil {
			return nil, err
		}
		h.FinishedAt = finished.UTC().Format(time.RFC3339)
		players, err := s.loadResultPlayers(ctx, h.ID)
		if err != nil {
			return nil, err
		}
		h.Players = players
		out = append(out, h)
	}
	return out, rows.Err()
}

type Member struct {
	UserID    string `json:"userId"`
	Username  string `json:"username"`
	Seat      int    `json:"seat"`
	Ready     bool   `json:"ready"`
	IsHost    bool   `json:"isHost"`
	Connected bool   `json:"connected"`
}

type RoomPublic struct {
	ID         string         `json:"id"`
	Code       string         `json:"code"`
	Status     string         `json:"status"`
	IsPrivate  bool           `json:"isPrivate"`
	HostID     string         `json:"hostUserId"`
	MaxPlayers int            `json:"maxPlayers"`
	Rounds     int            `json:"rounds"`
	Members    []Member       `json:"members"`
	Match      map[string]any `json:"match,omitempty"`
}

type subscriber struct{ ch chan []byte }

type Room struct {
	mu         sync.Mutex
	ID         string
	Code       string
	HostID     string
	Status     string
	IsPrivate  bool
	MaxPlayers int
	Rounds     int
	Members    []Member
	Match      *Match
	subs       map[string][]*subscriber
	store      *Store
	manager    *Manager
	createdAt  time.Time
	expire     *time.Timer
}

type Manager struct {
	mu    sync.Mutex
	rooms map[string]*Room
	codes map[string]*Room
	store *Store
}

func NewManager(store *Store) *Manager {
	m := &Manager{rooms: map[string]*Room{}, codes: map[string]*Room{}, store: store}
	go m.watchTimeouts()
	return m
}

func (m *Manager) watchTimeouts() {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	for range t.C {
		m.mu.Lock()
		rooms := make([]*Room, 0, len(m.rooms))
		for _, r := range m.rooms {
			rooms = append(rooms, r)
		}
		m.mu.Unlock()
		for _, r := range rooms {
			r.timeoutIfIdle()
		}
	}
}

func (r *Room) timeoutIfIdle() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Match == nil || r.Match.Await == nil || r.Match.Phase == "ended" {
		return
	}
	if r.Match.awaitAt.IsZero() {
		r.Match.awaitAt = time.Now()
		return
	}
	if time.Since(r.Match.awaitAt) < 90*time.Second {
		return
	}
	_ = r.Match.AutoDefault()
	r.Match.awaitAt = time.Now()
	if r.Match.Phase == "ended" {
		r.Status = "closed"
		_ = r.store.UpdateStatus(context.Background(), r.ID, "closed")
		_ = r.store.SaveResult(context.Background(), r.ID, r.Code, r.Match.Players)
	}
	r.mu.Unlock()
	r.Broadcast()
	r.mu.Lock()
}

func randomCode() string {
	b := make([]byte, 3)
	_, _ = cryptorand.Read(b)
	return hex.EncodeToString(b)
}

func clampPlayers(n int) int {
	if n < 2 {
		return 4
	}
	if n > 6 {
		return 6
	}
	return n
}

func clampRounds(n int) int {
	if n < 5 {
		return 10
	}
	if n > 20 {
		return 20
	}
	return n
}

func (m *Manager) Create(ctx context.Context, hostID, hostName string, private bool, maxPlayers, rounds int) (*Room, error) {
	maxPlayers = clampPlayers(maxPlayers)
	rounds = clampRounds(rounds)
	id := uuid.NewString()
	code := randomCode()
	if err := m.store.InsertRoom(ctx, id, code, hostID, private, maxPlayers, rounds); err != nil {
		return nil, err
	}
	r := &Room{
		ID: id, Code: code, HostID: hostID, Status: "open", IsPrivate: private,
		MaxPlayers: maxPlayers, Rounds: rounds,
		Members: []Member{{UserID: hostID, Username: hostName, Seat: 0, IsHost: true, Connected: true}},
		subs:    map[string][]*subscriber{}, store: m.store, manager: m, createdAt: time.Now(),
	}
	r.expire = time.AfterFunc(RoomMaxAge, func() { _ = m.ForceClose(id) })
	m.mu.Lock()
	m.rooms[id] = r
	m.codes[code] = r
	m.mu.Unlock()
	return r, nil
}

func (m *Manager) GetByCode(code string) *Room {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.codes[code]
}
func (m *Manager) GetByID(id string) *Room {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.rooms[id]
}

func (m *Manager) ListLobby(userID string) []RoomPublic {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []RoomPublic{}
	for _, r := range m.rooms {
		r.mu.Lock()
		if r.Status == "closed" {
			r.mu.Unlock()
			continue
		}
		if r.IsPrivate && !r.has(userID) {
			r.mu.Unlock()
			continue
		}
		out = append(out, r.public(""))
		r.mu.Unlock()
	}
	return out
}

type AdminRoomInfo struct {
	ID           string   `json:"id"`
	Code         string   `json:"code"`
	Status       string   `json:"status"`
	HostUserID   string   `json:"hostUserId"`
	HostUsername string   `json:"hostUsername"`
	MaxPlayers   int      `json:"maxPlayers"`
	Rounds       int      `json:"rounds"`
	IsPrivate    bool     `json:"isPrivate"`
	MemberCount  int      `json:"memberCount"`
	Members      []string `json:"members"`
	CreatedAt    string   `json:"createdAt"`
	AgeSeconds   int      `json:"ageSeconds"`
}

func (m *Manager) AdminList() []AdminRoomInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	out := make([]AdminRoomInfo, 0, len(m.rooms))
	for _, r := range m.rooms {
		r.mu.Lock()
		hostName := ""
		names := make([]string, 0, len(r.Members))
		for _, mem := range r.Members {
			names = append(names, mem.Username)
			if mem.UserID == r.HostID {
				hostName = mem.Username
			}
		}
		out = append(out, AdminRoomInfo{
			ID: r.ID, Code: r.Code, Status: r.Status, HostUserID: r.HostID,
			HostUsername: hostName, MaxPlayers: r.MaxPlayers, Rounds: r.Rounds,
			IsPrivate: r.IsPrivate, MemberCount: len(r.Members), Members: names,
			CreatedAt:  r.createdAt.UTC().Format(time.RFC3339),
			AgeSeconds: int(now.Sub(r.createdAt).Seconds()),
		})
		r.mu.Unlock()
	}
	return out
}

func (s *Store) ListRecentResults(ctx context.Context, limit int) ([]HistoryRow, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, COALESCE(room_code, ''), finished_at
		FROM houzhang_match_results
		ORDER BY finished_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]HistoryRow, 0)
	for rows.Next() {
		var h HistoryRow
		var finished time.Time
		if err := rows.Scan(&h.ID, &h.RoomCode, &finished); err != nil {
			return nil, err
		}
		h.FinishedAt = finished.UTC().Format(time.RFC3339)
		players, err := s.loadResultPlayers(ctx, h.ID)
		if err != nil {
			return nil, err
		}
		h.Players = players
		out = append(out, h)
	}
	return out, rows.Err()
}

func (m *Manager) ForceClose(id string) error {
	r := m.GetByID(id)
	if r == nil {
		return ErrNotFound
	}
	r.mu.Lock()
	r.Status = "closed"
	r.mu.Unlock()
	if m.store != nil {
		_ = m.store.UpdateStatus(context.Background(), id, "closed")
	}
	m.removeRoom(r)
	r.Broadcast()
	return nil
}

func (m *Manager) removeRoom(r *Room) {
	r.mu.Lock()
	if r.expire != nil {
		r.expire.Stop()
		r.expire = nil
	}
	r.mu.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	if cur, ok := m.rooms[r.ID]; !ok || cur != r {
		return
	}
	delete(m.rooms, r.ID)
	delete(m.codes, r.Code)
}

func (r *Room) has(uid string) bool {
	for _, m := range r.Members {
		if m.UserID == uid {
			return true
		}
	}
	return false
}

func (r *Room) Join(uid, name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Status == "closed" {
		return ErrRoomClosed
	}
	if r.has(uid) {
		for i := range r.Members {
			if r.Members[i].UserID == uid {
				r.Members[i].Connected = true
			}
		}
		return nil
	}
	if r.Status != "open" {
		return ErrAlready
	}
	maxPlayers := r.maxPlayersLocked()
	if len(r.Members) >= maxPlayers {
		return ErrRoomFull
	}
	r.Members = append(r.Members, Member{
		UserID: uid, Username: name, Seat: r.firstEmptySeatLocked(), Connected: true,
	})
	return nil
}

func (r *Room) PublicFor(uid string) RoomPublic {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.public(uid)
}

func (r *Room) public(uid string) RoomPublic {
	out := RoomPublic{ID: r.ID, Code: r.Code, Status: r.Status, IsPrivate: r.IsPrivate, HostID: r.HostID, MaxPlayers: r.MaxPlayers, Rounds: r.Rounds, Members: append([]Member{}, r.Members...)}
	if r.Match != nil {
		out.Match = r.Match.Public(uid)
	}
	return out
}

func (r *Room) Apply(uid string, msg map[string]any) error {
	r.mu.Lock()
	err, dissolved := r.applyLocked(uid, msg)
	r.mu.Unlock()
	if dissolved {
		r.persistAndRemoveClosed()
	}
	return err
}

func (r *Room) applyLocked(uid string, msg map[string]any) (error, bool) {
	typ, _ := msg["type"].(string)
	switch typ {
	case "ready":
		if r.Status != "open" {
			return ErrAlready, false
		}
		ready := true
		if v, ok := msg["ready"].(bool); ok {
			ready = v
		}
		found := false
		for i := range r.Members {
			if r.Members[i].UserID == uid {
				r.Members[i].Ready = ready
				found = true
			}
		}
		if !found {
			return ErrNotMember, false
		}
		return nil, false
	case "start":
		if uid != r.HostID {
			return ErrNotHost, false
		}
		if r.Status != "open" {
			return ErrAlready, false
		}
		need := r.maxPlayersLocked()
		if len(r.Members) != need {
			return ErrTooFew, false
		}
		for _, m := range r.Members {
			if !m.Ready && m.UserID != r.HostID {
				return errors.New("还有玩家未准备"), false
			}
		}
		ordered := append([]Member{}, r.Members...)
		for i := 0; i < len(ordered); i++ {
			for j := i + 1; j < len(ordered); j++ {
				if ordered[j].Seat < ordered[i].Seat {
					ordered[i], ordered[j] = ordered[j], ordered[i]
				}
			}
		}
		players := make([]Player, len(ordered))
		for i, mem := range ordered {
			players[i] = Player{UserID: mem.UserID, Username: mem.Username, Seat: i, IsHost: mem.IsHost, Ready: true}
		}
		r.Match = NewMatchWithRounds(players, mathrand.New(mathrand.NewSource(time.Now().UnixNano())), r.Rounds)
		r.Status = "playing"
		if r.store != nil {
			_ = r.store.UpdateStatus(context.Background(), r.ID, "playing")
		}
		return nil, false
	case "leave":
		return nil, r.leaveLocked(uid)
	case "kick":
		tid, _ := msg["userId"].(string)
		return r.kickLocked(uid, tid)
	case "settings":
		return r.settingsLocked(uid, msg), false
	case "claim_seat":
		seat, _ := asInt(msg["seat"])
		return r.claimSeatLocked(uid, seat), false
	case "swap_seat":
		seat, _ := asInt(msg["seat"])
		return r.swapSeatLocked(uid, seat), false
	default:
		if r.Match == nil {
			return ErrBadAction, false
		}
		if err := r.Match.Apply(uid, msg); err != nil {
			return err, false
		}
		r.Match.awaitAt = time.Now()
		if r.Match.Phase == "ended" {
			r.Status = "closed"
			if r.store != nil {
				_ = r.store.UpdateStatus(context.Background(), r.ID, "closed")
				_ = r.store.SaveResult(context.Background(), r.ID, r.Code, r.Match.Players)
			}
			if r.manager != nil {
				go r.manager.removeRoom(r)
			}
		}
		return nil, false
	}
}

func (r *Room) Subscribe(uid string) (<-chan []byte, func()) {
	ch := make(chan []byte, 8)
	sub := &subscriber{ch: ch}
	r.mu.Lock()
	r.subs[uid] = append(r.subs[uid], sub)
	for i := range r.Members {
		if r.Members[i].UserID == uid {
			r.Members[i].Connected = true
		}
	}
	r.mu.Unlock()
	return ch, func() {
		var dissolved bool
		r.mu.Lock()
		list := r.subs[uid]
		out := list[:0]
		for _, s := range list {
			if s != sub {
				out = append(out, s)
			}
		}
		if len(out) == 0 {
			delete(r.subs, uid)
			if r.Status == "open" {
				dissolved = r.leaveLocked(uid)
				r.broadcastLocked()
			} else {
				for i := range r.Members {
					if r.Members[i].UserID == uid {
						r.Members[i].Connected = false
					}
				}
				r.broadcastLocked()
			}
		} else {
			r.subs[uid] = out
		}
		r.mu.Unlock()
		close(ch)
		if dissolved {
			r.persistAndRemoveClosed()
		}
	}
}

func (r *Room) Broadcast() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.broadcastLocked()
}

func (r *Room) broadcastLocked() {
	for uid, list := range r.subs {
		payload, _ := json.Marshal(map[string]any{"type": "state", "room": r.public(uid)})
		for _, s := range list {
			select {
			case s.ch <- payload:
			default:
			}
		}
	}
}

func (r *Room) maxPlayersLocked() int {
	if r.MaxPlayers <= 0 {
		return 4
	}
	return r.MaxPlayers
}

func (r *Room) firstEmptySeatLocked() int {
	maxPlayers := r.maxPlayersLocked()
	for seat := 0; seat < maxPlayers; seat++ {
		taken := false
		for _, m := range r.Members {
			if m.Seat == seat {
				taken = true
				break
			}
		}
		if !taken {
			return seat
		}
	}
	return len(r.Members)
}

func (r *Room) syncHostFlagsLocked() {
	for i := range r.Members {
		r.Members[i].IsHost = r.Members[i].UserID == r.HostID
	}
}

func (r *Room) leaveLocked(userID string) (dissolved bool) {
	if r.Status == "playing" {
		for i := range r.Members {
			if r.Members[i].UserID == userID {
				r.Members[i].Connected = false
			}
		}
		return false
	}
	if r.Status != "open" {
		return false
	}
	wasHost := userID == r.HostID
	out := r.Members[:0]
	for _, m := range r.Members {
		if m.UserID != userID {
			out = append(out, m)
		}
	}
	r.Members = out
	if wasHost && len(r.Members) > 0 {
		r.HostID = r.Members[0].UserID
	}
	r.syncHostFlagsLocked()
	return r.dissolveWaitingIfEmptyLocked()
}

func (r *Room) kickLocked(hostID, targetID string) (error, bool) {
	if hostID != r.HostID {
		return ErrNotHost, false
	}
	if r.Status != "open" {
		return ErrAlready, false
	}
	if targetID == "" || targetID == hostID {
		return ErrBadAction, false
	}
	found := false
	out := r.Members[:0]
	for _, m := range r.Members {
		if m.UserID == targetID {
			found = true
			continue
		}
		out = append(out, m)
	}
	if !found {
		return ErrNotMember, false
	}
	r.Members = out
	r.syncHostFlagsLocked()
	return nil, r.dissolveWaitingIfEmptyLocked()
}

func (r *Room) settingsLocked(hostID string, msg map[string]any) error {
	if hostID != r.HostID {
		return ErrNotHost
	}
	if r.Status != "open" {
		return ErrAlready
	}
	nextMax := r.maxPlayersLocked()
	if n, ok := asInt(msg["maxPlayers"]); ok {
		nextMax = clampPlayers(n)
		if nextMax < len(r.Members) {
			return errors.New("人数不能少于当前在座玩家")
		}
		for _, m := range r.Members {
			if m.Seat >= nextMax {
				return errors.New("请先让超出人数的座位离开")
			}
		}
	}
	nextRounds := r.Rounds
	if n, ok := asInt(msg["rounds"]); ok {
		nextRounds = clampRounds(n)
	}
	nextPrivate := r.IsPrivate
	if v, ok := msg["private"].(bool); ok {
		nextPrivate = v
	}
	r.MaxPlayers = nextMax
	r.Rounds = nextRounds
	r.IsPrivate = nextPrivate
	if r.store != nil {
		go func() {
			_ = r.store.UpdateSettings(context.Background(), r.ID, nextMax, nextRounds, nextPrivate)
		}()
	}
	return nil
}

func (r *Room) claimSeatLocked(userID string, seat int) error {
	if r.Status != "open" {
		return ErrAlready
	}
	if seat < 0 || seat >= r.maxPlayersLocked() {
		return ErrBadAction
	}
	me := -1
	for i, m := range r.Members {
		if m.UserID == userID {
			me = i
		}
		if m.Seat == seat && m.UserID != userID {
			return ErrSlotTaken
		}
	}
	if me < 0 {
		return ErrNotMember
	}
	if r.Members[me].Seat == seat {
		return nil
	}
	r.Members[me].Seat = seat
	r.Members[me].Ready = false
	return nil
}

func (r *Room) swapSeatLocked(userID string, targetSeat int) error {
	if r.Status != "open" {
		return ErrAlready
	}
	if targetSeat < 0 || targetSeat >= r.maxPlayersLocked() {
		return ErrBadAction
	}
	me, other := -1, -1
	for i, m := range r.Members {
		if m.UserID == userID {
			me = i
		}
		if m.Seat == targetSeat {
			other = i
		}
	}
	if me < 0 {
		return ErrNotMember
	}
	if other < 0 {
		return ErrBadAction
	}
	if me == other {
		return nil
	}
	r.Members[me].Seat, r.Members[other].Seat = r.Members[other].Seat, r.Members[me].Seat
	r.Members[me].Ready = false
	r.Members[other].Ready = false
	return nil
}

func (r *Room) dissolveWaitingIfEmptyLocked() bool {
	if r.Status != "open" || len(r.Members) > 0 {
		return false
	}
	r.Status = "closed"
	return true
}

func (r *Room) persistAndRemoveClosed() {
	if r.store != nil {
		_ = r.store.UpdateStatus(context.Background(), r.ID, "closed")
	}
	if r.manager != nil {
		r.manager.removeRoom(r)
	}
}

func asInt(v any) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), true
	case int:
		return n, true
	case int64:
		return int(n), true
	default:
		return 0, false
	}
}

func EncodeError(msg string) []byte {
	b, _ := json.Marshal(map[string]any{"type": "error", "message": msg})
	return b
}
