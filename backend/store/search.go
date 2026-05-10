package store

import (
	"backend/models/searchPage"
	"backend/models/shared"
)

var SearchPageData = searchpage.SearchPage{
	Page:      "search",
	Title:     "search",
	SearchPh:  "What are you looking for?",
	SearchBtn: "Search",
	Tabs: []shared.UserPageTab{
		{Href: "search.html", Label: "Todos", Active: true},
		{Href: "project.html", Label: "Projects", Active: false},
		{Href: "user.html", Label: "Users", Active: false},
		{Href: "posttwo.html", Label: "Posts", Active: false},
	},
	Posts: []searchpage.SearchPost{
		{
			Kind: "status",
			User: shared.StatusUser{
				Image:    "../images/AndreyAzimov-50.png",
				HoverImg: "../images/augis-50.png",
				Name:     "Jeff Triplett ✨",
				Pro:      true,
				Username: "@jefftriplett",
				Bio:      `Jailbreaking life one step at a time dainelhemmati.com <span> <a href="#">BTC is a money laundering</a></span>`,
			},
			Body: searchpage.SearchBody{
				Verified: true,
				Text:     "🏀 Rebuilt my NCAA Brackets picker from the ground up",
				Topic:    searchpage.SearchTopic{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			Engagement: searchpage.SearchEngagement{Likes: 1, ReplyActionLabel: "Reply", Time: "50min ago"},
			Media:      "",
		},
		{
			Kind: "status",
			User: shared.StatusUser{
				Image:    "../images/levelsio-50.png",
				HoverImg: "../images/levelsio-50.png",
				Name:     "Pieter Levels",
				Pro:      true,
				Username: "@levelsio",
				Bio:      "Building startups in public. nomadlist.com, remoteok.com",
			},
			Body: searchpage.SearchBody{
				Verified: true,
				Text:     "🚀 Launched a new feature for Nomad List: city comparison tool",
				Topic:    searchpage.SearchTopic{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			Engagement: searchpage.SearchEngagement{Likes: 12, ReplyActionLabel: "Reply", Time: "1h ago"},
			Media:      "../images/vitest.png",
		},
		{
			Kind: "status",
			User: shared.StatusUser{
				Image:    "../images/Skatkov-50.png",
				HoverImg: "../images/Skatkov-50.png",
				Name:     "Andrey Skatkov",
				Pro:      false,
				Username: "@skatkov",
				Bio:      "Ruby developer, open source contributor, coffee lover",
			},
			Body: searchpage.SearchBody{
				Verified: true,
				Text:     "📝 Writing tests for my Rails API - finally hit 90% coverage",
				Topic:    searchpage.SearchTopic{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			Engagement: searchpage.SearchEngagement{Likes: 3, ReplyActionLabel: "Reply", Time: "2h ago"},
			Media:      "",
		},
		{
			Kind: "status",
			User: shared.StatusUser{
				Image:    "../images/marc-50.png",
				HoverImg: "../images/marc-50.png",
				Name:     "Marc Köhlbrugge",
				Pro:      true,
				Username: "@marc",
				Bio:      "Building WIP and BetaList. betalist.com",
			},
			Body: searchpage.SearchBody{
				Verified: true,
				Text:     "🎨 Redesigned the landing page for BetaList from scratch",
				Topic:    searchpage.SearchTopic{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			Engagement: searchpage.SearchEngagement{Likes: 8, ReplyActionLabel: "Reply", Time: "3h ago"},
			Media:      "",
		},
		{
			Kind: "status",
			User: shared.StatusUser{
				Image:    "../images/swizec-50.png",
				HoverImg: "../images/swizec-50.png",
				Name:     "Swizec Teller",
				Pro:      false,
				Username: "@swizec",
				Bio:      "Senior engineer, author of React for Data Visualization",
			},
			Body: searchpage.SearchBody{
				Verified: true,
				Text:     "✍️ Published a new blog post about React Server Components",
				Topic:    searchpage.SearchTopic{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			Engagement: searchpage.SearchEngagement{Likes: 5, ReplyActionLabel: "Reply", Time: "4h ago"},
			Media:      "",
		},
		{
			Kind: "status",
			User: shared.StatusUser{
				Image:    "../images/Jankeesvw-50.png",
				HoverImg: "../images/Jankeesvw-50.png",
				Name:     "Jankees van Woezik",
				Pro:      true,
				Username: "@jankeesvw",
				Bio:      "iOS developer, building apps and sharing the journey",
			},
			Body: searchpage.SearchBody{
				Verified: true,
				Text:     "🛠 Fixed a nasty memory leak in our Node.js production server",
				Topic:    searchpage.SearchTopic{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			Engagement: searchpage.SearchEngagement{Likes: 7, ReplyActionLabel: "Reply", Time: "5h ago"},
			Media:      "",
		},
		{
			Kind: "status",
			User: shared.StatusUser{
				Image:    "../images/realvjy-50.png",
				HoverImg: "../images/realvjy-50.png",
				Name:     "Vijay Verma",
				Pro:      false,
				Username: "@realvjy",
				Bio:      "Designer, illustrator. Making icons and 3D assets",
			},
			Body: searchpage.SearchBody{
				Verified: true,
				Text:     "🎭 Released 50 new 3D illustrations for the open source pack",
				Topic:    searchpage.SearchTopic{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			Engagement: searchpage.SearchEngagement{Likes: 15, ReplyActionLabel: "Reply", Time: "6h ago"},
			Media:      "",
		},
		{
			Kind: "status",
			User: shared.StatusUser{
				Image:    "../images/fajarsiddiq-50.png",
				HoverImg: "../images/fajarsiddiq-50.png",
				Name:     "Fajar Siddiq",
				Pro:      true,
				Username: "@fajarsiddiq",
				Bio:      "Indie maker building SaaS products from Malaysia",
			},
			Body: searchpage.SearchBody{
				Verified: true,
				Text:     "📊 Hit 1000 users on my SaaS project this morning",
				Topic:    searchpage.SearchTopic{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			Engagement: searchpage.SearchEngagement{Likes: 22, ReplyActionLabel: "Reply", Time: "7h ago"},
			Media:      "",
		},
		{
			Kind: "status",
			User: shared.StatusUser{
				Image:    "../images/romainsimon-50.png",
				HoverImg: "../images/romainsimon-50.png",
				Name:     "Romain Simon",
				Pro:      false,
				Username: "@romainsimon",
				Bio:      "Full-stack dev, TypeScript enthusiast, open source fan",
			},
			Body: searchpage.SearchBody{
				Verified: true,
				Text:     "🔧 Migrated our entire codebase from JavaScript to TypeScript",
				Topic:    searchpage.SearchTopic{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			Engagement: searchpage.SearchEngagement{Likes: 9, ReplyActionLabel: "Reply", Time: "8h ago"},
			Media:      "",
		},
		{
			Kind: "status",
			User: shared.StatusUser{
				Image:    "../images/Paulina-50.png",
				HoverImg: "../images/Paulina-50.png",
				Name:     "Paulina Varga",
				Pro:      true,
				Username: "@paulina",
				Bio:      "Product designer turned indie hacker, building in public",
			},
			Body: searchpage.SearchBody{
				Verified: true,
				Text:     "📱 Submitted my first iOS app to the App Store review",
				Topic:    searchpage.SearchTopic{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			Engagement: searchpage.SearchEngagement{Likes: 11, ReplyActionLabel: "Reply", Time: "10h ago"},
			Media:      "",
		},
		{
			Kind: "status",
			User: shared.StatusUser{
				Image:    "../images/shashank-50.png",
				HoverImg: "../images/shashank-50.png",
				Name:     "Shashank Kumar",
				Pro:      false,
				Username: "@shashank",
				Bio:      "Backend engineer, CLI tools, automation nerd",
			},
			Body: searchpage.SearchBody{
				Verified: true,
				Text:     "🤖 Built a CLI tool that auto-generates changelogs from git commits",
				Topic:    searchpage.SearchTopic{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			Engagement: searchpage.SearchEngagement{Likes: 6, ReplyActionLabel: "Reply", Time: "12h ago"},
			Media:      "",
		},
		{
			Kind: "status",
			User: shared.StatusUser{
				Image:    "../images/Tom-50.png",
				HoverImg: "../images/Tom-50.png",
				Name:     "Tom Meagher",
				Pro:      true,
				Username: "@tom",
				Bio:      "DevOps engineer, infrastructure and edge computing",
			},
			Body: searchpage.SearchBody{
				Verified: true,
				Text:     "🌍 Deployed our API to 3 new edge regions for better latency",
				Topic:    searchpage.SearchTopic{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			Engagement: searchpage.SearchEngagement{Likes: 4, ReplyActionLabel: "Reply", Time: "1d ago"},
			Media:      "",
		},
	},
}
