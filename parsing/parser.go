package parsing

import (
	"encoding/json"

	"git.nemorit.de/Ruehrstaat/rst_journal_connector/logging"
	"git.nemorit.de/Ruehrstaat/rst_journal_connector/parsing/events"
)

var Events = make(map[events.EventMetadata]events.Event)
var UnknownEvents = make(map[events.EventMetadata]string)

type Parser[T events.Event] interface {
	ParseEvent(eventData []byte) (T, error)
}

var log = logging.Logger{Package: "parser"}

var parsers = map[string]Parser[events.Event]{
	"Fileheader":               events.FileheaderParser{},
	"Commander":                events.CommanderParser{},
	"Docked":                   events.DockedParser{},
	"Undocked":                 events.UndockedParser{},
	"CarrierJump":              events.CarrierJumpParser{},
	"CarrierJumpRequest":       events.CarrierJumpRequestParser{},
	"CarrierJumpCancelled":     events.CarrierJumpCancelledParser{},
	"CarrierDockingPermission": events.CarrierDockingPermissionParser{},
	"CarrierCrewServices":      events.CarrierCrewServicesParser{},
	"CarrierNameChange":        events.CarrierNameChangeParser{},
	"CarrierStats":             events.CarrierStatsParser{},
	"CarrierLocation":          events.CarrierLocationParser{},
	"CarrierFinance":           events.CarrierFinanceParser{},
	"CarrierBankTransfer":      events.CarrierBankTransferParser{},
	"CarrierDepositFuel":       events.CarrierDepositFuelParser{},
	"Location":                 events.LocationParser{},
	"Market":                   events.MarketParser{},
	"MarketBuy":                events.MarketBuyParser{},
	"MarketSell":               events.MarketSellParser{},
	"Cargo":                    events.CargoParser{},
	"CargoTransfer":            events.CargoTransferParser{},

	"ColonisationConstructionDepot": events.ColonisationConstructionDepotParser{},
	"ColonisationContribution":      events.ColonisationContributionParser{},

	"CommunityGoal":       events.CommunityGoalParser{},
	"CommunityGoalJoin":   events.CommunityGoalJoinParser{},
	"CommunityGoalReward": events.CommunityGoalRewardParser{},
	// more parsers...
}

// Parse reads one journal line. The metadata is set whenever the line is valid JSON; the
// event is nil when no parser exists for its type.
func Parse(line []byte) (events.EventMetadata, events.Event, error) {
	var meta events.EventMetadata
	if err := json.Unmarshal(line, &meta); err != nil {
		return meta, nil, err
	}

	parser, ok := parsers[meta.Event]
	if !ok {
		return meta, nil, nil
	}

	event, err := parser.ParseEvent(line)
	return meta, event, err
}

// HasParser reports whether events of this type are parsed into a struct.
func HasParser(eventType string) bool {
	_, ok := parsers[eventType]
	return ok
}
