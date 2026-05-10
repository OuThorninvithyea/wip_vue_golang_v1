package projectpage

import "backend/models/shared"

type ProjectPage struct {
	Page      string               `json:"page"`
	Title     string               `json:"title"`
	SearchPh  string               `json:"searchPh"`
	SearchBtn string               `json:"searchBtn"`
	Tabs      []shared.UserPageTab `json:"tabs"`
	Projects  []ProjectEntry       `json:"projects"`
}

type ProjectEntry struct {
	Theme           string `json:"theme"`
	Title           string `json:"title"`
	Subtitle        string `json:"subtitle"`
	CoverImageSrc   string `json:"coverImageSrc"`
	AuthorAvatarSrc string `json:"authorAvatarSrc"`
	AuthorHandle    string `json:"authorHandle"`
}
