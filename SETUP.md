# Setup Guide

## Prerequisites

Before starting, ensure you have the following installed:

- **Go** (1.21 or higher): [Download](https://golang.org/dl/)
- **Node.js** (18+): [Download](https://nodejs.org/)
- **MongoDB**: [Download](https://www.mongodb.com/try/download/community) or use [MongoDB Atlas](https://www.mongodb.com/cloud/atlas) for cloud hosting

## Quick Start

### 1. Clone and Setup Backend

```bash
cd backend

# Copy environment file
cp .env.example .env

# Edit .env file with your MongoDB connection string
# For local MongoDB: mongodb://localhost:27017
# For MongoDB Atlas: mongodb+srv://username:password@cluster.mongodb.net

# Install Go dependencies
go mod download

# Run the backend server
go run main.go
```

The backend will start on `http://localhost:8080`

### 2. Setup Frontend

Open a new terminal:

```bash
cd frontend

# Copy environment file
cp .env.example .env

# Install dependencies
npm install

# Start the development server
npm start
```

The frontend will start on `http://localhost:3000`

### 3. Create Your First User

You can register a new user through the frontend interface, or use the API:

```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "email": "admin@chefintel.com",
    "password": "password123",
    "role": "admin"
  }'
```

Available roles:
- `admin` - Full system access
- `front_desk` - Can create and manage orders
- `kitchen` - Can view and update KOTs

## GitHub Repository Setup

To push this repository to GitHub:

```bash
# Add your GitHub remote (replace YOUR_USERNAME with your GitHub username)
git remote add origin https://github.com/YOUR_USERNAME/chefIntel.git

# Push to GitHub
git branch -M main
git push -u origin main
```

Or if you prefer SSH:

```bash
git remote add origin git@github.com:YOUR_USERNAME/chefIntel.git
git branch -M main
git push -u origin main
```

## Troubleshooting

### MongoDB Connection Issues

- Ensure MongoDB is running: `mongod` (for local) or check your Atlas connection string
- Verify the connection string in `.env` file
- Check firewall settings if using cloud MongoDB

### Port Already in Use

- Backend: Change `PORT` in `backend/.env`
- Frontend: React will prompt to use a different port automatically

### CORS Errors

- Ensure backend CORS middleware allows your frontend URL
- Check that `REACT_APP_API_URL` in frontend `.env` matches your backend URL

## Development Tips

- Backend logs will show API requests and errors
- Frontend console will show API calls and responses
- Use browser DevTools to inspect network requests
- MongoDB Compass is helpful for viewing database data
