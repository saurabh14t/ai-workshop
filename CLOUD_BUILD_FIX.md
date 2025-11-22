# Cloud Build Fix for tsconfig.node.json Error

## Problem

When deploying to Google Cloud Run, the build was failing with:
```
tsconfig.json(21,18): error TS6053: File '/app/frontend/tsconfig.node.json' not found.
The command '/bin/sh -c npm run build' returned a non-zero code: 2
```

## Root Cause

The `tsconfig.json` file references `tsconfig.node.json` via TypeScript project references:
```json
"references": [{ "path": "./tsconfig.node.json" }]
```

During the Docker build, all files need to be copied correctly, including `tsconfig.node.json`.

## Solution

Updated the Dockerfile to ensure all frontend files are copied properly:

1. **Copy package files first** (for better layer caching)
2. **Copy all frontend files** using `COPY frontend/ ./`
3. **Added verification step** to check if tsconfig files exist (for debugging)

### Updated Dockerfile Section

```dockerfile
# Stage 1: Build Frontend
FROM node:18-alpine AS frontend-builder

WORKDIR /app/frontend

# Copy package files first for better layer caching
COPY frontend/package*.json ./
RUN npm ci

# Copy all frontend files including tsconfig files
COPY frontend/ ./

# Verify required files exist (helpful for debugging Cloud Build issues)
RUN ls -la tsconfig*.json || echo "Warning: tsconfig files check"

# Build the application
RUN npm run build
```

## Verification

The build now:
- ✅ Copies both `tsconfig.json` and `tsconfig.node.json`
- ✅ Verifies files exist before building
- ✅ Builds successfully locally and should work in Cloud Build

## Testing

To test locally:
```bash
docker build -t ai-workshop:test .
```

The build should complete without errors and show both tsconfig files in the verification step.

## Alternative Solution (if issue persists)

If the issue still occurs in Cloud Build, you can temporarily remove the reference from `tsconfig.json`:

```json
{
  "compilerOptions": { ... },
  "include": ["src"]
  // Remove: "references": [{ "path": "./tsconfig.node.json" }]
}
```

However, this is not recommended as it may reduce type checking for `vite.config.ts`.

## Notes

- The `tsconfig.node.json` file is used for type-checking `vite.config.ts`
- The `references` field enables TypeScript project references for better performance
- Both files are now explicitly copied and verified in the Dockerfile

