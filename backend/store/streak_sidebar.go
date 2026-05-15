package store

import "backend/models/shared"

var StreakSidebarData = shared.StreakSidebar{
	ContainerClass: "streak",
	Title:          "Streak",
	ItemClass:      "streak-body hover-btn",
	ProfileClass:   "streak-pf",
	NameClass:      "name",
	BadgeClass:     "pro-lable",
	LabelClass:     "streak-lable",
	Streaks: []shared.StreakEntry{
		{Image: "../images/levelsio-50.png", Name: "Pieter Levels", Pro: true, Streak: "2573 🐐"},
		{Image: "../images/marc-50.png", Name: "Marc Köhlbrugge", Pro: true, Streak: "1847 🤯"},
		{Image: "../images/ashiknesin-50.png", Name: "Ashik Nesin", Pro: false, Streak: "1205 🤯"},
		{Image: "../images/fajarsiddiq-50.png", Name: "Fajar Siddiq", Pro: true, Streak: "983 🤯"},
		{Image: "../images/jasonleow-50.png", Name: "Jason Leow", Pro: true, Streak: "876 🤯"},
		{Image: "../images/Nomadsteve-50.png", Name: "Nomad Steve", Pro: false, Streak: "742 🤯"},
		{Image: "../images/swizec-50.png", Name: "Swizec Teller", Pro: false, Streak: "631 🤯"},
		{Image: "../images/realvjy-50.png", Name: "Vijay Verma", Pro: false, Streak: "520 🌶️"},
		{Image: "../images/romainsimon-50.png", Name: "Romain Simon", Pro: false, Streak: "445 🌶️"},
		{Image: "../images/ian-50.png", Name: "Ian Landsman", Pro: true, Streak: "389 🌶️"},
		{Image: "../images/kyrylo-50.png", Name: "Kyrylo Silin", Pro: false, Streak: "312 🌶️"},
		{Image: "../images/Paulina-50.png", Name: "Paulina Varga", Pro: true, Streak: "278 🌶️"},
		{Image: "../images/Tom-50.png", Name: "Tom Meagher", Pro: true, Streak: "215 🌶️"},
		{Image: "../mages/shashank-50.png", Name: "Shashank Kumar", Pro: false, Streak: "184 🔥"},
		{Image: "../images/benno-50.png", Name: "Benno", Pro: false, Streak: "142 🔥"},
		{Image: "../images/wes-50.png", Name: "Wes Bos", Pro: true, Streak: "98 🔥"},
	},
}
