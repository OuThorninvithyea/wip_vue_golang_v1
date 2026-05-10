package posttwopage

import "backend/models/shared"

type PosttwoPage struct {
	Page      string                  `json:"page"`
	Title     string                  `json:"title"`
	SearchPh  string                  `json:"searchPh"`
	SearchBtn string                  `json:"searchBtn"`
	Tabs      []shared.UserPageTab    `json:"tabs"`
	Posts     []shared.DiscussionPost `json:"posts"`
}
