package shared

type BrowseByTopicSidebar struct {
	Title  string        `json:"title"`
	Topics []BrowseTopic `json:"topics"`
}

type BrowseTopic struct {
	Emoji string `json:"emoji"`
	Label string `json:"label"`
}
