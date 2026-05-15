package store

import (
	"backend/models/projectPage"
	"backend/models/shared"
)

var ProjectPageData = projectpage.ProjectPage{
	Page:      "project",
	Title:     "project",
	SearchPh:  "What are you looking for?",
	SearchBtn: "Search",
	Tabs: []shared.UserPageTab{
		{Href: "search.html", Label: "Todos", Active: false},
		{Href: "project.html", Label: "Projects", Active: true},
		{Href: "user.html", Label: "Users", Active: false},
		{Href: "posttwo.html", Label: "Posts", Active: false},
	},
	Projects: []projectpage.ProjectEntry{
		{Theme: "",            Title: "Onion Peel", Subtitle: "Onion Peel", CoverImageSrc: "../images/onion.webp",  AuthorAvatarSrc: "../images/ae.svg", AuthorHandle: "@Nomadsteve"},
		{Theme: "dark-yellow", Title: "Onion Peel", Subtitle: "Onion Peel", CoverImageSrc: "../images/lyrics.svg",  AuthorAvatarSrc: "../images/ae.svg", AuthorHandle: "@Nomadsteve"},
		{Theme: "light-pink",  Title: "Onion Peel", Subtitle: "Onion Peel", CoverImageSrc: "../images/lf.png",      AuthorAvatarSrc: "../images/ae.svg", AuthorHandle: "@Nomadsteve"},
		{Theme: "hard-pink",   Title: "Onion Peel", Subtitle: "Onion Peel", CoverImageSrc: "../images/ae.svg",      AuthorAvatarSrc: "../images/ae.svg", AuthorHandle: "@Nomadsteve"},
		{Theme: "hard-gray",   Title: "Onion Peel", Subtitle: "Onion Peel", CoverImageSrc: "../images/hand.webp",   AuthorAvatarSrc: "../images/ae.svg", AuthorHandle: "@Nomadsteve"},
		{Theme: "purple",      Title: "Onion Peel", Subtitle: "Onion Peel", CoverImageSrc: "../images/amex.svg",    AuthorAvatarSrc: "../images/ae.svg", AuthorHandle: "@Nomadsteve"},
		{Theme: "blue-gray",   Title: "Onion Peel", Subtitle: "Onion Peel", CoverImageSrc: "../images/onion.webp",  AuthorAvatarSrc: "../images/ae.svg", AuthorHandle: "@Nomadsteve"},
		{Theme: "blue-sky",    Title: "Onion Peel", Subtitle: "Onion Peel", CoverImageSrc: "../images/onion.webp",  AuthorAvatarSrc: "../images/ae.svg", AuthorHandle: "@Nomadsteve"},
		{Theme: "light-green", Title: "Onion Peel", Subtitle: "Onion Peel", CoverImageSrc: "../images/onion.webp",  AuthorAvatarSrc: "../images/ae.svg", AuthorHandle: "@Nomadsteve"},
	},
}
