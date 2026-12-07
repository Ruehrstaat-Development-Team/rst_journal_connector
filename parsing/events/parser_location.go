package events

// Location is written at login and after respawning: where the commander is, and the station
// when docked.
type LocationEvent struct {
	Base
	Docked          bool     `json:"Docked"`
	OnFoot          bool     `json:"OnFoot"`
	StationName     string   `json:"StationName"`
	StationType     string   `json:"StationType"`
	MarketID        int64    `json:"MarketID"`
	StationServices []string `json:"StationServices"`
	StarSystem      string   `json:"StarSystem"`
	SystemAddress   int64    `json:"SystemAddress"`
	// The body the commander (or the station they are docked at) is near.
	Body     string `json:"Body"`
	BodyID   int    `json:"BodyID"`
	BodyType string `json:"BodyType"`
}

type LocationParser = JSONParser[LocationEvent]
