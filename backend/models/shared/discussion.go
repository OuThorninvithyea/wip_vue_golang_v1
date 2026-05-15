package shared

type DiscussionPost struct {
	Kind       string            `json:"kind"`
	User       StatusUser        `json:"user"`
	Discussion DiscussionContent `json:"discussion"`
	ReadLabel  string            `json:"readLabel"`
	Replies    []DiscussionReply `json:"replies"`
	Summary    DiscussionSummary `json:"summary,omitempty"`
}

type DiscussionContent struct {
	LabelClass  string `json:"labelClass,omitempty"`
	Badge       string `json:"badge"`
	Headline    string `json:"headline"`
	Description string `json:"description"`
}

type DiscussionReply struct {
	Image    string `json:"image"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Bio      string `json:"bio"`
}

type DiscussionSummary struct {
	Count int    `json:"count"`
	Unit  string `json:"unit"`
}
