import React from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import Navbar from '../components/Navbar';
import './Dashboard.css';

const Dashboard = () => {
  const { user } = useAuth();
  const navigate = useNavigate();

  return (
    <div>
      <Navbar />
      <div className="container">
        <div className="dashboard">
          <h1>Dashboard</h1>
          <div className="dashboard-cards">
            {user && (user.role === 'front_desk' || user.role === 'admin') && (
              <div className="dashboard-card" onClick={() => navigate('/orders')}>
                <h2>Orders</h2>
                <p>Manage food orders from front desk</p>
                <button className="btn btn-primary">Go to Orders</button>
              </div>
            )}
            {user && (user.role === 'kitchen' || user.role === 'admin') && (
              <div className="dashboard-card" onClick={() => navigate('/kots')}>
                <h2>Kitchen Order Tickets</h2>
                <p>View and manage KOTs</p>
                <button className="btn btn-primary">Go to KOTs</button>
              </div>
            )}
          </div>
          <div className="user-info">
            <h3>User Information</h3>
            <p><strong>Username:</strong> {user?.username}</p>
            <p><strong>Email:</strong> {user?.email}</p>
            <p><strong>Role:</strong> {user?.role}</p>
          </div>
        </div>
      </div>
    </div>
  );
};

export default Dashboard;
