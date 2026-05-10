package postpage

import "backend/models/shared"

type PostPage struct {
	Posts []shared.DiscussionPost `json:"posts"`
}
