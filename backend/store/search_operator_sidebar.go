package store

import "backend/models/shared"

var SearchOperatorSidebarData = shared.SearchOperatorSidebar{
	Title: "Search operators",
	Operators: []shared.SearchOperator{
		{Operator: "from:marc", Description: "Created by @marc"},
		{Operator: "before:2018-01-01", Description: "Created before 2018"},
		{Operator: "after:2018-01-01", Description: "Created in 2018 or later"},
		{Operator: "#life", Description: "Tagged with #life"},
		{Operator: "@marc", Description: "Mentioning @marc"},
	},
}
