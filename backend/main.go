package main

import (
	"backend/routes/HomePage"
	"backend/routes/JoinPage"
	"backend/routes/LoginPage"
	"backend/routes/MorePage"
	"backend/routes/PopularPage"
	"backend/routes/PosttwoPage"
	"backend/routes/ProPage"
	"backend/routes/ProjectPage"
	"backend/routes/SearchPage"
	"backend/routes/UnansweredPage"
	"backend/routes/UserPage"
	"backend/routes/postPage"
	"backend/routes/shared"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
)

func main() {
	app := fiber.New()
	
	// Congigure CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:5173"},
		AllowCredentials: true,
	}))
	
	homepage.SetupRoutes(app)
	shared.SetupRoutes(app)
	loginpage.SetupRoutes(app)
	postpage.SetupRoutes(app)
	unansweredpage.SetupRoutes(app)
	popularpage.SetupRoutes(app)
	propage.SetupRoutes(app)
	searchpage.SetupRoutes(app)
	projectpage.SetupRoutes(app)
	userpage.SetupRoutes(app)
	posttwopage.SetupRoutes(app)
	morepage.SetupRoutes(app)
	joinpage.SetupRoutes(app)
	app.Listen(":9000")
}

