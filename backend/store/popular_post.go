package store

import (
	"backend/models/popularPage"
	"backend/models/shared"
)

var PopularPostPageData = popularpage.PopularPostPage{
	Page:  "popular",
	Title: "popular",
	FeedTabs: []shared.UserPageTab{
		{Href: "post.html", Label: "Newest", Active: false},
		{Href: "unanswered.html", Label: "Unanswered", Active: false},
		{Href: "popular.html", Label: "Popular", Active: true},
	},
	Posts: []shared.DiscussionPost{
		{
			Kind: "discussion",
			User: shared.StatusUser{
				Image:    "../images/AndreyAzimov-50.png",
				HoverImg: "../images/augis-50.png",
				Name:     "Jeff Triplett ✨",
				Pro:      true,
				Username: "@jefftriplett",
				Bio:      `Jailbreaking life one step at a time dainelhemmati.com <span> <a href="#">BTC is a money laundering</a></span>`,
			},
			Discussion: shared.DiscussionContent{
				LabelClass:  "",
				Badge:       "MILESIONE",
				Headline:    "Release paid version",
				Description: "Almost two weeks have passed since I've released 1.1.0 version. I was planning to start building the paid version of the app but I've been lacking motivation. So, it's time to stop procrastinating. Currently the app is free to use. But this milestone is about developing...",
			},
			ReadLabel: "Read post",
			Replies: []shared.DiscussionReply{
				{Image: "../images/villasmediterranean-50.png", Name: "Villas Mediterranean", Username: "@villasmediterranean", Bio: "Building beautiful villas"},
				{Image: "../images/ashiknesin-50.png", Name: "Ashik Nesin", Username: "@ashiknesin", Bio: "Building cool stuff"},
			},
			Summary: shared.DiscussionSummary{Count: 2, Unit: "replies"},
		},
		{
			Kind: "discussion",
			User: shared.StatusUser{
				Image:    "../images/AndreyAzimov-50.png",
				HoverImg: "../images/augis-50.png",
				Name:     "Jeff Triplett ✨",
				Pro:      true,
				Username: "@jefftriplett",
				Bio:      `Jailbreaking life one step at a time dainelhemmati.com <span> <a href="#">BTC is a money laundering</a></span>`,
			},
			Discussion: shared.DiscussionContent{
				LabelClass:  "",
				Badge:       "MILESIONE",
				Headline:    "Release paid version",
				Description: "Almost two weeks have passed since I've released 1.1.0 version. I was planning to start building the paid version of the app but I've been lacking motivation. So, it's time to stop procrastinating. Currently the app is free to use. But this milestone is about developing...",
			},
			ReadLabel: "Read post",
			Replies: []shared.DiscussionReply{
				{Image: "../images/villasmediterranean-50.png", Name: "Villas Mediterranean", Username: "@villasmediterranean", Bio: "Building beautiful villas"},
				{Image: "../images/ashiknesin-50.png", Name: "Ashik Nesin", Username: "@ashiknesin", Bio: "Building cool stuff"},
			},
			Summary: shared.DiscussionSummary{Count: 2, Unit: "replies"},
		},
		{
			Kind: "discussion",
			User: shared.StatusUser{
				Image:    "../images/AndreyAzimov-50.png",
				HoverImg: "../images/augis-50.png",
				Name:     "Jeff Triplett ✨",
				Pro:      true,
				Username: "@jefftriplett",
				Bio:      `Jailbreaking life one step at a time dainelhemmati.com <span> <a href="#">BTC is a money laundering</a></span>`,
			},
			Discussion: shared.DiscussionContent{
				LabelClass:  "",
				Badge:       "MILESIONE",
				Headline:    "Release paid version",
				Description: "Almost two weeks have passed since I've released 1.1.0 version. I was planning to start building the paid version of the app but I've been lacking motivation. So, it's time to stop procrastinating. Currently the app is free to use. But this milestone is about developing...",
			},
			ReadLabel: "Read post",
			Replies: []shared.DiscussionReply{
				{Image: "../images/villasmediterranean-50.png", Name: "Villas Mediterranean", Username: "@villasmediterranean", Bio: "Building beautiful villas"},
				{Image: "../images/ashiknesin-50.png", Name: "Ashik Nesin", Username: "@ashiknesin", Bio: "Building cool stuff"},
			},
			Summary: shared.DiscussionSummary{Count: 2, Unit: "replies"},
		},
		{
			Kind: "discussion",
			User: shared.StatusUser{
				Image:    "../images/AndreyAzimov-50.png",
				HoverImg: "../images/augis-50.png",
				Name:     "Jeff Triplett ✨",
				Pro:      true,
				Username: "@jefftriplett",
				Bio:      `Jailbreaking life one step at a time dainelhemmati.com <span> <a href="#">BTC is a money laundering</a></span>`,
			},
			Discussion: shared.DiscussionContent{
				LabelClass:  "",
				Badge:       "MILESIONE",
				Headline:    "Release paid version",
				Description: "Almost two weeks have passed since I've released 1.1.0 version. I was planning to start building the paid version of the app but I've been lacking motivation. So, it's time to stop procrastinating. Currently the app is free to use. But this milestone is about developing...",
			},
			ReadLabel: "Read post",
			Replies: []shared.DiscussionReply{
				{Image: "../images/villasmediterranean-50.png", Name: "Villas Mediterranean", Username: "@villasmediterranean", Bio: "Building beautiful villas"},
				{Image: "../images/ashiknesin-50.png", Name: "Ashik Nesin", Username: "@ashiknesin", Bio: "Building cool stuff"},
			},
			Summary: shared.DiscussionSummary{Count: 2, Unit: "replies"},
		},
		{
			Kind: "discussion",
			User: shared.StatusUser{
				Image:    "../images/AndreyAzimov-50.png",
				HoverImg: "../images/augis-50.png",
				Name:     "Jeff Triplett ✨",
				Pro:      true,
				Username: "@jefftriplett",
				Bio:      `Jailbreaking life one step at a time dainelhemmati.com <span> <a href="#">BTC is a money laundering</a></span>`,
			},
			Discussion: shared.DiscussionContent{
				LabelClass:  "",
				Badge:       "MILESIONE",
				Headline:    "Release paid version",
				Description: "Almost two weeks have passed since I've released 1.1.0 version. I was planning to start building the paid version of the app but I've been lacking motivation. So, it's time to stop procrastinating. Currently the app is free to use. But this milestone is about developing...",
			},
			ReadLabel: "Read post",
			Replies: []shared.DiscussionReply{
				{Image: "../images/villasmediterranean-50.png", Name: "Villas Mediterranean", Username: "@villasmediterranean", Bio: "Building beautiful villas"},
				{Image: "../images/ashiknesin-50.png", Name: "Ashik Nesin", Username: "@ashiknesin", Bio: "Building cool stuff"},
			},
			Summary: shared.DiscussionSummary{Count: 2, Unit: "replies"},
		},
		{
			Kind: "discussion",
			User: shared.StatusUser{
				Image:    "../images/AndreyAzimov-50.png",
				HoverImg: "../images/augis-50.png",
				Name:     "Jeff Triplett ✨",
				Pro:      true,
				Username: "@jefftriplett",
				Bio:      `Jailbreaking life one step at a time dainelhemmati.com <span> <a href="#">BTC is a money laundering</a></span>`,
			},
			Discussion: shared.DiscussionContent{
				LabelClass:  "",
				Badge:       "MILESIONE",
				Headline:    "Release paid version",
				Description: "Almost two weeks have passed since I've released 1.1.0 version. I was planning to start building the paid version of the app but I've been lacking motivation. So, it's time to stop procrastinating. Currently the app is free to use. But this milestone is about developing...",
			},
			ReadLabel: "Read post",
			Replies: []shared.DiscussionReply{
				{Image: "../images/villasmediterranean-50.png", Name: "Villas Mediterranean", Username: "@villasmediterranean", Bio: "Building beautiful villas"},
				{Image: "../images/ashiknesin-50.png", Name: "Ashik Nesin", Username: "@ashiknesin", Bio: "Building cool stuff"},
			},
			Summary: shared.DiscussionSummary{Count: 2, Unit: "replies"},
		},
		{
			Kind: "discussion",
			User: shared.StatusUser{
				Image:    "../images/AndreyAzimov-50.png",
				HoverImg: "../images/augis-50.png",
				Name:     "Jeff Triplett ✨",
				Pro:      true,
				Username: "@jefftriplett",
				Bio:      `Jailbreaking life one step at a time dainelhemmati.com <span> <a href="#">BTC is a money laundering</a></span>`,
			},
			Discussion: shared.DiscussionContent{
				LabelClass:  "",
				Badge:       "MILESIONE",
				Headline:    "Release paid version",
				Description: "Almost two weeks have passed since I've released 1.1.0 version. I was planning to start building the paid version of the app but I've been lacking motivation. So, it's time to stop procrastinating. Currently the app is free to use. But this milestone is about developing...",
			},
			ReadLabel: "Read post",
			Replies: []shared.DiscussionReply{
				{Image: "../images/villasmediterranean-50.png", Name: "Villas Mediterranean", Username: "@villasmediterranean", Bio: "Building beautiful villas"},
				{Image: "../images/ashiknesin-50.png", Name: "Ashik Nesin", Username: "@ashiknesin", Bio: "Building cool stuff"},
			},
			Summary: shared.DiscussionSummary{Count: 2, Unit: "replies"},
		},
		{
			Kind: "discussion",
			User: shared.StatusUser{
				Image:    "../images/AndreyAzimov-50.png",
				HoverImg: "../images/augis-50.png",
				Name:     "Jeff Triplett ✨",
				Pro:      true,
				Username: "@jefftriplett",
				Bio:      `Jailbreaking life one step at a time dainelhemmati.com <span> <a href="#">BTC is a money laundering</a></span>`,
			},
			Discussion: shared.DiscussionContent{
				LabelClass:  "",
				Badge:       "MILESIONE",
				Headline:    "Release paid version",
				Description: "Almost two weeks have passed since I've released 1.1.0 version. I was planning to start building the paid version of the app but I've been lacking motivation. So, it's time to stop procrastinating. Currently the app is free to use. But this milestone is about developing...",
			},
			ReadLabel: "Read post",
			Replies: []shared.DiscussionReply{
				{Image: "../images/villasmediterranean-50.png", Name: "Villas Mediterranean", Username: "@villasmediterranean", Bio: "Building beautiful villas"},
				{Image: "../images/ashiknesin-50.png", Name: "Ashik Nesin", Username: "@ashiknesin", Bio: "Building cool stuff"},
			},
			Summary: shared.DiscussionSummary{Count: 2, Unit: "replies"},
		},
		{
			Kind: "discussion",
			User: shared.StatusUser{
				Image:    "../images/AndreyAzimov-50.png",
				HoverImg: "../images/augis-50.png",
				Name:     "Jeff Triplett ✨",
				Pro:      true,
				Username: "@jefftriplett",
				Bio:      `Jailbreaking life one step at a time dainelhemmati.com <span> <a href="#">BTC is a money laundering</a></span>`,
			},
			Discussion: shared.DiscussionContent{
				LabelClass:  "",
				Badge:       "MILESIONE",
				Headline:    "Release paid version",
				Description: "Almost two weeks have passed since I've released 1.1.0 version. I was planning to start building the paid version of the app but I've been lacking motivation. So, it's time to stop procrastinating. Currently the app is free to use. But this milestone is about developing...",
			},
			ReadLabel: "Read post",
			Replies: []shared.DiscussionReply{
				{Image: "../images/villasmediterranean-50.png", Name: "Villas Mediterranean", Username: "@villasmediterranean", Bio: "Building beautiful villas"},
				{Image: "../images/ashiknesin-50.png", Name: "Ashik Nesin", Username: "@ashiknesin", Bio: "Building cool stuff"},
			},
			Summary: shared.DiscussionSummary{Count: 2, Unit: "replies"},
		},
		{
			Kind: "discussion",
			User: shared.StatusUser{
				Image:    "../images/AndreyAzimov-50.png",
				HoverImg: "../images/augis-50.png",
				Name:     "Jeff Triplett ✨",
				Pro:      true,
				Username: "@jefftriplett",
				Bio:      `Jailbreaking life one step at a time dainelhemmati.com <span> <a href="#">BTC is a money laundering</a></span>`,
			},
			Discussion: shared.DiscussionContent{
				LabelClass:  "",
				Badge:       "MILESIONE",
				Headline:    "Release paid version",
				Description: "Almost two weeks have passed since I've released 1.1.0 version. I was planning to start building the paid version of the app but I've been lacking motivation. So, it's time to stop procrastinating. Currently the app is free to use. But this milestone is about developing...",
			},
			ReadLabel: "Read post",
			Replies: []shared.DiscussionReply{
				{Image: "../images/villasmediterranean-50.png", Name: "Villas Mediterranean", Username: "@villasmediterranean", Bio: "Building beautiful villas"},
				{Image: "../images/ashiknesin-50.png", Name: "Ashik Nesin", Username: "@ashiknesin", Bio: "Building cool stuff"},
			},
			Summary: shared.DiscussionSummary{Count: 2, Unit: "replies"},
		},
		{
			Kind: "discussion",
			User: shared.StatusUser{
				Image:    "../images/AndreyAzimov-50.png",
				HoverImg: "../images/augis-50.png",
				Name:     "Jeff Triplett ✨",
				Pro:      true,
				Username: "@jefftriplett",
				Bio:      `Jailbreaking life one step at a time dainelhemmati.com <span> <a href="#">BTC is a money laundering</a></span>`,
			},
			Discussion: shared.DiscussionContent{
				LabelClass:  "",
				Badge:       "MILESIONE",
				Headline:    "Release paid version",
				Description: "Almost two weeks have passed since I've released 1.1.0 version. I was planning to start building the paid version of the app but I've been lacking motivation. So, it's time to stop procrastinating. Currently the app is free to use. But this milestone is about developing...",
			},
			ReadLabel: "Read post",
			Replies: []shared.DiscussionReply{
				{Image: "../images/villasmediterranean-50.png", Name: "Villas Mediterranean", Username: "@villasmediterranean", Bio: "Building beautiful villas"},
				{Image: "../images/ashiknesin-50.png", Name: "Ashik Nesin", Username: "@ashiknesin", Bio: "Building cool stuff"},
			},
			Summary: shared.DiscussionSummary{Count: 2, Unit: "replies"},
		},
		{
			Kind: "discussion",
			User: shared.StatusUser{
				Image:    "../images/AndreyAzimov-50.png",
				HoverImg: "../images/augis-50.png",
				Name:     "Jeff Triplett ✨",
				Pro:      true,
				Username: "@jefftriplett",
				Bio:      `Jailbreaking life one step at a time dainelhemmati.com <span> <a href="#">BTC is a money laundering</a></span>`,
			},
			Discussion: shared.DiscussionContent{
				LabelClass:  "",
				Badge:       "MILESIONE",
				Headline:    "Release paid version",
				Description: "Almost two weeks have passed since I've released 1.1.0 version. I was planning to start building the paid version of the app but I've been lacking motivation. So, it's time to stop procrastinating. Currently the app is free to use. But this milestone is about developing...",
			},
			ReadLabel: "Read post",
			Replies: []shared.DiscussionReply{
				{Image: "../images/villasmediterranean-50.png", Name: "Villas Mediterranean", Username: "@villasmediterranean", Bio: "Building beautiful villas"},
				{Image: "../images/ashiknesin-50.png", Name: "Ashik Nesin", Username: "@ashiknesin", Bio: "Building cool stuff"},
			},
			Summary: shared.DiscussionSummary{Count: 2, Unit: "replies"},
		},
		{
			Kind: "discussion",
			User: shared.StatusUser{
				Image:    "../images/AndreyAzimov-50.png",
				HoverImg: "../images/augis-50.png",
				Name:     "Jeff Triplett ✨",
				Pro:      true,
				Username: "@jefftriplett",
				Bio:      `Jailbreaking life one step at a time dainelhemmati.com <span> <a href="#">BTC is a money laundering</a></span>`,
			},
			Discussion: shared.DiscussionContent{
				LabelClass:  "",
				Badge:       "MILESIONE",
				Headline:    "Release paid version",
				Description: "Almost two weeks have passed since I've released 1.1.0 version. I was planning to start building the paid version of the app but I've been lacking motivation. So, it's time to stop procrastinating. Currently the app is free to use. But this milestone is about developing...",
			},
			ReadLabel: "Read post",
			Replies: []shared.DiscussionReply{
				{Image: "../images/villasmediterranean-50.png", Name: "Villas Mediterranean", Username: "@villasmediterranean", Bio: "Building beautiful villas"},
				{Image: "../images/ashiknesin-50.png", Name: "Ashik Nesin", Username: "@ashiknesin", Bio: "Building cool stuff"},
			},
			Summary: shared.DiscussionSummary{Count: 2, Unit: "replies"},
		},
	},
}
