package store

import "backend/models/proPage"

var UpgradeToProPostData = propage.UpgradeToProPost{
	Title:          "pro",
	UpgradeHeading: "Upgrade to PRO",
	Features: []propage.UpgradeToProPostFeature{
		{Title: "🧊 Streak Freezes", Description: "Protect your streak when you miss a day"},
		{Title: "🚧 Support WIP", Description: "Fund on-going development of the WIP platform"},
		{Title: "🎁 Deals", Description: "Get huge discounts on many apps and services"},
		{Title: "🛠️ Unlimited Projects", Description: "Add as many projects as you want"},
		{Title: "🔥 Dark Modes", Description: "Enable Dark Mode throughout the website"},
		{Title: "💎 Pro Badge", Description: "Show off your support with the Pro badge"},
		{Title: "📊 Shipping Stats", Description: "Get detailed stats on your productivity"},
		{Title: "💰 Commit", Description: "Make a financial commitment to achieve your goals"},
		{Title: "⛔️ Hide Ads", Description: "Disable all ads on the website"},
		{Title: "🔒 Private Projects", Description: "Hide your projects from the publicy"},
		{Title: "🔇 Mute Users", Description: "Mute users from your feed"},
	},
}
