package store

import (
	"backend/models/homePage"
	"backend/models/shared"
)

var PostsData = []homepage.StatusPost{
		{
			Kind: "status",
			User: shared.StatusUser{
				Image:    "/images/AndreyAzimov-50.png",
				HoverImg: "/images/augis-50.png",
				Name:     "Jeff Triplett ✨",
				Pro:      true,
				Username: "@jefftriplett",
				Bio:      `Jailbreaking life one step at a time dainelhemmati.com <span> <a href="#">BTC is a
                                            money laundering</a></span>`,
			},
			PostBody: homepage.PostBody{
				Verified: true,
				Text:     "🏀 Rebuilt my NCAA Brackets picker from the ground up",
				Lable: homepage.PostLabel{
					Image: "../images/siences.png",
					Href:  "#",
					Tag:   "#resarch",
				},
			},
			PostFooter: homepage.PostFooter{Likes: 1, ReplyBtn: "Reply", PostDurations: "50min ago"},
			PostImg:    "",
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
			PostBody: homepage.PostBody{
				Verified: true,
				Text:     "🚀 Launched a new feature for Nomad List: city comparison tool",
				Lable:    homepage.PostLabel{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			PostFooter: homepage.PostFooter{Likes: 12, ReplyBtn: "Reply", PostDurations: "1h ago"},
			PostImg:    "../images/vitest.png",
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
			PostBody: homepage.PostBody{
				Verified: true,
				Text:     "📝 Writing tests for my Rails API - finally hit 90% coverage",
				Lable:    homepage.PostLabel{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			PostFooter: homepage.PostFooter{Likes: 3, ReplyBtn: "Reply", PostDurations: "2h ago"},
			PostImg:    "",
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
			PostBody: homepage.PostBody{
				Verified: true,
				Text:     "🎨 Redesigned the landing page for BetaList from scratch",
				Lable:    homepage.PostLabel{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			PostFooter: homepage.PostFooter{Likes: 8, ReplyBtn: "Reply", PostDurations: "3h ago"},
			PostImg:    "",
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
			PostBody: homepage.PostBody{
				Verified: true,
				Text:     "✍️ Published a new blog post about React Server Components",
				Lable:    homepage.PostLabel{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			PostFooter: homepage.PostFooter{Likes: 5, ReplyBtn: "Reply", PostDurations: "4h ago"},
			PostImg:    "",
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
			PostBody: homepage.PostBody{
				Verified: true,
				Text:     "🛠 Fixed a nasty memory leak in our Node.js production server",
				Lable:    homepage.PostLabel{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			PostFooter: homepage.PostFooter{Likes: 7, ReplyBtn: "Reply", PostDurations: "5h ago"},
			PostImg:    "",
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
			PostBody: homepage.PostBody{
				Verified: true,
				Text:     "🎭 Released 50 new 3D illustrations for the open source pack",
				Lable:    homepage.PostLabel{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			PostFooter: homepage.PostFooter{Likes: 15, ReplyBtn: "Reply", PostDurations: "6h ago"},
			PostImg:    "",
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
			PostBody: homepage.PostBody{
				Verified: true,
				Text:     "📊 Hit 1000 users on my SaaS project this morning",
				Lable:    homepage.PostLabel{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			PostFooter: homepage.PostFooter{Likes: 22, ReplyBtn: "Reply", PostDurations: "7h ago"},
			PostImg:    "",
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
			PostBody: homepage.PostBody{
				Verified: true,
				Text:     "🔧 Migrated our entire codebase from JavaScript to TypeScript",
				Lable:    homepage.PostLabel{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			PostFooter: homepage.PostFooter{Likes: 9, ReplyBtn: "Reply", PostDurations: "8h ago"},
			PostImg:    "",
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
			PostBody: homepage.PostBody{
				Verified: true,
				Text:     "📱 Submitted my first iOS app to the App Store review",
				Lable:    homepage.PostLabel{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			PostFooter: homepage.PostFooter{Likes: 11, ReplyBtn: "Reply", PostDurations: "10h ago"},
			PostImg:    "",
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
			PostBody: homepage.PostBody{
				Verified: true,
				Text:     "🤖 Built a CLI tool that auto-generates changelogs from git commits",
				Lable:    homepage.PostLabel{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			PostFooter: homepage.PostFooter{Likes: 6, ReplyBtn: "Reply", PostDurations: "12h ago"},
			PostImg:    "",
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
			PostBody: homepage.PostBody{
				Verified: true,
				Text:     "🌍 Deployed our API to 3 new edge regions for better latency",
				Lable:    homepage.PostLabel{Image: "../images/siences.png", Href: "#", Tag: "#resarch"},
			},
			PostFooter: homepage.PostFooter{Likes: 4, ReplyBtn: "Reply", PostDurations: "1d ago"},
			PostImg:    "",
		},
}
