package popularpage

import "backend/models/shared"

type PopularPostPage struct {
	Page     string                  `json:"page"`
	Title    string                  `json:"title"`
	FeedTabs []shared.UserPageTab    `json:"feedTabs"`
	Posts    []shared.DiscussionPost `json:"posts"`
}
