package houzhang

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

var (
	ErrNotYourTurn = errors.New("还没轮到你")
	ErrBadAction   = errors.New("当前不能这样做")
	ErrNeedCash    = errors.New("现金不足")
)

type Account struct {
	ID       int    `json:"id"`
	Owner    int    `json:"owner"`
	Good     bool   `json:"good"`
	Cash     int    `json:"cash"`
	Renqing  int    `json:"renqing"`
	Slow     bool   `json:"slow"`
	Remain   int    `json:"remain"`
	Due      bool   `json:"due"`
	HungTurn int    `json:"hungTurn"`
	Name     string `json:"name"`
}

type Player struct {
	UserID   string         `json:"userId"`
	Username string         `json:"username"`
	Seat     int            `json:"seat"`
	Cash     int            `json:"cash"`
	Renqing  int            `json:"renqing"`
	Pos      int            `json:"pos"`
	Hand     []string       `json:"hand,omitempty"`
	HandN    int            `json:"handN"`
	Shares   map[string]int `json:"shares"`
	Accounts []Account      `json:"accounts"`
	Debt     int            `json:"debt"`
	SlowNext bool           `json:"slowNext"`
	Ready    bool           `json:"ready"`
	IsHost   bool           `json:"isHost"`
	Score    int            `json:"score,omitempty"`
	Rank     int            `json:"rank,omitempty"`
}

type Await struct {
	Kind    string         `json:"kind"`
	Seat    int            `json:"seat"`
	Prompt  string         `json:"prompt"`
	Options map[string]any `json:"options,omitempty"`
}

type Match struct {
	cat        Catalog
	rng        *rand.Rand
	Players    []Player
	Prices     map[string]int
	Round      int
	TurnSeat   int
	TurnSeq    int
	Phase      string
	Await      *Await
	Log        []string
	WinnerSeat int
	Rounds     int
	deck       []string
	discard    []string
	events     map[string][]EventCard
	eventDisc  map[string][]EventCard
	risks      []string
	riskDisc   []string
	played     bool
	fast       bool
	nav        bool
	navMin     int
	movedGate  bool
	nextAcc    int
	pendingDue []int
	start      int
	dueResume  string
	awaitAt    time.Time
}

func NewMatch(players []Player, rng *rand.Rand) *Match {
	return NewMatchWithRounds(players, rng, 0)
}

func NewMatchWithRounds(players []Player, rng *rand.Rand, rounds int) *Match {
	cat := LoadCatalog()
	if rng == nil {
		rng = rand.New(rand.NewSource(1))
	}
	if rounds <= 0 {
		rounds = cat.C.Rounds
	}
	m := &Match{
		cat: cat, rng: rng, Round: 1, Rounds: rounds, Phase: "draw", WinnerSeat: -1,
		Prices: map[string]int{}, events: map[string][]EventCard{}, eventDisc: map[string][]EventCard{},
	}
	for _, ind := range Industries {
		m.Prices[ind] = cat.C.PriceStart
	}
	for _, a := range cat.Actions {
		for i := 0; i < a.Count; i++ {
			m.deck = append(m.deck, a.ID)
		}
	}
	m.shuffle(m.deck)
	for _, e := range cat.Events {
		m.events[e.Street] = append(m.events[e.Street], e)
	}
	for _, st := range []string{"food", "house", "tech", "show"} {
		m.shuffleEvents(st)
	}
	for _, r := range cat.Risks {
		for i := 0; i < r.Count; i++ {
			m.risks = append(m.risks, r.ID)
		}
	}
	m.shuffle(m.risks)

	start := rng.Intn(len(players))
	m.start = start
	m.TurnSeat = start
	m.Players = make([]Player, len(players))
	for i, p := range players {
		p.Seat = i
		p.Cash = cat.C.StartCash
		p.Renqing = cat.C.StartRenqing
		p.Pos = 0
		p.Shares = map[string]int{"food": 0, "house": 0, "tech": 0, "show": 0}
		p.Hand = nil
		m.Players[i] = p
		m.draw(&m.Players[i], cat.C.StartHand)
	}
	m.log("%s 先手", m.Players[start].Username)
	m.beginTurn()
	return m
}

func (m *Match) shuffle(a []string) {
	m.rng.Shuffle(len(a), func(i, j int) { a[i], a[j] = a[j], a[i] })
}
func (m *Match) shuffleEvents(st string) {
	a := m.events[st]
	m.rng.Shuffle(len(a), func(i, j int) { a[i], a[j] = a[j], a[i] })
	m.events[st] = a
}

func (m *Match) log(f string, args ...any) {
	m.Log = append(m.Log, fmt.Sprintf(f, args...))
	if len(m.Log) > 80 {
		m.Log = m.Log[len(m.Log)-80:]
	}
}

func (m *Match) p(seat int) *Player { return &m.Players[seat] }

func (m *Match) draw(p *Player, n int) {
	for i := 0; i < n; i++ {
		if len(m.deck) == 0 {
			m.deck = append(m.deck, m.discard...)
			m.discard = nil
			m.shuffle(m.deck)
		}
		if len(m.deck) == 0 {
			return
		}
		card := m.deck[len(m.deck)-1]
		m.deck = m.deck[:len(m.deck)-1]
		p.Hand = append(p.Hand, card)
	}
	p.HandN = len(p.Hand)
}

func (m *Match) addRQ(p *Player, n int) {
	p.Renqing += n
	if p.Renqing < m.cat.C.RenqingMin {
		p.Renqing = m.cat.C.RenqingMin
	}
	if p.Renqing > m.cat.C.RenqingMax {
		p.Renqing = m.cat.C.RenqingMax
	}
}

