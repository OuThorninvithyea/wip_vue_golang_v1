package homepage

import "backend/models/shared"

type PostsData struct {
	Page  string       `json:"page"`
	Title string       `json:"title"`
	Posts []StatusPost `json:"posts"`
}

type StatusPost struct {
	Kind       string            `json:"kind"`
	User       shared.StatusUser `json:"user"`
	PostBody   PostBody          `json:"postBody"`
	PostFooter PostFooter        `json:"postFooter"`
	PostImg    string            `json:"postImg"`
}

type PostBody struct {
	Verified bool      `json:"verified"`
	Text     string    `json:"text"`
	Lable    PostLabel `json:"lable"`
}

type PostLabel struct {
	Image string `json:"image"`
	Href  string `json:"href"`
	Tag   string `json:"tag"`
}

type PostFooter struct {
	Likes         int    `json:"likes"`
	ReplyBtn      string `json:"replyBtn"`
	PostDurations string `json:"postDurations"`
}
