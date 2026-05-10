package store

import "backend/models/shared"

var ProjectPostData = shared.ProjectPostData{
	Projects: []shared.ProjectPost{
		{Title: "Onion Peel", Description: "Onion Peel", ColorClass: "", ProjectImage: "../images/onion.webp", User: shared.ProjectPostUser{Avatar: "../images/ae.svg", Username: "@Nomadsteve"}},
		{Title: "Onion Peel", Description: "Onion Peel", ColorClass: "dark-yellow", ProjectImage: "../images/lyrics.svg", User: shared.ProjectPostUser{Avatar: "../images/ae.svg", Username: "@Nomadsteve"}},
		{Title: "Onion Peel", Description: "Onion Peel", ColorClass: "light-pink", ProjectImage: "../images/lf.png", User: shared.ProjectPostUser{Avatar: "../images/ae.svg", Username: "@Nomadsteve"}},
		{Title: "Onion Peel", Description: "Onion Peel", ColorClass: "hard-pink", ProjectImage: "../images/ae.svg", User: shared.ProjectPostUser{Avatar: "../images/ae.svg", Username: "@Nomadsteve"}},
		{Title: "Onion Peel", Description: "Onion Peel", ColorClass: "hard-gray", ProjectImage: "../images/hand.webp", User: shared.ProjectPostUser{Avatar: "../images/ae.svg", Username: "@Nomadsteve"}},
		{Title: "Onion Peel", Description: "Onion Peel", ColorClass: "purple", ProjectImage: "../images/amex.svg", User: shared.ProjectPostUser{Avatar: "../images/ae.svg", Username: "@Nomadsteve"}},
		{Title: "Onion Peel", Description: "Onion Peel", ColorClass: "blue-gray", ProjectImage: "../images/onion.webp", User: shared.ProjectPostUser{Avatar: "../images/ae.svg", Username: "@Nomadsteve"}},
		{Title: "Onion Peel", Description: "Onion Peel", ColorClass: "blue-sky", ProjectImage: "../images/onion.webp", User: shared.ProjectPostUser{Avatar: "../images/ae.svg", Username: "@Nomadsteve"}},
		{Title: "Onion Peel", Description: "Onion Peel", ColorClass: "light-green", ProjectImage: "../images/onion.webp", User: shared.ProjectPostUser{Avatar: "../images/ae.svg", Username: "@Nomadsteve"}},
	},
}