func clampPrice(c Constants, v int) int {
	if v < c.PriceMin {
		return c.PriceMin
	}
	if v > c.PriceMax {
		return c.PriceMax
	}
	return v
}

func (m *Match) beginTurn() {
	if m.Phase == "ended" {
		return
	}
	p := m.p(m.TurnSeat)
	m.played = false
	m.fast = false
	m.nav = false
	m.navMin = 1
	m.movedGate = false
	m.TurnSeq++
	m.draw(p, 1)
	m.log("%s 的回合：从牌库抽 1 张手牌", p.Username)
	if len(p.Hand) > m.cat.C.HandMax {
		m.Phase = "discard"
		m.Await = &Await{Kind: "discard", Seat: p.Seat, Prompt: "手牌超过 5 张，请弃到 5 张"}
		return
	}
	m.Phase = "play"
	m.Await = &Await{Kind: "play", Seat: p.Seat, Prompt: "可以打出 1 张手牌，或跳过"}
	m.awaitAt = time.Now()
}

func (m *Match) Apply(userID string, msg map[string]any) error {
	seat := m.seatOf(userID)
	if seat < 0 {
		return ErrBadAction
	}
	typ, _ := msg["type"].(string)
	if m.Await != nil && m.Await.Seat != seat && typ != "trade_reply" {
		if typ != "trade_reply" {
			return ErrNotYourTurn
		}
	}
	switch typ {
	case "discard":
		return m.actDiscard(seat, msg)
	case "play":
		return m.actPlay(seat, msg)
	case "skip_play":
		return m.actSkipPlay(seat)
	case "roll":
		return m.actRoll(seat, msg)
	case "event":
		return m.actEvent(seat, msg)
	case "risk":
		return m.actRisk(seat, msg)
	case "buy":
		return m.actBuy(seat, msg)
	case "sell":
		return m.actSell(seat, msg)
	case "bank_due":
		return m.actBankDue(seat, msg)
	case "skip":
		return m.actSkip(seat)
	case "same_tile":
		return m.actSameTile(seat, msg)
	case "trade":
		return m.actTrade(seat, msg)
	case "trade_reply":
		return m.actTradeReply(seat, msg)
	case "due":
		return m.actDue(seat, msg)
	case "swap_tile":
		return m.actSwapTile(seat, msg)
	case "force_sell":
		return m.actForceSell(seat, msg)
	case "extra_buy":
		return m.actExtraBuy(seat, msg)
	case "swing":
		return m.actSwing(seat, msg)
	default:
		return ErrBadAction
	}
}

func (m *Match) seatOf(uid string) int {
	for i, p := range m.Players {
		if p.UserID == uid {
			return i
		}
	}
	return -1
}

func (m *Match) actDiscard(seat int, msg map[string]any) error {
	if m.Phase != "discard" || m.Await == nil || m.Await.Seat != seat {
		return ErrBadAction
	}
	cards := stringSlice(msg["cards"])
	p := m.p(seat)
	if len(p.Hand)-len(cards) > m.cat.C.HandMax || len(cards) == 0 {
		return ErrBadAction
	}
	for _, c := range cards {
		if !removeCard(p, c) {
			return ErrBadAction
		}
		m.discard = append(m.discard, c)
	}
	p.HandN = len(p.Hand)
	if len(p.Hand) > m.cat.C.HandMax {
		return nil
	}
	after := ""
	if m.Await != nil && m.Await.Options != nil {
		after, _ = m.Await.Options["after"].(string)
	}
	switch after {
	case "same":
		return m.afterSame()
	case "land":
		return m.afterLand(m.p(m.TurnSeat))
	case "play":
		m.Phase = "play"
		return m.actSkipPlay(m.TurnSeat)
	}
	m.Phase = "play"
	m.Await = &Await{Kind: "play", Seat: m.TurnSeat, Prompt: "可以打出 1 张手牌，或跳过"}
	return nil
}

func (m *Match) actSkipPlay(seat int) error {
	if m.Phase != "play" || seat != m.TurnSeat {
		return ErrBadAction
	}
	m.Phase = "roll"
	m.Await = &Await{Kind: "roll", Seat: seat, Prompt: "掷骰走路"}
	return nil
}

