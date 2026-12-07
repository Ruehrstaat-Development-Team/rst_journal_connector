package events

// Fleet carrier events. CarrierID is the carrier's market ID.

// CarrierJumpRequest is written when the owner schedules a jump.
type CarrierJumpRequestEvent struct {
	Base
	CarrierType   string `json:"CarrierType"`
	CarrierID     int64  `json:"CarrierID"`
	SystemName    string `json:"SystemName"`
	Body          string `json:"Body"`
	SystemAddress int64  `json:"SystemAddress"`
	BodyID        int    `json:"BodyID"`
	DepartureTime string `json:"DepartureTime"`
}

// CarrierJumpCancelled is written when the owner cancels a scheduled jump.
type CarrierJumpCancelledEvent struct {
	Base
	CarrierType string `json:"CarrierType"`
	CarrierID   int64  `json:"CarrierID"`
}

// CarrierDockingPermission is written when the owner changes who may dock.
type CarrierDockingPermissionEvent struct {
	Base
	CarrierType    string `json:"CarrierType"`
	CarrierID      int64  `json:"CarrierID"`
	DockingAccess  string `json:"DockingAccess"`
	AllowNotorious bool   `json:"AllowNotorious"`
}

// CarrierCrewServices is written when the owner activates, deactivates, pauses, resumes or
// replaces a crew member, which is how services are switched on and off.
type CarrierCrewServicesEvent struct {
	Base
	CarrierType string `json:"CarrierType"`
	CarrierID   int64  `json:"CarrierID"`
	CrewRole    string `json:"CrewRole"`
	Operation   string `json:"Operation"`
	CrewName    string `json:"CrewName"`
}

// CarrierNameChange is written when the owner renames the carrier.
type CarrierNameChangeEvent struct {
	Base
	CarrierType string `json:"CarrierType"`
	CarrierID   int64  `json:"CarrierID"`
	Callsign    string `json:"Callsign"`
	Name        string `json:"Name"`
}

// CarrierStats is written when the owner opens the carrier management screen.
type CarrierStatsEvent struct {
	Base
	CarrierType         string             `json:"CarrierType"`
	CarrierID           int64              `json:"CarrierID"`
	Callsign            string             `json:"Callsign"`
	Name                string             `json:"Name"`
	DockingAccess       string             `json:"DockingAccess"`
	AllowNotorious      bool               `json:"AllowNotorious"`
	FuelLevel           int                `json:"FuelLevel"`
	JumpRangeCurr       float64            `json:"JumpRangeCurr"`
	JumpRangeMax        float64            `json:"JumpRangeMax"`
	PendingDecommission bool               `json:"PendingDecommission"`
	SpaceUsage          CarrierSpaceUsage  `json:"SpaceUsage"`
	Finance             CarrierFinance     `json:"Finance"`
	Crew                []CarrierCrewEntry `json:"Crew"`
}

// CarrierLocation is written at login for the commander's own carrier and their squadron's
// carrier, wherever the commander is.
type CarrierLocationEvent struct {
	Base
	CarrierType   string `json:"CarrierType"` // FleetCarrier or SquadronCarrier
	CarrierID     int64  `json:"CarrierID"`
	StarSystem    string `json:"StarSystem"`
	SystemAddress int64  `json:"SystemAddress"`
	BodyID        int    `json:"BodyID"`
}

// CarrierFinance is written when the owner opens the finance tab of carrier management.
type CarrierFinanceEvent struct {
	Base
	CarrierType      string `json:"CarrierType"`
	CarrierID        int64  `json:"CarrierID"`
	CarrierBalance   int64  `json:"CarrierBalance"`
	ReserveBalance   int64  `json:"ReserveBalance"`
	AvailableBalance int64  `json:"AvailableBalance"`
	ReservePercent   int    `json:"ReservePercent"`
}

// CarrierBankTransfer is written when the owner moves credits between their own balance and
// the carrier's. Deposit or Withdraw is set; CarrierBalance is the carrier's balance after it.
type CarrierBankTransferEvent struct {
	Base
	CarrierType    string `json:"CarrierType"`
	CarrierID      int64  `json:"CarrierID"`
	Deposit        int64  `json:"Deposit"`
	Withdraw       int64  `json:"Withdraw"`
	PlayerBalance  int64  `json:"PlayerBalance"`
	CarrierBalance int64  `json:"CarrierBalance"`
}

// CarrierDepositFuel is written when a commander, owner or not, donates tritium to a carrier's
// depot. Total is the depot's level afterwards.
type CarrierDepositFuelEvent struct {
	Base
	CarrierType string `json:"CarrierType"`
	CarrierID   int64  `json:"CarrierID"`
	Amount      int    `json:"Amount"`
	Total       int    `json:"Total"`
}

type CarrierFinance struct {
	CarrierBalance   int64 `json:"CarrierBalance"`
	ReserveBalance   int64 `json:"ReserveBalance"`
	AvailableBalance int64 `json:"AvailableBalance"`
	ReservePercent   int   `json:"ReservePercent"`
}

type CarrierCrewEntry struct {
	CrewRole  string `json:"CrewRole"`
	Activated bool   `json:"Activated"`
	Enabled   bool   `json:"Enabled"`
	CrewName  string `json:"CrewName"`
}

type (
	CarrierJumpRequestParser       = JSONParser[CarrierJumpRequestEvent]
	CarrierJumpCancelledParser     = JSONParser[CarrierJumpCancelledEvent]
	CarrierDockingPermissionParser = JSONParser[CarrierDockingPermissionEvent]
	CarrierCrewServicesParser      = JSONParser[CarrierCrewServicesEvent]
	CarrierNameChangeParser        = JSONParser[CarrierNameChangeEvent]
	CarrierStatsParser             = JSONParser[CarrierStatsEvent]
	CarrierLocationParser          = JSONParser[CarrierLocationEvent]
	CarrierFinanceParser           = JSONParser[CarrierFinanceEvent]
	CarrierBankTransferParser      = JSONParser[CarrierBankTransferEvent]
	CarrierDepositFuelParser       = JSONParser[CarrierDepositFuelEvent]
)

// CarrierSpaceUsage is the carrier's hold in tonnes: Cargo is everything stored, whether
// listed on the market or not.
type CarrierSpaceUsage struct {
	TotalCapacity      int64 `json:"TotalCapacity"`
	Crew               int64 `json:"Crew"`
	Cargo              int64 `json:"Cargo"`
	CargoSpaceReserved int64 `json:"CargoSpaceReserved"`
	ShipPacks          int64 `json:"ShipPacks"`
	ModulePacks        int64 `json:"ModulePacks"`
	FreeSpace          int64 `json:"FreeSpace"`
}
