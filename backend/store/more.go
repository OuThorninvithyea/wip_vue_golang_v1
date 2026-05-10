package store

import "backend/models/morePage"

var MoreData = morepage.More{
	MoreBoxs: []string{
		"Projects",
		"Deals",
		"Discuss",
		"Meetups",
		"API",
		"Help",
		"Open",
		"Map",
		"Report",
	},
	TwoBoxs: []string{
		"Join",
		"Sign in",
	},
}
