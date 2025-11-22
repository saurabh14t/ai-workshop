# AppDirect India AI Workshop - Event Registration

A stunning production-ready React SPA for event registration with a Golang backend and Firestore database.

## Project Structure

```
ai-workshop/
├── frontend/          # React SPA with TypeScript
├── backend/           # Golang REST API server
├── .env.example       # Environment variables template
└── docker-compose.yml # Docker configuration
```

## Features

- **Hero Section** with call-to-action buttons
- **Sessions & Speakers** grid display
- **Registration Form** with live attendee count
- **Location** section with Google Maps integration
- **Admin Panel** (password-protected) with:
  - Attendee management
  - Speaker CRUD operations
  - Session CRUD operations
  - Analytics (Pie chart by Designation)

## Quick Start

See [SETUP.md](./SETUP.md) for detailed setup instructions.

### Quick Setup

1. **Firebase Setup**: Create a Firebase project, enable Firestore, and download service account JSON
2. **Environment**: Copy `.env.example` to `.env` and configure
3. **Backend**: `cd backend && go mod download && go run main.go`
4. **Frontend**: `cd frontend && npm install && npm run dev`
5. **Docker**: `docker-compose up --build` (optional)

## Security

- All sensitive data stored in environment variables
- Firebase credentials excluded from repository
- Password-protected admin panel
- CORS configured for production

## Tech Stack

- **Frontend:** React 18, TypeScript, Vite, Tailwind CSS, React Router, Axios, Recharts
- **Backend:** Golang, Gin, Firebase Admin SDK
- **Database:** Google Firestore

