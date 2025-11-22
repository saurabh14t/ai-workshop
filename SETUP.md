# Setup Instructions

## Prerequisites

- Node.js 18+ and npm
- Go 1.21+
- Firebase project with Firestore enabled
- Docker (optional, for containerized deployment)

## Step 1: Firebase Setup

1. Go to [Firebase Console](https://console.firebase.google.com/)
2. Create a new project or select an existing one
3. Enable Firestore Database
4. Go to Project Settings > Service Accounts
5. Click "Generate New Private Key" to download the service account JSON file
6. Save the file as `firebase-credentials.json` in the project root
7. **Important**: Add `firebase-credentials.json` to `.gitignore` (already included)

## Step 2: Environment Variables

Create a `.env` file in the project root (copy from `.env.example`):

```bash
# Backend
PORT=8080
FIREBASE_CREDENTIALS_PATH=./firebase-credentials.json
FIRESTORE_SUBCOLLECTION_ID=workshop_2024
ADMIN_PASSWORD=your-secure-password-here

# Frontend
VITE_API_URL=http://localhost:8080/api
```

**Security Note**: Never commit `.env` or `firebase-credentials.json` to version control.

## Step 3: Backend Setup

```bash
cd backend
go mod download
go run main.go
```

The backend will start on `http://localhost:8080`

## Step 4: Frontend Setup

```bash
cd frontend
npm install
npm run dev
```

The frontend will start on `http://localhost:3000`

## Step 5: Docker Setup (Optional)

```bash
# Build and run with docker-compose
docker-compose up --build

# Or run individually
cd backend
docker build -t workshop-backend .
docker run -p 8080:8080 --env-file ../.env -v $(pwd)/../firebase-credentials.json:/app/firebase-credentials.json workshop-backend

cd frontend
docker build -t workshop-frontend .
docker run -p 3000:80 workshop-frontend
```

## Firestore Structure

The application uses the following Firestore structure:

```
{SUBOLLECTION_ID}/
  ├── attendees/
  │   └── list/
  │       └── {attendee_id}/
  ├── speakers/
  │   └── list/
  │       └── {speaker_id}/
  └── sessions/
      └── list/
          └── {session_id}/
```

Where `SUBOLLECTION_ID` is set via the `FIRESTORE_SUBCOLLECTION_ID` environment variable.

## Testing

1. **Public Registration**: Visit `http://localhost:3000` and register as an attendee
2. **Admin Panel**: Visit `http://localhost:3000/admin` and login with the admin password
3. **API Health Check**: Visit `http://localhost:8080/health`

## Troubleshooting

### Backend Issues

- **Firestore connection error**: Ensure `firebase-credentials.json` is in the correct path
- **Port already in use**: Change `PORT` in `.env` or kill the process using port 8080

### Frontend Issues

- **API connection error**: Ensure backend is running and `VITE_API_URL` is correct
- **Build errors**: Run `npm install` again and check Node.js version

### Firestore Issues

- **Permission denied**: Ensure the service account has Firestore read/write permissions
- **Collection not found**: Collections are created automatically on first write