func (m *Match) actPlay(seat int, msg map[string]any) error {
	if m.Phase != "play" || seat != m.TurnSeat || m.played {
		return ErrBadAction
	}
	card, _ := msg["card"].(string)
	p := m.p(seat)
	if !hasCard(p, card) {
		return ErrBadAction
	}
	switch card {
	case "fast":
		removeCard(p, card)
		m.discard = append(m.discard, card)
		m.fast = true
		m.played = true
		m.log("%s 打出 开了疾跑", p.Username)
		return m.actSkipPlay(seat)
	case "slow":
		removeCard(p, card)
		m.discard = append(m.discard, card)
		m.nav = true
		m.played = true
		m.log("%s 打出 导航让你绕", p.Username)
		return m.actSkipPlay(seat)
	case "swap":
		give, _ := msg["discard"].(string)
		if give == "" || give == "swap" || !hasCard(p, give) {
			return ErrBadAction
		}
		removeCard(p, card)
		removeCard(p, give)
		m.discard = append(m.discard, card, give)
		m.draw(p, 2)
		m.played = true
		m.log("%s 打出 重新抽卡", p.Username)
		if len(p.Hand) > m.cat.C.HandMax {
			m.Phase = "discard"
			m.Await = &Await{Kind: "discard", Seat: seat, Prompt: "手牌超过 5 张，请弃到 5 张", Options: map[string]any{"after": "play"}}
			return nil
		}
		return m.actSkipPlay(seat)
	case "force":
		accID := intFrom(msg["accountId"])
		acc := m.findAcc(accID)
		if acc == nil || acc.Due {
			return ErrBadAction
		}
		removeCard(p, card)
		m.discard = append(m.discard, card)
		acc.Remain -= m.cat.C.ForceReduce
		m.played = true
		m.log("%s 打出 倒计时加速", p.Username)
		if acc.Remain <= 0 {
			m.dueResume = "play"
			m.enterDue(acc)
			if m.Phase != "due" {
				return m.actSkipPlay(seat)
			}
			return nil
		}
		return m.actSkipPlay(seat)
	case "pass":
		accID := intFrom(msg["accountId"])
		to := intFrom(msg["toSeat"])
		acc := m.findAcc(accID)
		if acc == nil || acc.Good || acc.Due || acc.Owner != seat || to == seat || to < 0 || to >= len(m.Players) {
			return ErrBadAction
		}
		removeCard(p, card)
		m.discard = append(m.discard, card)
		m.moveAcc(acc, to)
		m.draw(m.p(to), m.cat.C.PassDraw)
		m.played = true
		m.log("%s 把后账交给 %s", p.Username, m.p(to).Username)
		if len(m.p(to).Hand) > m.cat.C.HandMax {
			m.Phase = "discard"
			m.Await = &Await{Kind: "discard", Seat: to, Prompt: "手牌超过 5 张，请弃到 5 张", Options: map[string]any{"after": "play"}}
			return nil
		}
		return m.actSkipPlay(seat)
	case "help":
		accID := intFrom(msg["accountId"])
		acc := m.findAcc(accID)
		if acc == nil || acc.Due || acc.Owner == seat {
			return ErrBadAction
		}
		from := acc.Owner
		removeCard(p, card)
		m.discard = append(m.discard, card)
		m.moveAcc(acc, seat)
		if acc.Good {
			m.p(from).Cash += m.cat.C.HelpGoodPay
			m.log("%s 接下好账，原主获得 %d 现金", p.Username, m.cat.C.HelpGoodPay)
		} else {
			m.addRQ(p, m.cat.C.HelpBadRQ)
			m.draw(p, m.cat.C.HelpBadDraw)
			m.log("%s 接下坏账", p.Username)
		}
		m.played = true
		if len(p.Hand) > m.cat.C.HandMax {
			m.Phase = "discard"
			m.Await = &Await{Kind: "discard", Seat: seat, Prompt: "手牌超过 5 张，请弃到 5 张", Options: map[string]any{"after": "play"}}
			return nil
		}
		return m.actSkipPlay(seat)
	default:
		return ErrBadAction
	}
}

func (m *Match) actRoll(seat int, msg map[string]any) error {
	if m.Phase != "roll" || seat != m.TurnSeat {
		return ErrBadAction
	}
	p := m.p(seat)
	die := m.rng.Intn(6) + 1
	steps := die
	if m.fast {
		steps += 2
	}
	if p.SlowNext {
		steps--
		p.SlowNext = false
	}
	if steps < 1 {
		steps = 1
	}
	if m.nav {
		want := intFrom(msg["steps"])
		if want < 1 || want > steps {
			m.Await = &Await{Kind: "roll", Seat: seat, Prompt: "选择走几步", Options: map[string]any{"max": steps, "die": die}}
			if want == 0 {
				return nil
			}
			return ErrBadAction
		}
		steps = want
	}
	m.log("%s 掷出 %d，走 %d 步", p.Username, die, steps)
	for i := 0; i < steps; i++ {
		p.Pos = (p.Pos + 1) % len(m.cat.Tiles)
		if p.Pos == 0 && !m.movedGate {
			p.Cash += m.cat.C.GateCash
			m.movedGate = true
			m.log("%s 经过地铁口，获得 %d 现金", p.Username, m.cat.C.GateCash)
		}
	}
	return m.land(p)
}

func (m *Match) land(p *Player) error {
	tile := m.cat.Tiles[p.Pos]
	m.log("%s 停在 %s", p.Username, tile.Name)
	switch tile.Type {
	case "gate":
		// already paid on pass/stop via movedGate; if started and stayed? start pos 0, first move leaves.
		return m.afterLand(p)
	case "cash":
		p.Cash += tile.Cash
		return m.afterLand(p)
	case "renqing":
		m.addRQ(p, tile.Renqing)
		return m.afterLand(p)
	case "draw":
		m.draw(p, tile.Draw)
		return m.maybeDiscardThen(p, "land")
	case "renqing_draw":
		m.addRQ(p, tile.Renqing)
		m.draw(p, tile.Draw)
		return m.maybeDiscardThen(p, "land")
	case "swap":
		if len(p.Hand) == 0 {
			return m.afterLand(p)
		}
		m.Phase = "swap_tile"
		m.Await = &Await{Kind: "swap_tile", Seat: p.Seat, Prompt: "可以弃 1 张自己的手牌，再从牌库抽 2 张，或跳过"}
		return nil
	case "buy":
		m.Phase = "buy"
		m.Await = &Await{Kind: "buy", Seat: p.Seat, Prompt: "可以按现价买入 1 份" + industryName(tile.Industry), Options: map[string]any{"industry": tile.Industry}}
		return nil
	case "bank":
		m.Phase = "bank"
		m.Await = &Await{Kind: "bank", Seat: p.Seat, Prompt: "银行：买卖份额，或让自己一件后账到期"}
		return nil
	case "event":
		card := m.drawEvent(tile.Street)
		m.Phase = "event"
		m.Await = &Await{Kind: "event", Seat: p.Seat, Prompt: card.Name, Options: map[string]any{
			"id": card.ID, "a": card.TextA, "b": card.TextB, "name": card.Name,
		}}
		return nil
	case "risk":
		id := m.drawRisk()
		m.Phase = "risk"
		m.Await = &Await{Kind: "risk", Seat: p.Seat, Prompt: riskName(m.cat, id), Options: map[string]any{"id": id, "canSkip": p.Renqing >= m.cat.C.DelayCost}}
		return nil
	default:
		return m.afterLand(p)
	}
}

