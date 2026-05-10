package store

import "backend/models/shared"

var HelpfulMemberSidebarData = shared.HelpfulMemberSidebar{
	Title: "Most helpful this month",
	Members: []shared.HelpfulMember{
		{Image: "../images/matosdfm-25.png", Name: "Diogo Matos", Count: "9 👏"},
		{Image: "../images/maxarca-25.png", Name: "brend", Count: "9 👏"},
		{Image: "../images/cat-50.png", Name: "Cat Stickler", Count: "8 👏"},
		{Image: "../images/petar-25.png", Name: "Pero Ma", Count: "8 👏"},
		{Image: "../images/poppacalypse-50.png", Name: "Carl Poppa", Count: "8 👏"},
		{Image: "../images/leifjerami-25.png", Name: "Leif Latiff", Count: "7 👏"},
		{Image: "../images/pretzelhands-50.png", Name: "John Urbank", Count: "7 👏"},
		{Image: "../images/rrmdp-50.png", Name: "Rod", Count: "6 👏"},
		{Image: "../images/hugohamelcom-25.png", Name: "Julien Le Coupanec", Count: "5 👏"},
		{Image: "../images/lvca-25.png", Name: "luca", Count: "5 👏"},
	},
}
