package journal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadMarket(t *testing.T) {
	dir := t.TempDir()
	if _, err := ReadMarket(dir); err == nil {
		t.Fatal("expected an error without Market.json")
	}

	// Shortened from the Market.json of RST Vanguard on 2026-12-07.
	data := `{ "timestamp":"2026-12-07T17:02:23Z", "event":"Market", "MarketID":3706017536, "StationName":"J9L-T5W", "StationType":"FleetCarrier", "CarrierDockingAccess":"friends", "StarSystem":"Sowiio", "Items":[ 
{ "id":128049166, "Name":"$water_name;", "Name_Localised":"Water", "Category":"$MARKET_category_chemicals;", "Category_Localised":"Chemicals", "BuyPrice":260, "SellPrice":0, "MeanPrice":0, "StockBracket":0, "DemandBracket":0, "Stock":0, "Demand":0, "Consumer":false, "Producer":false, "Rare":false }, 
{ "id":128049204, "Name":"$steel_name;", "Name_Localised":"Steel", "Category":"$MARKET_category_metals;", "Category_Localised":"Metals", "BuyPrice":4179, "SellPrice":0, "MeanPrice":0, "StockBracket":2, "DemandBracket":0, "Stock":1144, "Demand":0, "Consumer":false, "Producer":true, "Rare":false }
 ] }`
	if err := os.WriteFile(filepath.Join(dir, MarketFile), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	market, err := ReadMarket(dir)
	if err != nil {
		t.Fatal(err)
	}
	if market.Timestamp != "2026-12-07T17:02:23Z" || market.MarketID != 3706017536 || len(market.Items) != 2 {
		t.Fatalf("market = %+v", market)
	}
	if steel := market.Items[1]; steel.Name_Localised != "Steel" || steel.Stock != 1144 || steel.BuyPrice != 4179 {
		t.Fatalf("steel = %+v", steel)
	}
}
