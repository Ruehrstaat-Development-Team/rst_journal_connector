package journal

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/Ruehrstaat-Development-Team/rst_journal_connector/parsing/events"
)

// CargoFile is the file the game writes the ship's whole cargo to when a Cargo event is written.
const CargoFile = "Cargo.json"

// ReadCargo reads Cargo.json from the journal folder. It holds the cargo of the latest Cargo
// event only: compare its Timestamp and Vessel with the event before using it, like ReadMarket.
func ReadCargo(dir string) (events.CargoEvent, error) {
	var cargo events.CargoEvent
	data, err := os.ReadFile(filepath.Join(dir, CargoFile))
	if err != nil {
		return cargo, err
	}
	err = json.Unmarshal(data, &cargo)
	return cargo, err
}
