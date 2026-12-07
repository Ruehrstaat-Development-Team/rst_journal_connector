package events

// Cargo is written when the cargo of the commander's ship (Vessel "Ship") or SRV changes, and
// at login. The journal line usually has only the Count: the game writes the whole inventory
// at the same time to Cargo.json in the journal folder (see journal.ReadCargo).
type CargoEvent struct {
	Base
	Vessel string `json:"Vessel"` // "Ship" or "SRV"
	Count  int64  `json:"Count"`
	// Only at login in the journal line; always in Cargo.json.
	Inventory []CargoItem `json:"Inventory"`
}

// CargoItem is one commodity in the hold. Mission cargo has a MissionID and can't be sold,
// transferred or handed in.
type CargoItem struct {
	Name           string `json:"Name"` // journal symbol, "steel"; see CommoditySymbol
	Name_Localised string `json:"Name_Localised"`
	Count          int64  `json:"Count"`
	Stolen         int64  `json:"Stolen"`
	MissionID      int64  `json:"MissionID"`
}

// CargoTransfer is written when the commander moves cargo between their ship and the fleet
// carrier they are docked at, or their SRV. It doesn't name the carrier.
type CargoTransferEvent struct {
	Base
	Transfers []CargoTransfer `json:"Transfers"`
}

type CargoTransfer struct {
	Type           string `json:"Type"` // journal symbol, "steel"
	Type_Localised string `json:"Type_Localised"`
	Count          int64  `json:"Count"`
	Direction      string `json:"Direction"` // "tocarrier", "toship" or "tosrv"
}

const (
	CargoToCarrier = "tocarrier"
	CargoToShip    = "toship"
)

type CargoParser = JSONParser[CargoEvent]
type CargoTransferParser = JSONParser[CargoTransferEvent]
