<div align="center">
  <img src="./frontend/public/images/wip-logo.svg" alt="WIP Logo" width="120" />
  <h1>WIP Vue + Go</h1>
  <p><strong>Community Discussion & Project Showcase Platform</strong></p>

  <p>
    <a href="https://cv-ou-thorninvithyea-fvkg.vercel.app/">
      <img src="https://img.shields.io/badge/Portfolio-Ou%20Thorninvithyea-blue?style=flat-square" alt="Portfolio" />
    </a>
    <img src="https://img.shields.io/badge/Vue-3.5-4FC08D?style=flat-square&logo=vue.js" alt="Vue 3" />
    <img src="https://img.shields.io/badge/Go-1.23-00ADD8?style=flat-square&logo=go" alt="Go" />
    <img src="https://img.shields.io/badge/Vite-8.0-646CFF?style=flat-square&logo=vite" alt="Vite 8" />
    <img src="https://img.shields.io/badge/Status-Development-yellow?style=flat-square" alt="Status" />
  </p>
</div>

---

## Overview

**WIP Vue + Go** is a full-stack community platform for makers, creators, and developers to share their work-in-progress projects, engage in discussions, and discover new ideas. Inspired by the maker community ethos, it combines a Vue 3 frontend with a Go backend to deliver a fast, interactive social experience.

Users can browse posts by category (popular, unanswered, search), showcase projects, upgrade to pro, and connect with helpful community members.

## Key Features

### Frontend
- **Post Feeds** — Browse discussions, popular posts, unanswered questions
- **Project Showcase** — Dedicated project listing with details
- **Search** — Full-text search across posts, projects, and users
- **User Profiles** — Member profiles with activity history
- **Join/Login Flow** — Authentication pages with form validation
- **Pro Membership** — Upgrade-to-pro page with benefits
- **Smart Sidebar** — Context-aware sidebar: ads, helpful members, search operators, streaks

### Backend (Go)
- **RESTful API** — Gin-based with organized handler/model/store layers
- **Modular Routes** — Separate route setup per feature (home, join, login, search, etc.)
- **Data Stores** — In-memory stores with comprehensive data models
- **Sidebar System** — Dynamic sidebar data with multiple widget types

## Tech Stack

| Layer | Technology |
|-------|-----------|
| **Frontend** | Vue 3 (Composition API) + Vite 8 + Vue Router |
| **Backend** | Go 1.23 + Gin |
| **Architecture** | RESTful API with modular feature organization |
| **Dev Tools** | Air (hot reload for Go) |

## Project Structure

```
wip_vue_golang_v1/
├── frontend/                    # Vue 3 SPA
│   ├── src/
│   │   ├── components/          # UI components
│   │   │   ├── contents/        # Page-specific content components
│   │   │   │   ├── posts/       # Discussion, popular, unanswered posts
│   │   │   │   ├── search/      # Search results (posts, projects, todos)
│   │   │   │   ├── join/        # Join page (left/right panels)
│   │   │   │   ├── login/       # Login form
│   │   │   │   ├── pro/         # Upgrade to pro
│   │   │   │   ├── more/        # More menu
│   │   │   │   ├── leftSidebar/ # Logo, navigation, member section
│   │   │   │   └── rightSidebar/ # Ads, members, search operators, streaks
│   │   │   └── shared/          # Shared components (btn nav)
│   │   ├── composables/         # API hooks per feature
│   │   ├── css/                 # Page-specific CSS
│   │   ├── router/              # Vue Router configuration
│   │   ├── view/                # Page-level views
│   │   ├── api/                 # Axios instance
│   │   ├── App.vue
│   │   └── main.js
│   └── ...
│
└── backend/                     # Go API server
    ├── main.go                  # Entry point
    ├── go.mod / go.sum          # Dependencies
    ├── .air.toml                # Hot reload config
    ├── handlers/                # HTTP handlers per page
    ├── models/                  # Data models
    ├── store/                   # In-memory data stores
    └── routes/                  # Route registrations per page
```

## Getting Started

### Prerequisites

- Node.js >= 20.19.0 or >= 22.12.0
- Go 1.23+
- Air (optional, for hot reload)

### Backend Setup

```bash
cd backend

# Run with hot reload
air

# Or run directly
go run main.go

# API: http://localhost:8080
```

### Frontend Setup

```bash
cd frontend
npm install
npm run dev

# Dev server: http://localhost:5173
```

### Production Build

```bash
cd frontend
npm run build
```

## Pages

| Route | Description |
|-------|-------------|
| `/` | Home — Latest discussion posts |
| `/popular` | Popular posts |
| `/unanswered` | Unanswered questions |
| `/search` | Search posts, projects, todos |
| `/projects` | Project showcase |
| `/pro` | Upgrade to pro membership |
| `/more` | More menu options |
| `/join` | User registration |
| `/login` | User login |
| `/user/:id` | User profile page |

## Author

**Ou Thorninvithyea**

- 🌐 [Portfolio](https://cv-ou-thorninvithyea-fvkg.vercel.app/)
- 🐙 [GitHub](https://github.com/OuThorninvithyea)
- 📧 Vithyeasa@gmail.com
- 📍 Phnom Penh, Cambodia

> Software Engineer specializing in full-stack development, clean code, and building modern web applications with cutting-edge technologies.

---

<div align="center">
  <sub>Built with ❤️ by Ou Thorninvithyea</sub>
</div>
