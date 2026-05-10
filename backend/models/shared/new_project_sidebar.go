package shared

type NewProjectSidebar struct {
	ContainerClass string                  `json:"containerClass"`
	Title          string                  `json:"title"`
	ItemClass      string                  `json:"itemClass"`
	ContentClass   string                  `json:"contentClass"`
	Projects       []NewProjectSidebarItem `json:"projects"`
	Footer         NewProjectSidebarFooter `json:"footer"`
}

type NewProjectSidebarItem struct {
	Image       string `json:"image"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type NewProjectSidebarFooter struct {
	Class string `json:"class"`
	Text  string `json:"text"`
}
