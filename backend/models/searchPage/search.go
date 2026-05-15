package searchpage

import "backend/models/shared"

type SearchPage struct {
	Page      string               `json:"page"`
	Title     string               `json:"title"`
	SearchPh  string               `json:"searchPh"`
	SearchBtn string               `json:"searchBtn"`
	Tabs      []shared.UserPageTab `json:"tabs"`
	Posts     []SearchPost         `json:"posts"`
}

type SearchPost struct {
	Kind       string            `json:"kind"`
	User       shared.StatusUser `json:"user"`
	Body       SearchBody        `json:"body"`
	Engagement SearchEngagement  `json:"engagement"`
	Media      string            `json:"media"`
}

type SearchBody struct {
	Verified bool        `json:"verified"`
	Text     string      `json:"text"`
	Topic    SearchTopic `json:"topic"`
}

type SearchTopic struct {
	Image string `json:"image"`
	Href  string `json:"href"`
	Tag   string `json:"tag"`
}

type SearchEngagement struct {
	Likes            int    `json:"likes"`
	ReplyActionLabel string `json:"replyActionLabel"`
	Time             string `json:"time"`
}
