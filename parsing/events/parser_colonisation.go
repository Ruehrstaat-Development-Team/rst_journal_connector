package events

// ColonisationConstructionDepot is written when the commander docks at a colonisation
// construction site and then every few seconds while docked there. It has the whole site:
// what it needs and what has been delivered so far. The site's name and system are only in
// the Docked event before it (StationType SpaceConstructionDepot or PlanetaryConstructionDepot).
type ColonisationConstructionDepotEvent struct {
	Base
	MarketID             int64                  `json:"MarketID"`
	ConstructionProgress float64                `json:"ConstructionProgress"` // 0 to 1
	ConstructionComplete bool                   `json:"ConstructionComplete"`
	ConstructionFailed   bool                   `json:"ConstructionFailed"`
	ResourcesRequired    []ColonisationResource `json:"ResourcesRequired"`
}

// ColonisationResource is one commodity a construction site needs.
type ColonisationResource struct {
	Name           string `json:"Name"` // "$steel_name;"; see CommoditySymbol
	Name_Localised string `json:"Name_Localised"`
	RequiredAmount int64  `json:"RequiredAmount"`
	ProvidedAmount int64  `json:"ProvidedAmount"`
	Payment        int64  `json:"Payment"` // credits per tonne
}

// ColonisationContribution is written when the commander hands cargo in at a construction site.
type ColonisationContributionEvent struct {
	Base
	MarketID      int64                      `json:"MarketID"`
	Contributions []ColonisationContribution `json:"Contributions"`
}

type ColonisationContribution struct {
	Name           string `json:"Name"` // "$Steel_name;"; see CommoditySymbol
	Name_Localised string `json:"Name_Localised"`
	Amount         int64  `json:"Amount"`
}

type ColonisationConstructionDepotParser = JSONParser[ColonisationConstructionDepotEvent]
type ColonisationContributionParser = JSONParser[ColonisationContributionEvent]
