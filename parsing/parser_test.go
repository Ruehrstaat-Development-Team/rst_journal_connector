package parsing

import (
	"testing"

	"git.nemorit.de/Ruehrstaat/rst_journal_connector/parsing/events"
)

func TestParseCarrierEvents(t *testing.T) {
	tests := map[string]func(events.Event) bool{
		`{"timestamp":"2026-12-07T10:00:00Z","event":"CarrierJumpRequest","CarrierType":"FleetCarrier","CarrierID":3700005632,"SystemName":"Paesui Xena","Body":"Paesui Xena A","SystemAddress":7269634680241,"BodyID":1,"DepartureTime":"2026-12-07T10:15:00Z"}`: func(e events.Event) bool {
			jump, ok := e.(events.CarrierJumpRequestEvent)
			return ok && jump.CarrierID == 3700005632 && jump.Body == "Paesui Xena A" && jump.GetTimestamp() == "2026-12-07T10:00:00Z"
		},
		`{"timestamp":"2026-12-07T10:00:00Z","event":"CarrierJumpCancelled","CarrierType":"FleetCarrier","CarrierID":3700005632}`: func(e events.Event) bool {
			cancel, ok := e.(events.CarrierJumpCancelledEvent)
			return ok && cancel.CarrierID == 3700005632
		},
		`{"timestamp":"2026-12-07T10:00:00Z","event":"CarrierDockingPermission","CarrierType":"FleetCarrier","CarrierID":3700005632,"DockingAccess":"squadronfriends","AllowNotorious":true}`: func(e events.Event) bool {
			docking, ok := e.(events.CarrierDockingPermissionEvent)
			return ok && docking.DockingAccess == "squadronfriends" && docking.AllowNotorious
		},
		`{"timestamp":"2026-12-07T10:00:00Z","event":"CarrierCrewServices","CarrierType":"FleetCarrier","CarrierID":3700005632,"CrewRole":"Refuel","Operation":"Activate","CrewName":"Dodie Rush"}`: func(e events.Event) bool {
			crew, ok := e.(events.CarrierCrewServicesEvent)
			return ok && crew.CrewRole == "Refuel" && crew.Operation == "Activate" && crew.GetType() == "CarrierCrewServices"
		},
		`{"timestamp":"2026-12-07T10:00:00Z","event":"CarrierNameChange","CarrierType":"FleetCarrier","CarrierID":3700005632,"Callsign":"XFF-ABC","Name":"RUEHRSTAAT"}`: func(e events.Event) bool {
			name, ok := e.(events.CarrierNameChangeEvent)
			return ok && name.Callsign == "XFF-ABC" && name.Name == "RUEHRSTAAT"
		},
		`{"timestamp":"2026-12-07T10:00:00Z","event":"CarrierStats","CarrierType":"FleetCarrier","CarrierID":3700005632,"Callsign":"XFF-ABC","Name":"RUEHRSTAAT","DockingAccess":"all","FuelLevel":292,"SpaceUsage":{"TotalCapacity":25000,"Crew":6370,"Cargo":8192,"CargoSpaceReserved":0,"ShipPacks":0,"ModulePacks":456,"FreeSpace":9982},"Finance":{"CarrierBalance":2000000000,"ReserveBalance":1000},"Crew":[{"CrewRole":"Refuel","Activated":true,"Enabled":true,"CrewName":"A"}]}`: func(e events.Event) bool {
			stats, ok := e.(events.CarrierStatsEvent)
			return ok && stats.Finance.CarrierBalance == 2000000000 && stats.Finance.ReserveBalance == 1000 && stats.FuelLevel == 292 && len(stats.Crew) == 1 && stats.Crew[0].Activated &&
				stats.SpaceUsage.Cargo == 8192 && stats.SpaceUsage.TotalCapacity == 25000
		},
		`{ "timestamp":"2026-12-07T10:00:00Z", "event":"CarrierFinance", "CarrierID":3700005632, "TaxRate":0, "CarrierBalance":28968833, "ReserveBalance":1000000, "AvailableBalance":27968833, "ReservePercent":5 }`: func(e events.Event) bool {
			finance, ok := e.(events.CarrierFinanceEvent)
			return ok && finance.CarrierID == 3700005632 && finance.CarrierBalance == 28968833 && finance.ReserveBalance == 1000000 && finance.AvailableBalance == 27968833 && finance.ReservePercent == 5
		},
		// From the commander's journal.
		`{ "timestamp":"2026-10-21T19:58:07Z", "event":"CarrierBankTransfer", "CarrierID":3706017536, "CarrierType":"FleetCarrier", "Deposit":685100000, "PlayerBalance":472831358, "CarrierBalance":608308193 }`: func(e events.Event) bool {
			transfer, ok := e.(events.CarrierBankTransferEvent)
			return ok && transfer.CarrierID == 3706017536 && transfer.Deposit == 685100000 && transfer.Withdraw == 0 && transfer.CarrierBalance == 608308193
		},
		`{ "timestamp":"2026-04-06T20:02:00Z", "event":"CarrierDepositFuel", "CarrierID":3700821248, "Amount":846, "Total":1000 }`: func(e events.Event) bool {
			fuel, ok := e.(events.CarrierDepositFuelEvent)
			return ok && fuel.CarrierID == 3700821248 && fuel.Amount == 846 && fuel.Total == 1000
		},
		`{"timestamp":"2026-12-07T16:51:00Z","event":"CarrierLocation","CarrierType":"FleetCarrier","CarrierID":3706017536,"StarSystem":"Sowiio","SystemAddress":1458376217306,"BodyID":8}`: func(e events.Event) bool {
			location, ok := e.(events.CarrierLocationEvent)
			return ok && location.CarrierID == 3706017536 && location.StarSystem == "Sowiio" && location.CarrierType == "FleetCarrier"
		},
		`{"timestamp":"2026-12-07T16:51:22Z","event":"Location","Docked":true,"StationName":"RRST","StationType":"FleetCarrier","MarketID":3700821248,"StationServices":["dock","commodities"],"StarSystem":"Synuefe FR-L c24-27","SystemAddress":1,"Body":"Synuefe FR-L c24-27 1 a","BodyID":10,"BodyType":"Planet"}`: func(e events.Event) bool {
			location, ok := e.(events.LocationEvent)
			return ok && location.Docked && location.MarketID == 3700821248 && location.Body == "Synuefe FR-L c24-27 1 a" && len(location.StationServices) == 2
		},
		`{ "timestamp":"2026-12-07T17:02:23Z", "event":"Market", "MarketID":3706017536, "StationName":"J9L-T5W", "StationType":"FleetCarrier", "CarrierDockingAccess":"friends", "StarSystem":"Sowiio" }`: func(e events.Event) bool {
			market, ok := e.(events.MarketEvent)
			return ok && market.MarketID == 3706017536 && market.StationType == "FleetCarrier" && market.CarrierDockingAccess == "friends" && market.Items == nil
		},
		`{ "timestamp":"2026-04-15T19:40:00Z", "event":"MarketBuy", "MarketID":3706017536, "Type":"steel", "Type_Localised":"Steel", "Count":720, "BuyPrice":4179, "TotalCost":3008880 }`: func(e events.Event) bool {
			buy, ok := e.(events.MarketBuyEvent)
			return ok && buy.Type == "steel" && buy.Count == 720 && buy.MarketID == 3706017536
		},
		`{ "timestamp":"2026-04-15T19:41:00Z", "event":"MarketSell", "MarketID":3706017536, "Type":"tritium", "Count":10, "SellPrice":51294, "TotalSale":512940, "AvgPricePaid":0, "BlackMarket":true }`: func(e events.Event) bool {
			sell, ok := e.(events.MarketSellEvent)
			return ok && sell.Type == "tritium" && sell.Count == 10 && sell.BlackMarket
		},
	}

	// From the commander's journal (resources shortened).
	tests[`{ "timestamp":"2026-12-07T16:52:07Z", "event":"ColonisationConstructionDepot", "MarketID":3960461314, "ConstructionProgress":0.206666, "ConstructionComplete":false, "ConstructionFailed":false, "ResourcesRequired":[ { "Name":"$aluminium_name;", "Name_Localised":"Aluminium", "RequiredAmount":1033, "ProvidedAmount":0, "Payment":3239 }, { "Name":"$steel_name;", "Name_Localised":"Steel", "RequiredAmount":2437, "ProvidedAmount":1232, "Payment":5057 } ] }`] = func(e events.Event) bool {
		depot, ok := e.(events.ColonisationConstructionDepotEvent)
		return ok && depot.MarketID == 3960461314 && depot.ConstructionProgress > 0.2 && len(depot.ResourcesRequired) == 2 &&
			depot.ResourcesRequired[1].RequiredAmount == 2437 && depot.ResourcesRequired[1].ProvidedAmount == 1232 && events.CommoditySymbol(depot.ResourcesRequired[1].Name) == "steel"
	}
	tests[`{ "timestamp":"2026-04-15T19:55:03Z", "event":"ColonisationContribution", "MarketID":3960461314, "Contributions":[ { "Name":"$Steel_name;", "Name_Localised":"Steel", "Amount":1232 } ] }`] = func(e events.Event) bool {
		c, ok := e.(events.ColonisationContributionEvent)
		return ok && c.MarketID == 3960461314 && len(c.Contributions) == 1 && c.Contributions[0].Amount == 1232
	}
	tests[`{ "timestamp":"2026-04-12T20:37:21Z", "event":"Cargo", "Vessel":"Ship", "Count":1232 }`] = func(e events.Event) bool {
		c, ok := e.(events.CargoEvent)
		return ok && c.Vessel == "Ship" && c.Count == 1232 && c.Inventory == nil
	}
	tests[`{ "timestamp":"2026-04-12T20:42:05Z", "event":"CargoTransfer", "Transfers":[ { "Type":"steel", "Count":1144, "Direction":"tocarrier" }, { "Type":"copper", "Count":88, "Direction":"tocarrier" } ] }`] = func(e events.Event) bool {
		c, ok := e.(events.CargoTransferEvent)
		return ok && len(c.Transfers) == 2 && c.Transfers[0].Type == "steel" && c.Transfers[0].Count == 1144 && c.Transfers[1].Direction == events.CargoToCarrier
	}
	tests[`{ "timestamp":"2026-03-31T22:56:52Z", "event":"Undocked", "StationName":"RRST", "StationType":"FleetCarrier", "MarketID":3700821248, "Taxi":false, "Multicrew":false }`] = func(e events.Event) bool {
		u, ok := e.(events.UndockedEvent)
		return ok && u.MarketID == 3700821248 && u.StationType == "FleetCarrier"
	}

	// From the commander's journal: the Lhou Mans goal on 2026-05-18.
	tests[`{ "timestamp":"2026-05-18T21:27:37Z", "event":"CommunityGoal", "CurrentGoals":[ { "CGID":848, "Title":"Lhou Mans Starport Repairs Initiative", "SystemName":"Lhou Mans", "MarketName":"Ryman Enterprise", "Expiry":"2026-05-21T07:00:00Z", "IsComplete":false, "CurrentTotal":169061810, "PlayerContribution":1033, "NumContributors":23287, "TopTier":{ "Name":"Tier 5", "Bonus":"" }, "TopRankSize":10, "PlayerInTopRank":false, "TierReached":"Tier 3", "PlayerPercentileBand":75, "Bonus":100000000 } ] }`] = func(e events.Event) bool {
		cg, ok := e.(events.CommunityGoalEvent)
		if !ok || len(cg.CurrentGoals) != 1 {
			return false
		}
		g := cg.CurrentGoals[0]
		return g.CGID == 848 && g.MarketName == "Ryman Enterprise" && g.SystemName == "Lhou Mans" && g.Expiry == "2026-05-21T07:00:00Z" && !g.IsComplete &&
			g.CurrentTotal == 169061810 && g.PlayerContribution == 1033 && g.NumContributors == 23287 && g.TopTier.Name == "Tier 5" && g.TierReached == "Tier 3" &&
			g.PlayerPercentileBand == 75 && g.Bonus == 100000000
	}
	tests[`{ "timestamp":"2026-05-18T18:31:18Z", "event":"CommunityGoalJoin", "CGID":848, "Name":"Lhou Mans Starport Repairs Initiative", "System":"Lhou Mans" }`] = func(e events.Event) bool {
		j, ok := e.(events.CommunityGoalJoinEvent)
		return ok && j.CGID == 848 && j.System == "Lhou Mans"
	}
	// Not in the commander's journal yet; the fields as the journal documentation lists them.
	tests[`{ "timestamp":"2026-05-22T19:00:00Z", "event":"CommunityGoalReward", "CGID":848, "Name":"Lhou Mans Starport Repairs Initiative", "System":"Lhou Mans", "Reward":100000000 }`] = func(e events.Event) bool {
		r, ok := e.(events.CommunityGoalRewardEvent)
		return ok && r.CGID == 848 && r.Reward == 100000000
	}

	for line, check := range tests {
		meta, event, err := Parse([]byte(line))
		if err != nil {
			t.Fatalf("Parse(%s) error = %v", meta.Event, err)
		}
		if !check(event) {
			t.Errorf("Parse(%s) = %+v", meta.Event, event)
		}
	}
}

func TestParseUnknownAndInvalidLines(t *testing.T) {
	meta, event, err := Parse([]byte(`{"timestamp":"2026-12-07T10:00:00Z","event":"Music"}`))
	if err != nil || event != nil || meta.Event != "Music" {
		t.Fatalf("unknown event = %+v, %v, %v", meta, event, err)
	}
	if _, _, err := Parse([]byte("not json")); err == nil {
		t.Fatal("expected an error for invalid JSON")
	}
}

func TestCommoditySymbol(t *testing.T) {
	for name, want := range map[string]string{"$steel_name;": "steel", "$CMMComposite_name;": "cmmcomposite", "tritium": "tritium", "Steel": "steel"} {
		if got := events.CommoditySymbol(name); got != want {
			t.Errorf("CommoditySymbol(%q) = %q, want %q", name, got, want)
		}
	}
}