func (m *Match) maybeDiscardThen(p *Player, after string) error {
	if len(p.Hand) > m.cat.C.HandMax {
		m.Phase = "discard"
		m.Await = &Await{Kind: "discard", Seat: p.Seat, Prompt: "手牌超过 5 张，请弃到 5 张", Options: map[string]any{"after": after}}
		return nil
	}
	if after == "land" {
		return m.afterLand(p)
	}
	return nil
}

func (m *Match) afterLand(p *Player) error {
	others := []int{}
	for i, o := range m.Players {
		if i != p.Seat && o.Pos == p.Pos {
			others = append(others, i)
		}
	}
	if len(others) > 0 {
		m.Phase = "same_tile"
		m.Await = &Await{Kind: "same_tile", Seat: p.Seat, Prompt: "同格，选择一名玩家，双方各从牌库抽 1 张手牌", Options: map[string]any{"seats": others}}
		return nil
	}
	return m.afterSame()
}

func (m *Match) overflowSeat() int {
	if p := m.p(m.TurnSeat); len(p.Hand) > m.cat.C.HandMax {
		return p.Seat
	}
	for i := range m.Players {
		if len(m.Players[i].Hand) > m.cat.C.HandMax {
			return i
		}
	}
	return -1
}

func (m *Match) afterSame() error {
	if seat := m.overflowSeat(); seat >= 0 {
		m.Phase = "discard"
		m.Await = &Await{Kind: "discard", Seat: seat, Prompt: "手牌超过 5 张，请弃到 5 张", Options: map[string]any{"after": "same"}}
		return nil
	}
	p := m.p(m.TurnSeat)
	m.Phase = "trade"
	m.Await = &Await{Kind: "trade", Seat: p.Seat, Prompt: "可以向一名玩家提出一次交易，或跳过"}
	return nil
}

func (m *Match) actSameTile(seat int, msg map[string]any) error {
	if m.Phase != "same_tile" || seat != m.TurnSeat {
		return ErrBadAction
	}
	to := intFrom(msg["toSeat"])
	ok := false
	if m.Await != nil {
		for _, s := range intSlice(m.Await.Options["seats"]) {
			if s == to {
				ok = true
			}
		}
	}
	if !ok {
		return ErrBadAction
	}
	m.draw(m.p(seat), 1)
	m.draw(m.p(to), 1)
	return m.afterSame()
}

func (m *Match) actTrade(seat int, msg map[string]any) error {
	if m.Phase != "trade" || seat != m.TurnSeat {
		return ErrBadAction
	}
	to := intFrom(msg["toSeat"])
	if to < 0 || to >= len(m.Players) || to == seat {
		return ErrBadAction
	}
	m.Phase = "trade_reply"
	m.Await = &Await{Kind: "trade_reply", Seat: to, Prompt: m.p(seat).Username + " 提出交易", Options: map[string]any{
		"from": seat, "offer": msg["offer"], "want": msg["want"],
	}}
	return nil
}

func (m *Match) actTradeReply(seat int, msg map[string]any) error {
	if m.Phase != "trade_reply" || m.Await == nil || m.Await.Seat != seat {
		return ErrBadAction
	}
	accept, _ := msg["accept"].(bool)
	from := intFrom(m.Await.Options["from"])
	if accept {
		if err := m.settleTrade(from, seat, m.Await.Options["offer"], m.Await.Options["want"]); err != nil {
			return err
		}
		m.log("%s 接受了交易", m.p(seat).Username)
	} else {
		m.log("%s 拒绝了交易", m.p(seat).Username)
	}
	return m.endTurn()
}

func (m *Match) settleTrade(from, to int, offer, want any) error {
	off := asBag(offer)
	w := asBag(want)
	a, b := m.p(from), m.p(to)
	if a.Cash < off.Cash || b.Cash < w.Cash || a.Renqing < off.Renqing || b.Renqing < w.Renqing {
		return ErrNeedCash
	}
	for _, ind := range Industries {
		if a.Shares[ind] < off.Shares[ind] || b.Shares[ind] < w.Shares[ind] {
			return ErrBadAction
		}
	}
	a.Cash -= off.Cash
	b.Cash += off.Cash
	b.Cash -= w.Cash
	a.Cash += w.Cash
	m.addRQ(a, -off.Renqing)
	m.addRQ(b, off.Renqing)
	m.addRQ(b, -w.Renqing)
	m.addRQ(a, w.Renqing)
	for _, ind := range Industries {
		a.Shares[ind] -= off.Shares[ind]
		b.Shares[ind] += off.Shares[ind]
		b.Shares[ind] -= w.Shares[ind]
		a.Shares[ind] += w.Shares[ind]
	}
	return nil
}

func (m *Match) actSkip(seat int) error {
	if seat != m.TurnSeat {
		return ErrBadAction
	}
	switch m.Phase {
	case "buy", "bank", "swap_tile", "trade", "extra_buy", "swing", "force_sell":
		if m.Phase == "trade" {
			return m.endTurn()
		}
		if m.Phase == "force_sell" {
			return ErrBadAction
		}
		return m.afterLand(m.p(seat))
	default:
		return ErrBadAction
	}
}

