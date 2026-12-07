package parsing

import (
	"testing"

	"github.com/Ruehrstaat-Development-Team/rst_journal_connector/parsing/events"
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
		`{"timestamp":"2026-12-07T10:00:00Z","event":"CarrierStats","CarrierType":"FleetCarrier","CarrierID":3700005632,"Callsign":"XFF-ABC","Name":"RUEHRSTAAT","DockingAccess":"all","FuelLevel":292,"Finance":{"CarrierBalance":2000000000,"ReserveBalance":1000},"Crew":[{"CrewRole":"Refuel","Activated":true,"Enabled":true,"CrewName":"A"}]}`: func(e events.Event) bool {
			stats, ok := e.(events.CarrierStatsEvent)
			return ok && stats.Finance.CarrierBalance == 2000000000 && len(stats.Crew) == 1 && stats.Crew[0].Activated
		},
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
