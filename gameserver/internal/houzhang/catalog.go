package houzhang

import (
	_ "embed"
	"encoding/json"
)

//go:embed data/constants.json
var constantsJSON []byte

//go:embed data/map.json
var mapJSON []byte

//go:embed data/events.json
var eventsJSON []byte

//go:embed data/risks.json
var risksJSON []byte

//go:embed data/actions.json
var actionsJSON []byte

type Constants struct {
	Players       int    `json:"players"`
	Rounds        int    `json:"rounds"`
	StartCash     int    `json:"startCash"`
	StartRenqing  int    `json:"startRenqing"`
	StartHand     int    `json:"startHand"`
	HandMax       int    `json:"handMax"`
	RenqingMin    int    `json:"renqingMin"`
	RenqingMax    int    `json:"renqingMax"`
	RenqingScore  int    `json:"renqingScore"`
	PriceStart    int    `json:"priceStart"`
	PriceMin      int    `json:"priceMin"`
	PriceMax      int    `json:"priceMax"`
	GateCash      int    `json:"gateCash"`
	DelayCost     int    `json:"delayCost"`
	DelayRemain   int    `json:"delayRemain"`
	ForceReduce   int    `json:"forceReduce"`
	HelpGoodPay   int    `json:"helpGoodPayOwner"`
	HelpBadRQ     int    `json:"helpBadRenqing"`
	HelpBadDraw   int    `json:"helpBadDraw"`
	PassDraw      int    `json:"passReceiverDraw"`
}

type Tile struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Street   string `json:"street,omitempty"`
	Industry string `json:"industry,omitempty"`
	Renqing  int    `json:"renqing,omitempty"`
	Cash     int    `json:"cash,omitempty"`
	Draw     int    `json:"draw,omitempty"`
	Discard  int    `json:"discard,omitempty"`
}

type rawEvent struct {
	ID     int    `json:"id"`
	Street string `json:"street"`
	Name   string `json:"name"`
	A      string `json:"a"`
	B      string `json:"b"`
	Hang   string `json:"hang"`
}

type rawRisk struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Count  int    `json:"count"`
	Effect string `json:"effect"`
}

type rawAction struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Count  int    `json:"count"`
	Effect string `json:"effect"`
}

type Effect struct {
	Cash      int    `json:"cash,omitempty"`
	Renqing   int    `json:"renqing,omitempty"`
	Draw      int    `json:"draw,omitempty"`
	PriceInd  string `json:"priceInd,omitempty"`
	PriceDelta int   `json:"priceDelta,omitempty"`
	HangGood  *bool  `json:"hangGood,omitempty"`
	HangCash  int    `json:"hangCash,omitempty"`
	HangRQ    int    `json:"hangRQ,omitempty"`
	HangSlow  bool   `json:"hangSlow,omitempty"`
}

type EventCard struct {
	ID     int    `json:"id"`
	Street string `json:"street"`
	Name   string `json:"name"`
	A      Effect `json:"a"`
	B      Effect `json:"b"`
	TextA  string `json:"textA"`
	TextB  string `json:"textB"`
}

type Catalog struct {
	C      Constants
	Tiles  []Tile
	Events []EventCard
	Risks  []rawRisk
	Actions []rawAction
}

func boolPtr(v bool) *bool { return &v }

func LoadCatalog() Catalog {
	var c Constants
	_ = json.Unmarshal(constantsJSON, &c)
	var tiles []Tile
	_ = json.Unmarshal(mapJSON, &tiles)
	var rawE []rawEvent
	_ = json.Unmarshal(eventsJSON, &rawE)
	var risks []rawRisk
	_ = json.Unmarshal(risksJSON, &risks)
	var actions []rawAction
	_ = json.Unmarshal(actionsJSON, &actions)

	events := make([]EventCard, 0, len(rawE))
	for _, e := range rawE {
		events = append(events, EventCard{
			ID: e.ID, Street: e.Street, Name: e.Name,
			A: eventSideA(e), B: eventSideB(e),
			TextA: e.A, TextB: e.B,
		})
	}
	return Catalog{C: c, Tiles: tiles, Events: events, Risks: risks, Actions: actions}
}

func eventSideA(e rawEvent) Effect {
	switch e.ID {
	case 1:
		return Effect{PriceInd: "food", PriceDelta: 1}
	case 2, 5, 8, 14, 20, 23:
		return Effect{Cash: -3, HangGood: boolPtr(true), HangCash: 6}
	case 3, 4, 10, 11, 16, 21, 22:
		return Effect{Cash: 6, HangGood: boolPtr(false), HangCash: -3}
	case 6, 12, 24:
		return Effect{Cash: 5, HangGood: boolPtr(false), HangRQ: -1}
	case 7:
		return Effect{PriceInd: "house", PriceDelta: -1, Cash: 4}
	case 9:
		return Effect{Cash: 7, HangGood: boolPtr(false), HangCash: -3}
	case 13:
		return Effect{PriceInd: "tech", PriceDelta: 1}
	case 15:
		return Effect{Cash: 6, HangGood: boolPtr(false), HangCash: -3}
	case 17, 18:
		return Effect{Cash: 5, HangGood: boolPtr(false), HangSlow: true}
	case 19:
		return Effect{PriceInd: "show", PriceDelta: 1}
	default:
		return Effect{}
	}
}

func eventSideB(e rawEvent) Effect {
	switch e.ID {
	case 1, 19:
		return Effect{Cash: 3}
	case 2, 3, 5, 6, 11, 12, 14, 20, 21, 23, 24:
		return Effect{Cash: 2}
	case 4:
		return Effect{Renqing: -1, Cash: 1}
	case 7, 10, 16, 22:
		return Effect{Renqing: 1}
	case 8:
		return Effect{Cash: -2}
	case 9:
		return Effect{Cash: 1, Renqing: 1}
	case 13, 17:
		return Effect{Draw: 1}
	case 15:
		return Effect{Cash: -1, Renqing: 1}
	case 18:
		return Effect{Cash: 1, Renqing: 1}
	default:
		return Effect{}
	}
}

var Industries = []string{"food", "house", "tech", "show"}

func industryName(id string) string {
	switch id {
	case "food":
		return "餐饮"
	case "house":
		return "房产"
	case "tech":
		return "科技"
	case "show":
		return "文娱"
	default:
		return id
	}
}
