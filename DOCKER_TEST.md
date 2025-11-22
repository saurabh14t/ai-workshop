# Docker Build and Test Guide

## Building the Combined Docker Image

The project includes a single multi-stage Dockerfile that builds both frontend and backend into one image.

### Build Command

```bash
docker build -t ai-workshop:latest .
```

### Build Process

The Dockerfile uses a multi-stage build:

1. **Frontend Builder**: Builds the React frontend using Node.js
2. **Backend Builder**: Builds the Go backend
3. **Final Image**: Combines both with nginx as reverse proxy

## Running Locally

### Basic Run

```bash
docker run -d \
  --name ai-workshop \
  -p 8080:8080 \
  -e GOOGLE_PROJECT_ID=your-project-id \
  -e ADMIN_PASSWORD=your-secure-password \
  -e FIRESTORE_SUBCOLLECTION_ID=workshop_2024 \
  -e BACKEND_PORT=8081 \
  ai-workshop:latest
```

### With Docker Compose

```bash
# Set environment variables in .env file or export them
export GOOGLE_PROJECT_ID=your-project-id
export ADMIN_PASSWORD=your-secure-password

# Run with docker-compose
docker-compose up -d
```

### Using Local Firebase Credentials (Optional)

For local development with Firebase credentials file:

```bash
docker run -d \
  --name ai-workshop \
  -p 8080:8080 \
  -e GOOGLE_PROJECT_ID=your-project-id \
  -e ADMIN_PASSWORD=your-secure-password \
  -e FIREBASE_CREDENTIALS_PATH=/app/firebase-credentials.json \
  -e FIRESTORE_SUBCOLLECTION_ID=workshop_2024 \
  -e BACKEND_PORT=8081 \
  -v $(pwd)/firebase-credentials.json:/app/firebase-credentials.json:ro \
  ai-workshop:latest
```

## Testing the Container

### Health Check

```bash
curl http://localhost:8080/health
# Expected: {"status":"ok"}
```

### API Endpoints

```bash
# Get attendee count
curl http://localhost:8080/api/attendees/count

# Get speakers
curl http://localhost:8080/api/speakers

# Get sessions
curl http://localhost:8080/api/sessions
```

### Frontend

Open in browser: http://localhost:8080

The frontend should load and be able to communicate with the backend API.

## Container Architecture

The container runs two services:

1. **Backend (Go)**: Runs on port 8081 internally
2. **Nginx**: Runs on port 8080, proxies `/api/*` to backend and serves frontend static files

### Startup Script

The container uses `/app/start.sh` which:
1. Starts the backend in the background
2. Waits 2 seconds for backend to initialize
3. Starts nginx in foreground

## Troubleshooting

### Check Container Logs

```bash
docker logs ai-workshop
```

### Check Container Status

```bash
docker ps -a | grep ai-workshop
```

### Access Container Shell

```bash
docker exec -it ai-workshop sh
```

### Common Issues

1. **Port Already in Use**: Stop existing containers or use a different port
   ```bash
   docker stop $(docker ps -q --filter "publish=8080")
   ```

2. **Backend Not Starting**: Check logs for Firestore connection errors
   ```bash
   docker logs ai-workshop | grep -i error
   ```

3. **Frontend Not Loading**: Verify nginx is running and serving files
   ```bash
   docker exec ai-workshop ps aux | grep nginx
   ```

4. **API Not Working**: Check backend is running and nginx proxy config
   ```bash
   docker exec ai-workshop netstat -tlnp | grep 8081
   ```

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `GOOGLE_PROJECT_ID` | Yes | - | GCP Project ID |
| `ADMIN_PASSWORD` | Yes | - | Admin panel password |
| `FIRESTORE_SUBCOLLECTION_ID` | No | `workshop_2024` | Firestore subcollection |
| `PORT` | No | `8080` | External port (nginx) |
| `BACKEND_PORT` | No | `8081` | Internal backend port |
| `FIREBASE_CREDENTIALS_PATH` | No | - | Path to credentials file (local dev only) |

## Production Deployment

For production (Cloud Run), the container automatically uses Application Default Credentials (ADC) and doesn't require a credentials file.

See [CLOUD_RUN_DEPLOYMENT.md](./CLOUD_RUN_DEPLOYMENT.md) for deployment instructions.

