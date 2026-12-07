package events

import "strings"

// Market is written when the commander opens a commodity market. The journal line has only
// the station; the game writes the whole market at the same time to Market.json in the
// journal folder (see journal.ReadMarket), which overwrites it at the next market visit.
type MarketEvent struct {
	Base
	MarketID    int64  `json:"MarketID"`
	StationName string `json:"StationName"`
	StationType string `json:"StationType"`
	StarSystem  string `json:"StarSystem"`
	// Only at fleet carriers: who may dock (all, none, friends, squadron, squadronfriends).
	CarrierDockingAccess string `json:"CarrierDockingAccess"`
	// Only in Market.json, never in the journal line.
	Items []MarketItem `json:"Items"`
}

// MarketItem is one commodity of a market. BuyPrice and Stock are what the market sells
// (the commander buys at BuyPrice), SellPrice and Demand what it buys. At a fleet carrier
// these are the owner's sell and buy orders.
type MarketItem struct {
	ID                 int64  `json:"id"`
	Name               string `json:"Name"` // "$steel_name;"; see CommoditySymbol
	Name_Localised     string `json:"Name_Localised"`
	Category           string `json:"Category"`
	Category_Localised string `json:"Category_Localised"`
	BuyPrice           int64  `json:"BuyPrice"`
	SellPrice          int64  `json:"SellPrice"`
	MeanPrice          int64  `json:"MeanPrice"`
	StockBracket       int    `json:"StockBracket"`
	DemandBracket      int    `json:"DemandBracket"`
	Stock              int64  `json:"Stock"`
	Demand             int64  `json:"Demand"`
	Consumer           bool   `json:"Consumer"`
	Producer           bool   `json:"Producer"`
	Rare               bool   `json:"Rare"`
}

// MarketBuy is written when the commander buys from a market.
type MarketBuyEvent struct {
	Base
	MarketID       int64  `json:"MarketID"`
	Type           string `json:"Type"` // commodity symbol, "steel"
	Type_Localised string `json:"Type_Localised"`
	Count          int64  `json:"Count"`
	BuyPrice       int64  `json:"BuyPrice"`
	TotalCost      int64  `json:"TotalCost"`
}

// MarketSell is written when the commander sells to a market.
type MarketSellEvent struct {
	Base
	MarketID       int64  `json:"MarketID"`
	Type           string `json:"Type"` // commodity symbol, "steel"
	Type_Localised string `json:"Type_Localised"`
	Count          int64  `json:"Count"`
	SellPrice      int64  `json:"SellPrice"`
	TotalSale      int64  `json:"TotalSale"`
	AvgPricePaid   int64  `json:"AvgPricePaid"`
	IllegalGoods   bool   `json:"IllegalGoods"`
	StolenGoods    bool   `json:"StolenGoods"`
	// Sold at the black market (at a carrier: Secure Trading), not the commodity market.
	BlackMarket bool `json:"BlackMarket"`
}

// CommoditySymbol turns a commodity name as Market.json writes it ("$steel_name;") into the
// symbol MarketBuy and MarketSell use ("steel"). Symbols are compared in lower case.
func CommoditySymbol(name string) string {
	name = strings.TrimPrefix(name, "$")
	name = strings.TrimSuffix(name, ";")
	name = strings.TrimSuffix(name, "_name")
	return strings.ToLower(name)
}

type (
	MarketParser     = JSONParser[MarketEvent]
	MarketBuyParser  = JSONParser[MarketBuyEvent]
	MarketSellParser = JSONParser[MarketSellEvent]
)
