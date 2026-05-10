package unansweredpage

import "backend/models/shared"

type UnansweredPost struct {
	Posts []shared.DiscussionPost `json:"posts"`
}


