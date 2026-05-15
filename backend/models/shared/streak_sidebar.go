package shared

type StreakSidebar struct {
	ContainerClass string        `json:"containerClass"`
	Title          string        `json:"title"`
	ItemClass      string        `json:"itemClass"`
	ProfileClass   string        `json:"profileClass"`
	NameClass      string        `json:"nameClass"`
	BadgeClass     string        `json:"badgeClass"`
	LabelClass     string        `json:"labelClass"`
	Streaks        []StreakEntry `json:"streaks"`
}

type StreakEntry struct {
	Image  string `json:"image"`
	Name   string `json:"name"`
	Pro    bool   `json:"pro"`
	Streak string `json:"streak"`
}
