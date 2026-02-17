import React from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../context/AuthContext';
import './Navbar.css';

const Navbar = () => {
  const { user, logout } = useAuth();
  const navigate = useNavigate();

  const handleLogout = () => {
    logout();
    navigate('/login');
  };

  return (
    <nav className="navbar">
      <div className="navbar-container">
        <Link to="/dashboard" className="navbar-brand">
          ChefIntel
        </Link>
        <div className="navbar-menu">
          {user && (
            <>
              {user.role === 'front_desk' || user.role === 'admin' ? (
                <Link to="/orders" className="navbar-link">
                  Orders
                </Link>
              ) : null}
              {user.role === 'kitchen' || user.role === 'admin' ? (
                <Link to="/kots" className="navbar-link">
                  KOTs
                </Link>
              ) : null}
              <span className="navbar-user">Welcome, {user.username}</span>
              <span className="navbar-role">({user.role})</span>
              <button onClick={handleLogout} className="btn btn-secondary">
                Logout
              </button>
            </>
          )}
        </div>
      </div>
    </nav>
  );
};

export default Navbar;
