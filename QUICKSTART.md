# Quick Start Guide

## 🚀 Getting Started in 5 Minutes

### Step 1: Install Prerequisites

- **Go**: Download from https://golang.org/dl/
- **Node.js**: Download from https://nodejs.org/
- **MongoDB**: 
  - Local: Download from https://www.mongodb.com/try/download/community
  - Cloud: Use MongoDB Atlas (free tier available)

### Step 2: Setup Backend

```bash
cd backend
cp .env.example .env
# Edit .env with your MongoDB URI
go mod download
go run main.go
```

Backend runs on: `http://localhost:8080`

### Step 3: Setup Frontend

Open a new terminal:

```bash
cd frontend
cp .env.example .env
npm install
npm start
```

Frontend runs on: `http://localhost:3000`

### Step 4: Create Your First User

1. Open `http://localhost:3000`
2. Click "Register" (or use the API)
3. Register with role: `admin`, `front_desk`, or `kitchen`
4. Login and start using the system!

## 📋 Default Configuration

- **Backend Port**: 8080
- **Frontend Port**: 3000
- **Database**: MongoDB (local or Atlas)

## 🔐 User Roles

- **admin**: Full access to all features
- **front_desk**: Can create and manage orders
- **kitchen**: Can view and update KOTs

## 🌐 Push to GitHub

```bash
# Run the setup script
./scripts/setup-github.sh

# Or manually:
git remote add origin https://github.com/YOUR_USERNAME/chefIntel.git
git push -u origin main
```

## 📚 Next Steps

- Read `SETUP.md` for detailed setup instructions
- Read `README.md` for project overview
- Start creating orders and managing your restaurant!

## 🆘 Need Help?

- Check `SETUP.md` for troubleshooting
- Ensure MongoDB is running
- Verify all environment variables are set correctly
