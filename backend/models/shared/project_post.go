package shared

type ProjectPostData struct {
	Projects []ProjectPost `json:"projects"`
}

type ProjectPost struct {
	Title        string          `json:"title"`
	Description  string          `json:"description"`
	ColorClass   string          `json:"colorClass"`
	ProjectImage string          `json:"projectImage"`
	User         ProjectPostUser `json:"user"`
}

type ProjectPostUser struct {
	Avatar   string `json:"avatar"`
	Username string `json:"username"`
}
