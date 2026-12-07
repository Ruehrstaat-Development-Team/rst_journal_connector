package journal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadCargo(t *testing.T) {
	dir := t.TempDir()
	if _, err := ReadCargo(dir); err == nil {
		t.Fatal("expected an error without Cargo.json")
	}

	data := `{ "timestamp":"2026-04-12T20:37:21Z", "event":"Cargo", "Vessel":"Ship", "Count":1236, "Inventory":[ 
{ "Name":"steel", "Name_Localised":"Steel", "Count":1232, "Stolen":0 },
{ "Name":"basicmedicines", "Name_Localised":"Basic Medicines", "MissionID":1001234567, "Count":4, "Stolen":0 }
 ] }`
	if err := os.WriteFile(filepath.Join(dir, CargoFile), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	cargo, err := ReadCargo(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cargo.Timestamp != "2026-04-12T20:37:21Z" || cargo.Vessel != "Ship" || len(cargo.Inventory) != 2 {
		t.Fatalf("cargo = %+v", cargo)
	}
	if steel := cargo.Inventory[0]; steel.Name != "steel" || steel.Count != 1232 || steel.MissionID != 0 {
		t.Fatalf("steel = %+v", steel)
	}
	if mission := cargo.Inventory[1]; mission.MissionID == 0 {
		t.Fatalf("mission cargo = %+v", mission)
	}
}