func (m *Match) actEvent(seat int, msg map[string]any) error {
	if m.Phase != "event" || seat != m.TurnSeat || m.Await == nil {
		return ErrBadAction
	}
	side, _ := msg["side"].(string)
	id := intFrom(m.Await.Options["id"])
	card := m.findEvent(id)
	if card == nil {
		return ErrBadAction
	}
	eff := card.A
	if side == "b" {
		eff = card.B
	} else if side != "a" {
		return ErrBadAction
	}
	p := m.p(seat)
	if eff.Cash < 0 && p.Cash < -eff.Cash {
		return ErrNeedCash
	}
	m.applyEffect(p, eff, card.Name)
	m.eventDisc[card.Street] = append(m.eventDisc[card.Street], *card)
	return m.maybeDiscardThen(p, "land")
}

func (m *Match) actRisk(seat int, msg map[string]any) error {
	if m.Phase != "risk" || seat != m.TurnSeat || m.Await == nil {
		return ErrBadAction
	}
	p := m.p(seat)
	skip, _ := msg["skip"].(bool)
	id, _ := m.Await.Options["id"].(string)
	if skip {
		if p.Renqing < m.cat.C.DelayCost {
			return ErrBadAction
		}
		m.addRQ(p, -m.cat.C.DelayCost)
		m.log("%s 花人情跳过风险", p.Username)
		m.riskDisc = append(m.riskDisc, id)
		return m.afterLand(p)
	}
	m.riskDisc = append(m.riskDisc, id)
	return m.applyRisk(p, id, msg)
}

func (m *Match) applyRisk(p *Player, id string, msg map[string]any) error {
	switch id {
	case "pay4":
		m.pay(p, 4, false)
	case "drop":
		ind := maxShareInd(p)
		if ind == "" {
			m.pay(p, 3, false)
		} else {
			d := m.rng.Intn(6) + 1
			delta := -1
			if d >= 4 {
				delta = -2
			}
			m.Prices[ind] = clampPrice(m.cat.C, m.Prices[ind]+delta)
		}
	case "rq-2":
		m.addRQ(p, -2)
	case "discard":
		if len(p.Hand) == 0 {
			m.pay(p, 3, false)
		} else {
			card, _ := msg["card"].(string)
			if !removeCard(p, card) {
				m.Phase = "risk"
				m.Await.Options["needCard"] = true
				return nil
			}
			m.discard = append(m.discard, card)
		}
	case "early":
		acc := soonest(p)
		if acc == nil {
			m.pay(p, 4, false)
		} else {
			acc.Remain--
			if acc.Remain <= 0 {
				m.dueResume = "land"
				m.enterDue(acc)
				if m.Phase != "due" {
					return m.afterLand(p)
				}
				return nil
			}
		}
	case "slow":
		p.SlowNext = true
	case "pay3rq":
		m.pay(p, 3, false)
		m.addRQ(p, -2)
	case "extrabuy":
		if maxShareInd(p) == "" {
			p.Cash += 4
			return m.afterLand(p)
		}
		m.Phase = "extra_buy"
		m.Await = &Await{Kind: "extra_buy", Seat: p.Seat, Prompt: "可以买 1 份已持有的行业，或跳过"}
		return nil
	case "forcesell":
		if maxShareInd(p) == "" {
			m.pay(p, 3, false)
		} else {
			m.Phase = "force_sell"
			m.Await = &Await{Kind: "force_sell", Seat: p.Seat, Prompt: "必须卖 1 份给银行"}
			return nil
		}
	case "swing":
		m.Phase = "swing"
		m.Await = &Await{Kind: "swing", Seat: p.Seat, Prompt: "指定一个行业掷骰改价"}
		return nil
	}
	m.log("%s 结算风险 %s", p.Username, riskName(m.cat, id))
	return m.afterLand(p)
}

func (m *Match) actBuy(seat int, msg map[string]any) error {
	if (m.Phase != "buy" && m.Phase != "bank") || seat != m.TurnSeat {
		return ErrBadAction
	}
	ind, _ := msg["industry"].(string)
	if m.Phase == "buy" && m.Await != nil {
		want, _ := m.Await.Options["industry"].(string)
		if ind != want {
			return ErrBadAction
		}
	}
	if !m.buy(m.p(seat), ind) {
		return ErrNeedCash
	}
	if m.Phase == "bank" {
		return m.afterLand(m.p(seat))
	}
	return m.afterLand(m.p(seat))
}

func (m *Match) actSell(seat int, msg map[string]any) error {
	if m.Phase != "bank" || seat != m.TurnSeat {
		return ErrBadAction
	}
	ind, _ := msg["industry"].(string)
	if !m.sell(m.p(seat), ind) {
		return ErrBadAction
	}
	return m.afterLand(m.p(seat))
}

func (m *Match) actBankDue(seat int, msg map[string]any) error {
	if m.Phase != "bank" || seat != m.TurnSeat {
		return ErrBadAction
	}
	acc := m.findAcc(intFrom(msg["accountId"]))
	if acc == nil || acc.Owner != seat || acc.Due {
		return ErrBadAction
	}
	m.dueResume = "land"
	m.enterDue(acc)
	if m.Phase != "due" {
		return m.afterLand(m.p(seat))
	}
	return nil
}

func (m *Match) actSwapTile(seat int, msg map[string]any) error {
	if m.Phase != "swap_tile" || seat != m.TurnSeat {
		return ErrBadAction
	}
	card, _ := msg["card"].(string)
	p := m.p(seat)
	if !removeCard(p, card) {
		return ErrBadAction
	}
	m.discard = append(m.discard, card)
	m.draw(p, 2)
	return m.maybeDiscardThen(p, "land")
}

func (m *Match) actForceSell(seat int, msg map[string]any) error {
	if m.Phase != "force_sell" || seat != m.TurnSeat {
		return ErrBadAction
	}
	if !m.sell(m.p(seat), str(msg["industry"])) {
		return ErrBadAction
	}
	return m.afterLand(m.p(seat))
}

