package store

import "backend/models/shared"

var NewProjectSidebarData = shared.NewProjectSidebar{
	ContainerClass: "new-project",
	Title:          "New projects",
	ItemClass:      "new-project-body hover-btn",
	ContentClass:   "lyrics-content",
	Projects: []shared.NewProjectSidebarItem{
		{Image: "../images/lyrics.svg", Name: "lyricsintosong", Description: "Lyrics to Song Converter"},
		{Image: "../images/lf.png", Name: "Life - fitness - health", Description: "Logging anything health and fitness related"},
		{Image: "../images/ae.svg", Name: "client", Description: "client projects"},
		{Image: "../images/hand.webp", Name: "Ask Dimitri", Description: "Ask Dimitri: he knows everything"},
	},
	Footer: shared.NewProjectSidebarFooter{
		Class: "show-more-btn hover-btn btn-primary",
		Text:  "Show more",
	},
}
