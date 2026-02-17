#!/bin/bash

# Script to push ChefIntel to GitHub

echo "ChefIntel - Push to GitHub"
echo "=========================="
echo ""

# Get GitHub username
read -p "Enter your GitHub username: " GITHUB_USERNAME

if [ -z "$GITHUB_USERNAME" ]; then
    echo "Error: GitHub username is required"
    exit 1
fi

REPO_NAME="chefIntel"

# Check if repo exists or create it
echo ""
echo "Checking if repository exists..."

# Try to create repository using GitHub API (requires token)
if [ -n "$GITHUB_TOKEN" ]; then
    echo "Creating repository using GitHub API..."
    RESPONSE=$(curl -s -w "\n%{http_code}" -X POST \
        -H "Authorization: token $GITHUB_TOKEN" \
        -H "Accept: application/vnd.github.v3+json" \
        https://api.github.com/user/repos \
        -d "{\"name\":\"$REPO_NAME\",\"private\":false,\"description\":\"Restaurant Management System\"}")
    
    HTTP_CODE=$(echo "$RESPONSE" | tail -n1)
    if [ "$HTTP_CODE" == "201" ]; then
        echo "✓ Repository created successfully"
    elif [ "$HTTP_CODE" == "422" ]; then
        echo "Repository already exists, continuing..."
    else
        echo "Note: Could not create repo via API (HTTP $HTTP_CODE)"
        echo "You may need to create it manually at: https://github.com/new"
        echo "Repository name: $REPO_NAME"
        read -p "Press Enter after creating the repository..."
    fi
else
    echo "GITHUB_TOKEN not found. Please create the repository manually:"
    echo "1. Go to: https://github.com/new"
    echo "2. Repository name: $REPO_NAME"
    echo "3. Choose Public or Private"
    echo "4. DO NOT initialize with README, .gitignore, or license"
    read -p "Press Enter after creating the repository..."
fi

# Set up remote
echo ""
echo "Setting up git remote..."

if git remote get-url origin &>/dev/null; then
    CURRENT_URL=$(git remote get-url origin)
    echo "Remote 'origin' already exists: $CURRENT_URL"
    read -p "Update remote? [y/N]: " UPDATE_REMOTE
    if [[ "$UPDATE_REMOTE" =~ ^[Yy]$ ]]; then
        git remote set-url origin "https://github.com/$GITHUB_USERNAME/$REPO_NAME.git"
        echo "✓ Updated remote"
    fi
else
    git remote add origin "https://github.com/$GITHUB_USERNAME/$REPO_NAME.git"
    echo "✓ Added remote"
fi

# Set branch to main
git branch -M main 2>/dev/null || true

# Push to GitHub
echo ""
echo "Pushing to GitHub..."
echo "You may be prompted for GitHub credentials..."

git push -u origin main

if [ $? -eq 0 ]; then
    echo ""
    echo "✓ Successfully pushed to GitHub!"
    echo "Repository URL: https://github.com/$GITHUB_USERNAME/$REPO_NAME"
else
    echo ""
    echo "Push failed. Common issues:"
    echo "1. Authentication required - use GitHub Personal Access Token"
    echo "2. Repository doesn't exist - create it at https://github.com/new"
    echo ""
    echo "To use a Personal Access Token:"
    echo "1. Go to: https://github.com/settings/tokens"
    echo "2. Generate new token (classic) with 'repo' scope"
    echo "3. Use token as password when prompted"
fi