func (m *Match) actExtraBuy(seat int, msg map[string]any) error {
	if m.Phase != "extra_buy" || seat != m.TurnSeat {
		return ErrBadAction
	}
	ind := str(msg["industry"])
	if m.p(seat).Shares[ind] <= 0 || !m.buy(m.p(seat), ind) {
		return ErrBadAction
	}
	return m.afterLand(m.p(seat))
}

func (m *Match) actSwing(seat int, msg map[string]any) error {
	if m.Phase != "swing" || seat != m.TurnSeat {
		return ErrBadAction
	}
	ind := str(msg["industry"])
	if m.Prices[ind] == 0 && ind != "food" {
		return ErrBadAction
	}
	d := m.rng.Intn(6) + 1
	delta := 1
	if d <= 2 {
		delta = -1
	}
	m.Prices[ind] = clampPrice(m.cat.C, m.Prices[ind]+delta)
	return m.afterLand(m.p(seat))
}

func (m *Match) actDue(seat int, msg map[string]any) error {
	if m.Phase != "due" || m.Await == nil || m.Await.Seat != seat {
		return ErrBadAction
	}
	acc := m.findAcc(intFrom(m.Await.Options["accountId"]))
	if acc == nil {
		return ErrBadAction
	}
	choice, _ := msg["choice"].(string)
	p := m.p(seat)
	if choice == "delay" {
		if acc.Good || p.Renqing < m.cat.C.DelayCost {
			return ErrBadAction
		}
		m.addRQ(p, -m.cat.C.DelayCost)
		acc.Due = false
		acc.Remain = m.cat.C.DelayRemain
		m.log("%s 拖延坏账", p.Username)
	} else {
		m.resolveAcc(acc, false)
	}
	return m.continueAfterDue()
}

func (m *Match) enterDue(acc *Account) {
	acc.Due = true
	acc.Remain = 0
	owner := m.p(acc.Owner)
	if acc.Good {
		m.resolveAcc(acc, false)
		return
	}
	m.Phase = "due"
	m.Await = &Await{Kind: "due", Seat: acc.Owner, Prompt: "坏账到期：立刻结算，或花 2 人情拖延", Options: map[string]any{
		"accountId": acc.ID, "canDelay": owner.Renqing >= m.cat.C.DelayCost,
	}}
}

func (m *Match) continueAfterDue() error {
	switch m.dueResume {
	case "end":
		return m.flushDueOrNext()
	case "play":
		return m.actSkipPlay(m.TurnSeat)
	default:
		return m.afterLand(m.p(m.TurnSeat))
	}
}

func (m *Match) resolveAcc(acc *Account, endgame bool) {
	p := m.p(acc.Owner)
	if acc.Good {
		if acc.Cash > 0 {
			p.Cash += acc.Cash
		}
	} else {
		if acc.Cash < 0 {
			m.pay(p, -acc.Cash, endgame)
		}
		if acc.Renqing < 0 {
			m.addRQ(p, acc.Renqing)
		}
		if acc.Slow {
			p.SlowNext = true
		}
	}
	m.removeAcc(acc)
	m.log("%s 结算后账 %s", p.Username, acc.Name)
}

func (m *Match) settleDebt(p *Player) {
	if p.Debt <= 0 {
		return
	}
	owed := p.Debt
	p.Debt = 0
	need := owed
	pay := min(p.Cash, need)
	p.Cash -= pay
	need -= pay
	for need > 0 {
		ind := maxShareInd(p)
		if ind == "" {
			break
		}
		p.Shares[ind]--
		p.Cash += m.Prices[ind]
		m.Prices[ind] = clampPrice(m.cat.C, m.Prices[ind]-1)
		pay = min(p.Cash, need)
		p.Cash -= pay
		need -= pay
	}
	if need > 0 {
		m.addRQ(p, -2)
		m.log("%s 未能偿还欠账，失去 2 人情", p.Username)
		return
	}
	m.log("%s 偿还欠账 %d", p.Username, owed)
}

func (m *Match) endTurn() error {
	p := m.p(m.TurnSeat)
	m.settleDebt(p)
	for i := range p.Accounts {
		acc := &p.Accounts[i]
		if acc.HungTurn == m.TurnSeq {
			continue
		}
		acc.Remain--
		if acc.Remain <= 0 {
			m.pendingDue = append(m.pendingDue, acc.ID)
		}
	}
	m.dueResume = "end"
	return m.flushDueOrNext()
}

func (m *Match) flushDueOrNext() error {
	for len(m.pendingDue) > 0 {
		id := m.pendingDue[0]
		m.pendingDue = m.pendingDue[1:]
		acc := m.findAcc(id)
		if acc == nil {
			continue
		}
		if acc.Good {
			m.resolveAcc(acc, false)
			continue
		}
		m.dueResume = "end"
		m.enterDue(acc)
		if m.Phase == "due" {
			return nil
		}
	}
	return m.nextTurn()
}

func (m *Match) nextTurn() error {
	n := len(m.Players)
	next := (m.TurnSeat + 1) % n
	if next == 0 || (m.Round == 1 && next == m.startSeat()) {
		// detect round wrap: all players acted. Start seat is first TurnSeat at round start.
	}
	start := m.startSeat()
	if next == start {
		m.priceRound()
		need := m.Rounds
		if need <= 0 {
			need = m.cat.C.Rounds
		}
		if m.Round >= need {
			m.finish()
			return nil
		}
		m.Round++
	}
	m.TurnSeat = next
	m.beginTurn()
	return nil
}

func (m *Match) startSeat() int { return m.start }

func (m *Match) priceRound() {
	for _, ind := range Industries {
		d := m.rng.Intn(6) + 1
		delta := 0
		if d == 1 {
			delta = -1
		} else if d >= 5 {
			delta = 1
		}
		m.Prices[ind] = clampPrice(m.cat.C, m.Prices[ind]+delta)
	}
	m.log("一轮结束，行业价格波动")
}

