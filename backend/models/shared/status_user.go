package shared

type StatusUser struct {
	Image    string `json:"image"`
	HoverImg string `json:"hoverImg"`
	Name     string `json:"name"`
	Pro      bool   `json:"pro"`
	Username string `json:"username"`
	Bio      string `json:"bio"`
}
