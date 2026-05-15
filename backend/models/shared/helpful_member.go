package shared

type HelpfulMemberSidebar struct {
	Title   string          `json:"title"`
	Members []HelpfulMember `json:"members"`
}

type HelpfulMember struct {
	Image string `json:"image"`
	Name  string `json:"name"`
	Count string `json:"count"`
}