func (m *Match) finish() {
	for i := range m.Players {
		p := &m.Players[i]
		left := append([]Account{}, p.Accounts...)
		for j := range left {
			acc := left[j]
			live := m.findAcc(acc.ID)
			if live != nil {
				m.resolveAcc(live, true)
			}
		}
	}
	type row struct {
		seat, score, cash, rq int
	}
	rows := make([]row, len(m.Players))
	for i := range m.Players {
		p := &m.Players[i]
		score := p.Cash
		for _, ind := range Industries {
			score += p.Shares[ind] * m.Prices[ind]
		}
		score += p.Renqing * m.cat.C.RenqingScore
		if p.Cash < 0 {
			missing := -p.Cash
			score = score - p.Cash - (missing+1)/2 // cash already in score; convert 1:1 to 2:1
		}
		p.Score = score
		rows[i] = row{i, score, p.Cash, p.Renqing}
	}
	// rank
	for i := 0; i < len(rows); i++ {
		for j := i + 1; j < len(rows); j++ {
			if rows[j].score > rows[i].score ||
				(rows[j].score == rows[i].score && rows[j].cash > rows[i].cash) ||
				(rows[j].score == rows[i].score && rows[j].cash == rows[i].cash && rows[j].rq > rows[i].rq) {
				rows[i], rows[j] = rows[j], rows[i]
			}
		}
	}
	for r, rw := range rows {
		m.Players[rw.seat].Rank = r + 1
	}
	m.WinnerSeat = rows[0].seat
	m.Phase = "ended"
	m.Await = nil
	m.log("终局，%s 获胜", m.Players[m.WinnerSeat].Username)
}

func (m *Match) buy(p *Player, ind string) bool {
	price, ok := m.Prices[ind]
	if !ok || p.Cash < price {
		return false
	}
	p.Cash -= price
	p.Shares[ind]++
	m.Prices[ind] = clampPrice(m.cat.C, price+1)
	m.log("%s 买入 %s", p.Username, industryName(ind))
	return true
}

func (m *Match) sell(p *Player, ind string) bool {
	if p.Shares[ind] <= 0 {
		return false
	}
	price := m.Prices[ind]
	p.Shares[ind]--
	p.Cash += price
	m.Prices[ind] = clampPrice(m.cat.C, price-1)
	m.log("%s 卖出 %s", p.Username, industryName(ind))
	return true
}

func (m *Match) pay(p *Player, amount int, endgame bool) {
	if amount <= 0 {
		return
	}
	need := amount
	pay := min(p.Cash, need)
	p.Cash -= pay
	need -= pay
	for need > 0 {
		ind := maxShareInd(p)
		if ind == "" {
			break
		}
		p.Shares[ind]--
		p.Cash += m.Prices[ind]
		if !endgame {
			m.Prices[ind] = clampPrice(m.cat.C, m.Prices[ind]-1)
		}
		pay = min(p.Cash, need)
		p.Cash -= pay
		need -= pay
	}
	for need > 0 && p.Renqing > 0 {
		if endgame {
			break
		}
		m.addRQ(p, -2)
		need -= 4
	}
	if need > 0 {
		if endgame {
			p.Cash -= need
		} else {
			p.Debt += need + 2
		}
	}
}

func (m *Match) applyEffect(p *Player, e Effect, name string) {
	if e.Cash > 0 {
		p.Cash += e.Cash
	} else if e.Cash < 0 {
		m.pay(p, -e.Cash, false)
	}
	if e.Renqing != 0 {
		m.addRQ(p, e.Renqing)
	}
	if e.Draw > 0 {
		m.draw(p, e.Draw)
	}
	if e.PriceInd != "" {
		m.Prices[e.PriceInd] = clampPrice(m.cat.C, m.Prices[e.PriceInd]+e.PriceDelta)
	}
	if e.HangGood != nil {
		m.nextAcc++
		die := m.rng.Intn(6) + 1
		remain := 5
		if die <= 2 {
			remain = 3
		} else if die <= 4 {
			remain = 4
		}
		acc := Account{
			ID: m.nextAcc, Owner: p.Seat, Good: *e.HangGood, Cash: e.HangCash,
			Renqing: e.HangRQ, Slow: e.HangSlow, Remain: remain, HungTurn: m.TurnSeq, Name: name,
		}
		p.Accounts = append(p.Accounts, acc)
		m.log("%s 挂上后账 %s（%d）", p.Username, name, remain)
	}
}

func (m *Match) drawEvent(street string) EventCard {
	if len(m.events[street]) == 0 {
		m.events[street] = append(m.events[street], m.eventDisc[street]...)
		m.eventDisc[street] = nil
		m.shuffleEvents(street)
	}
	a := m.events[street]
	card := a[len(a)-1]
	m.events[street] = a[:len(a)-1]
	return card
}

func (m *Match) drawRisk() string {
	if len(m.risks) == 0 {
		m.risks = append(m.risks, m.riskDisc...)
		m.riskDisc = nil
		m.shuffle(m.risks)
	}
	id := m.risks[len(m.risks)-1]
	m.risks = m.risks[:len(m.risks)-1]
	return id
}

func (m *Match) findAcc(id int) *Account {
	for i := range m.Players {
		for j := range m.Players[i].Accounts {
			if m.Players[i].Accounts[j].ID == id {
				return &m.Players[i].Accounts[j]
			}
		}
	}
	return nil
}

func (m *Match) moveAcc(acc *Account, to int) {
	from := acc.Owner
	cp := *acc
	cp.Owner = to
	m.removeAcc(acc)
	m.p(to).Accounts = append(m.p(to).Accounts, cp)
	_ = from
}

