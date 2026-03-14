#!/bin/bash
# Script to push code to local Gitea server

GITEA_URL="http://localhost:3000"
PROJECT_DIR="/home/tang/openclaw/build"

# List projects
echo "Projects in build directory:"
ls -la "$PROJECT_DIR"

# Example: Push blood-glucose-tracker to Gitea
PROJECT="blood-glucose-tracker"
REPO_URL="git@localhost:git/${PROJECT}.git"

cd "$PROJECT_DIR/$PROJECT"

# If no remote, add one
if ! git remote geturl origin 2>/dev/null; then
    # Try HTTP URL instead
    git remote add origin "${GITEA_URL}/git/${PROJECT}.git"
fi

# Push to Gitea
echo "Pushing to Gitea..."
git push -u origin main

echo "Done!"
