package store

import (
	"backend/models/userPage"
	"backend/models/shared"
)

var UserPageData = userpage.UserPage{
	Page:      "user",
	Title:     "User",
	SearchPh:  "What are you looking for?",
	SearchBtn: "Search",
	Tabs: []shared.UserPageTab{
		{Href: "search.html", Label: "Todos", Active: false},
		{Href: "project.html", Label: "Projects", Active: false},
		{Href: "user.html", Label: "Users", Active: true},
		{Href: "posttwo.html", Label: "Posts", Active: false},
	},
	SearchOperatorsHeading: "Search operators",
	SearchOperators: []shared.SearchOperator{
		{Operator: "from:marc", Description: "Created by @marc"},
		{Operator: "before:2018-01-01", Description: "Created before 2018"},
		{Operator: "after:2018-01-01", Description: "Created in 2018 or later"},
		{Operator: "#life", Description: "Tagged with #life"},
		{Operator: "@marc", Description: "Mentioning @marc"},
	},
}
