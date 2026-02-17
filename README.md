# ChefIntel - Restaurant Management System

A comprehensive restaurant management web application for handling front desk food orders and kitchen KOTs (Kitchen Order Tickets).

## Tech Stack

- **Backend**: Golang (Gin framework)
- **Frontend**: React.js
- **Database**: MongoDB
- **Authentication**: JWT-based multi-user system

## Features

- Multi-user authentication (Front Desk, Kitchen Staff, Admin)
- Order management from front desk
- Kitchen Order Ticket (KOT) system
- Real-time order status updates
- User role-based access control

## Project Structure

```
chefIntel/
├── backend/          # Golang backend services
│   ├── api/         # API routes
│   ├── models/      # Data models
│   ├── config/      # Configuration
│   ├── middleware/  # Auth & other middleware
│   ├── handlers/    # Request handlers
│   └── utils/       # Utility functions
├── frontend/        # React.js frontend
│   └── src/
│       ├── components/  # React components
│       ├── pages/       # Page components
│       ├── services/    # API services
│       └── context/     # React context
└── README.md
```

## Prerequisites

- Go 1.21 or higher
- Node.js 18+ and npm
- MongoDB (local or Atlas)

## Setup Instructions

### Backend Setup

1. Navigate to backend directory:
```bash
cd backend
```

2. Install dependencies:
```bash
go mod download
```

3. Create `.env` file in backend directory:
```
PORT=8080
MONGODB_URI=mongodb://localhost:27017
DB_NAME=chefintel
JWT_SECRET=your-secret-key-change-in-production
```

4. Run the backend:
```bash
go run main.go
```

The backend will run on `http://localhost:8080`

### Frontend Setup

1. Navigate to frontend directory:
```bash
cd frontend
```

2. Install dependencies:
```bash
npm install
```

3. Create `.env` file in frontend directory:
```
REACT_APP_API_URL=http://localhost:8080/api
```

4. Run the frontend:
```bash
npm start
```

The frontend will run on `http://localhost:3000`

## User Roles

- **Admin**: Full system access
- **Front Desk**: Create and manage orders
- **Kitchen**: View and update KOTs

## API Endpoints

- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - User login
- `GET /api/orders` - Get all orders (role-based)
- `POST /api/orders` - Create new order
- `PUT /api/orders/:id` - Update order
- `GET /api/kots` - Get KOTs for kitchen
- `PUT /api/kots/:id/status` - Update KOT status

## Development

This application is designed to run locally but can be easily deployed to cloud platforms when scaling is required.

## License

MIT
