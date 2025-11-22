# Google Cloud Run Deployment Guide

This guide explains how to deploy the application to Google Cloud Run without using Firebase service account files.

## Prerequisites

1. Google Cloud Project with billing enabled
2. Firestore enabled in your GCP project
3. `gcloud` CLI installed and configured
4. Docker installed locally (for building images)

## Key Changes for Cloud Run

### Application Default Credentials (ADC)

The application now uses Application Default Credentials (ADC) when running on Cloud Run. This means:
- No service account JSON file needed
- Cloud Run automatically provides credentials
- More secure and follows GCP best practices

### Environment Variables

The following environment variables are required:

- `GOOGLE_PROJECT_ID`: Your GCP project ID (required)
- `ADMIN_PASSWORD`: Admin password for the admin panel (required)
- `FIRESTORE_SUBCOLLECTION_ID`: Firestore subcollection ID (optional, defaults to "workshop_2024")
- `PORT`: Port to listen on (Cloud Run sets this automatically, defaults to 8080)
- `BACKEND_PORT`: Internal backend port (optional, defaults to 8081)

## Deployment Steps

### 1. Build and Push Docker Image

```bash
# Set your project ID
export PROJECT_ID=your-project-id
export IMAGE_NAME=ai-workshop
export REGION=us-central1

# Build the image
docker build -t gcr.io/$PROJECT_ID/$IMAGE_NAME:latest .

# Push to Google Container Registry
docker push gcr.io/$PROJECT_ID/$IMAGE_NAME:latest
```

### 2. Deploy to Cloud Run

```bash
gcloud run deploy ai-workshop \
  --image gcr.io/$PROJECT_ID/$IMAGE_NAME:latest \
  --platform managed \
  --region $REGION \
  --allow-unauthenticated \
  --set-env-vars GOOGLE_PROJECT_ID=$PROJECT_ID \
  --set-env-vars ADMIN_PASSWORD=your-secure-password \
  --set-env-vars FIRESTORE_SUBCOLLECTION_ID=workshop_2024 \
  --set-env-vars BACKEND_PORT=8081 \
  --port 8080 \
  --memory 512Mi \
  --cpu 1 \
  --timeout 300 \
  --max-instances 10
```

### 3. Grant Firestore Permissions

The Cloud Run service needs permission to access Firestore. Grant the necessary IAM role:

```bash
# Get the service account email
SERVICE_ACCOUNT=$(gcloud run services describe ai-workshop \
  --platform managed \
  --region $REGION \
  --format 'value(spec.template.spec.serviceAccountName)')

# Grant Firestore access
gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:$SERVICE_ACCOUNT" \
  --role="roles/datastore.user"
```

If the service account is not set, use the default Compute Engine service account:

```bash
gcloud projects add-iam-policy-binding $PROJECT_ID \
  --member="serviceAccount:$PROJECT_ID-compute@developer.gserviceaccount.com" \
  --role="roles/datastore.user"
```

### 4. Verify Deployment

After deployment, Cloud Run will provide a URL. Test the deployment:

```bash
# Get the service URL
SERVICE_URL=$(gcloud run services describe ai-workshop \
  --platform managed \
  --region $REGION \
  --format 'value(status.url)')

# Test health endpoint
curl $SERVICE_URL/health

# Test API endpoint
curl $SERVICE_URL/api/attendees/count
```

## Local Development vs Cloud Run

### Local Development

For local development, you can still use a service account JSON file:

```bash
export FIREBASE_CREDENTIALS_PATH=./firebase-credentials.json
export GOOGLE_PROJECT_ID=your-project-id
export ADMIN_PASSWORD=your-password
```

### Cloud Run

On Cloud Run, the application automatically detects the environment and uses ADC. No credentials file is needed.

## Troubleshooting

### Firestore Permission Errors

If you see permission errors, ensure the service account has the `roles/datastore.user` role:

```bash
gcloud projects get-iam-policy $PROJECT_ID \
  --flatten="bindings[].members" \
  --filter="bindings.role:roles/datastore.user"
```

### Port Configuration

Cloud Run sets the `PORT` environment variable automatically. The application uses:
- Port 8080: External port (set by Cloud Run)
- Port 8081: Internal backend port (for nginx proxy)

### Health Check

The health check endpoint is available at `/health`. Cloud Run uses this to verify the service is running.

## Continuous Deployment

You can set up continuous deployment using Cloud Build:

1. Create a `cloudbuild.yaml`:

```yaml
steps:
  - name: 'gcr.io/cloud-builders/docker'
    args: ['build', '-t', 'gcr.io/$PROJECT_ID/ai-workshop:$SHORT_SHA', '.']
  - name: 'gcr.io/cloud-builders/docker'
    args: ['push', 'gcr.io/$PROJECT_ID/ai-workshop:$SHORT_SHA']
  - name: 'gcr.io/cloud-builders/gcloud'
    args:
      - 'run'
      - 'deploy'
      - 'ai-workshop'
      - '--image=gcr.io/$PROJECT_ID/ai-workshop:$SHORT_SHA'
      - '--region=us-central1'
      - '--platform=managed'
```

2. Trigger builds on git push:

```bash
gcloud builds triggers create github \
  --repo-name=your-repo \
  --repo-owner=your-username \
  --branch-pattern="^main$" \
  --build-config=cloudbuild.yaml
```

## Security Best Practices

1. **Never commit credentials**: Use environment variables or Secret Manager
2. **Use Secret Manager for sensitive data**:

```bash
# Create secret
echo -n "your-password" | gcloud secrets create admin-password --data-file=-

# Grant access to Cloud Run service
gcloud secrets add-iam-policy-binding admin-password \
  --member="serviceAccount:$SERVICE_ACCOUNT" \
  --role="roles/secretmanager.secretAccessor"

# Use in deployment
gcloud run deploy ai-workshop \
  --update-secrets ADMIN_PASSWORD=admin-password:latest
```

3. **Enable authentication** if needed (remove `--allow-unauthenticated`)
4. **Set resource limits** to prevent resource exhaustion
5. **Use VPC connector** if accessing private resources

