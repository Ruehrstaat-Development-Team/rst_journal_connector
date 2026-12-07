package journal

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/Ruehrstaat-Development-Team/rst_journal_connector/parsing/events"
)

// MarketFile is the file the game writes the whole market to when a Market event is written.
const MarketFile = "Market.json"

// ReadMarket reads Market.json from the journal folder. It holds the market of the latest
// Market event only: compare its Timestamp and MarketID with the event before using it. The
// game may still be writing it when the journal line appears, which shows as an error or an
// older Timestamp; read it again shortly after.
func ReadMarket(dir string) (events.MarketEvent, error) {
	var market events.MarketEvent
	data, err := os.ReadFile(filepath.Join(dir, MarketFile))
	if err != nil {
		return market, err
	}
	err = json.Unmarshal(data, &market)
	return market, err
}