func (m *Match) removeAcc(acc *Account) {
	p := m.p(acc.Owner)
	out := p.Accounts[:0]
	for _, a := range p.Accounts {
		if a.ID != acc.ID {
			out = append(out, a)
		}
	}
	p.Accounts = out
}

func (m *Match) findEvent(id int) *EventCard {
	for _, e := range m.cat.Events {
		if e.ID == id {
			cp := e
			return &cp
		}
	}
	return nil
}

func (m *Match) Public(viewer string) map[string]any {
	players := make([]map[string]any, len(m.Players))
	for i, p := range m.Players {
		hand := []string{}
		if p.UserID == viewer {
			hand = append(hand, p.Hand...)
		}
		players[i] = map[string]any{
			"userId": p.UserID, "username": p.Username, "seat": p.Seat,
			"cash": p.Cash, "renqing": p.Renqing, "pos": p.Pos,
			"handN": len(p.Hand), "hand": hand, "shares": p.Shares,
			"accounts": p.Accounts, "debt": p.Debt, "ready": p.Ready,
			"isHost": p.IsHost, "score": p.Score, "rank": p.Rank,
		}
	}
	return map[string]any{
		"players": players, "prices": m.Prices, "round": m.Round,
		"turnSeat": m.TurnSeat, "phase": m.Phase, "await": m.Await,
		"log": m.Log, "tiles": m.cat.Tiles, "winnerSeat": m.WinnerSeat,
		"rounds": m.Rounds,
	}
}

func hasCard(p *Player, c string) bool {
	for _, h := range p.Hand {
		if h == c {
			return true
		}
	}
	return false
}
func removeCard(p *Player, c string) bool {
	for i, h := range p.Hand {
		if h == c {
			p.Hand = append(p.Hand[:i], p.Hand[i+1:]...)
			p.HandN = len(p.Hand)
			return true
		}
	}
	return false
}
func maxShareInd(p *Player) string {
	best, n := "", 0
	for _, ind := range Industries {
		if p.Shares[ind] > n {
			n = p.Shares[ind]
			best = ind
		}
	}
	return best
}
func soonest(p *Player) *Account {
	var best *Account
	for i := range p.Accounts {
		a := &p.Accounts[i]
		if best == nil || a.Remain < best.Remain {
			best = a
		}
	}
	return best
}
func riskName(c Catalog, id string) string {
	for _, r := range c.Risks {
		if r.ID == id {
			return r.Name
		}
	}
	return id
}

type bag struct {
	Cash, Renqing int
	Shares        map[string]int
}

func asBag(v any) bag {
	b := bag{Shares: map[string]int{}}
	m, _ := v.(map[string]any)
	if m == nil {
		return b
	}
	b.Cash = intFrom(m["cash"])
	b.Renqing = intFrom(m["renqing"])
	if sh, ok := m["shares"].(map[string]any); ok {
		for _, ind := range Industries {
			b.Shares[ind] = intFrom(sh[ind])
		}
	}
	return b
}

func intFrom(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	default:
		return 0
	}
}
func str(v any) string { s, _ := v.(string); return s }
func stringSlice(v any) []string {
	arr, _ := v.([]any)
	out := make([]string, 0, len(arr))
	for _, x := range arr {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
func intSlice(v any) []int {
	switch a := v.(type) {
	case []int:
		return a
	case []any:
		out := make([]int, 0, len(a))
		for _, x := range a {
			out = append(out, intFrom(x))
		}
		return out
	}
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (m *Match) AutoDefault() error {
	if m.Await == nil || m.Phase == "ended" {
		return nil
	}
	seat := m.Await.Seat
	if seat < 0 || seat >= len(m.Players) {
		return nil
	}
	uid := m.Players[seat].UserID
	switch m.Phase {
	case "discard":
		p := m.p(seat)
		need := len(p.Hand) - m.cat.C.HandMax
		if need < 1 {
			need = 1
		}
		cards := make([]any, 0, need)
		for i := 0; i < need && i < len(p.Hand); i++ {
			cards = append(cards, p.Hand[len(p.Hand)-1-i])
		}
		return m.Apply(uid, map[string]any{"type": "discard", "cards": cards})
	case "play":
		return m.Apply(uid, map[string]any{"type": "skip_play"})
	case "roll":
		return m.Apply(uid, map[string]any{"type": "roll", "steps": float64(1)})
	case "event":
		return m.Apply(uid, map[string]any{"type": "event", "side": "b"})
	case "risk":
		if p := m.p(seat); p.Renqing >= m.cat.C.DelayCost {
			return m.Apply(uid, map[string]any{"type": "risk", "skip": true})
		}
		card := ""
		if len(m.p(seat).Hand) > 0 {
			card = m.p(seat).Hand[0]
		}
		return m.Apply(uid, map[string]any{"type": "risk", "card": card})
	case "same_tile":
		seats := intSlice(m.Await.Options["seats"])
		if len(seats) == 0 {
			return m.afterSame()
		}
		return m.Apply(uid, map[string]any{"type": "same_tile", "toSeat": float64(seats[0])})
	case "trade_reply":
		return m.Apply(uid, map[string]any{"type": "trade_reply", "accept": false})
	case "due":
		return m.Apply(uid, map[string]any{"type": "due", "choice": "settle"})
	case "force_sell":
		ind := maxShareInd(m.p(seat))
		return m.Apply(uid, map[string]any{"type": "force_sell", "industry": ind})
	case "buy", "bank", "swap_tile", "trade", "extra_buy", "swing":
		return m.Apply(uid, map[string]any{"type": "skip"})
	default:
		return nil
	}
}

// silence unused import if strings used in log names
var _ = strings.TrimSpace
