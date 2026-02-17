#!/bin/bash

# Script to help set up GitHub repository for ChefIntel

echo "ChefIntel - GitHub Repository Setup"
echo "===================================="
echo ""

# Check if git is initialized
if [ ! -d ".git" ]; then
    echo "Error: Git repository not initialized"
    exit 1
fi

# Get GitHub username
read -p "Enter your GitHub username: " GITHUB_USERNAME

if [ -z "$GITHUB_USERNAME" ]; then
    echo "Error: GitHub username is required"
    exit 1
fi

# Ask for repository name (default: chefIntel)
read -p "Enter repository name [chefIntel]: " REPO_NAME
REPO_NAME=${REPO_NAME:-chefIntel}

# Ask for remote type
echo ""
echo "Choose remote type:"
echo "1) HTTPS (https://github.com/$GITHUB_USERNAME/$REPO_NAME.git)"
echo "2) SSH (git@github.com:$GITHUB_USERNAME/$REPO_NAME.git)"
read -p "Enter choice [1]: " REMOTE_TYPE
REMOTE_TYPE=${REMOTE_TYPE:-1}

# Set remote URL
if [ "$REMOTE_TYPE" == "2" ]; then
    REMOTE_URL="git@github.com:$GITHUB_USERNAME/$REPO_NAME.git"
else
    REMOTE_URL="https://github.com/$GITHUB_USERNAME/$REPO_NAME.git"
fi

# Check if remote already exists
if git remote get-url origin &>/dev/null; then
    echo ""
    read -p "Remote 'origin' already exists. Overwrite? [y/N]: " OVERWRITE
    if [[ "$OVERWRITE" =~ ^[Yy]$ ]]; then
        git remote set-url origin "$REMOTE_URL"
        echo "✓ Updated remote 'origin' to $REMOTE_URL"
    else
        echo "Keeping existing remote"
    fi
else
    git remote add origin "$REMOTE_URL"
    echo "✓ Added remote 'origin' as $REMOTE_URL"
fi

# Set branch to main
git branch -M main 2>/dev/null || true

echo ""
echo "Setup complete!"
echo ""
echo "Next steps:"
echo "1. Create the repository '$REPO_NAME' on GitHub (if not already created)"
echo "2. Run: git push -u origin main"
echo ""
echo "To create the repository on GitHub, visit:"
echo "https://github.com/new"
echo "Repository name: $REPO_NAME"
echo "Visibility: Choose Public or Private"
echo "DO NOT initialize with README, .gitignore, or license (we already have these)"
