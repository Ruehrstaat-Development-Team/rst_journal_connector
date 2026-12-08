package events

// CommunityGoal is written at login and when the commander opens a station's community goals:
// it lists the goals they joined, as the game has them now. It names the goal's station only
// by name ("MarketName"), without a MarketID, and doesn't say which commodities it takes.
type CommunityGoalEvent struct {
	Base
	CurrentGoals []CommunityGoalProgress `json:"CurrentGoals"`
}

// CommunityGoalProgress is one goal and the commander's part in it.
type CommunityGoalProgress struct {
	CGID       int64  `json:"CGID"`
	Title      string `json:"Title"`
	SystemName string `json:"SystemName"`
	MarketName string `json:"MarketName"` // the station that takes the deliveries
	Expiry     string `json:"Expiry"`     // RFC 3339
	IsComplete bool   `json:"IsComplete"`
	// What all commanders delivered, and the commander's share.
	CurrentTotal       int64 `json:"CurrentTotal"`
	PlayerContribution int64 `json:"PlayerContribution"`
	NumContributors    int64 `json:"NumContributors"`
	// The highest tier there is, and the one reached so far ("Tier 3").
	TopTier     CommunityGoalTier `json:"TopTier"`
	TierReached string            `json:"TierReached"`
	// The commander's standing: in the top N, or the percentile band they are in (75: top 75 %).
	TopRankSize          int64 `json:"TopRankSize"`
	PlayerInTopRank      bool  `json:"PlayerInTopRank"`
	PlayerPercentileBand int64 `json:"PlayerPercentileBand"`
	// The commander's reward at the tier reached, in credits.
	Bonus int64 `json:"Bonus"`
}

type CommunityGoalTier struct {
	Name  string `json:"Name"`
	Bonus string `json:"Bonus"`
}

// CommunityGoalJoin is written when the commander signs up for a goal.
type CommunityGoalJoinEvent struct {
	Base
	CGID   int64  `json:"CGID"`
	Name   string `json:"Name"`
	System string `json:"System"`
}

// CommunityGoalReward is written when the commander collects a finished goal's reward.
type CommunityGoalRewardEvent struct {
	Base
	CGID   int64  `json:"CGID"`
	Name   string `json:"Name"`
	System string `json:"System"`
	Reward int64  `json:"Reward"`
}

type CommunityGoalParser = JSONParser[CommunityGoalEvent]
type CommunityGoalJoinParser = JSONParser[CommunityGoalJoinEvent]
type CommunityGoalRewardParser = JSONParser[CommunityGoalRewardEvent]
