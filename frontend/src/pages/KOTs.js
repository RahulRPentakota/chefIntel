import React, { useState, useEffect } from 'react';
import { useAuth } from '../context/AuthContext';
import { kotService } from '../services/kotService';
import Navbar from '../components/Navbar';
import './KOTs.css';

const KOTs = () => {
  const { user } = useAuth();
  const [kots, setKOTs] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    fetchKOTs();
    const interval = setInterval(fetchKOTs, 5000); // Refresh every 5 seconds
    return () => clearInterval(interval);
  }, []);

  const fetchKOTs = async () => {
    try {
      const response = await kotService.getKOTs();
      setKOTs(response.data);
      setLoading(false);
    } catch (err) {
      setError('Failed to fetch KOTs');
      setLoading(false);
    }
  };

  const handleStatusUpdate = async (kotId, status) => {
    try {
      await kotService.updateKOTStatus(kotId, status);
      fetchKOTs();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to update KOT status');
    }
  };

  const getStatusColor = (status) => {
    const colors = {
      pending: '#ffc107',
      confirmed: '#17a2b8',
      preparing: '#007bff',
      ready: '#28a745',
    };
    return colors[status] || '#6c757d';
  };

  if (loading) {
    return (
      <div>
        <Navbar />
        <div className="container">Loading...</div>
      </div>
    );
  }

  return (
    <div>
      <Navbar />
      <div className="container">
        <div className="kots-page">
          <h1>Kitchen Order Tickets (KOTs)</h1>
          {error && <div className="error">{error}</div>}

          <div className="kots-grid">
            {kots.length === 0 ? (
              <div className="no-kots">No KOTs available</div>
            ) : (
              kots.map((kot) => (
                <div key={kot.id} className="kot-card">
                  <div className="kot-header">
                    <div>
                      <h2>KOT #{kot.order_number}</h2>
                      <p>Table: {kot.table_number}</p>
                      <p className="kot-time">
                        {new Date(kot.created_at).toLocaleString()}
                      </p>
                    </div>
                    <span
                      className="kot-status"
                      style={{ backgroundColor: getStatusColor(kot.status) }}
                    >
                      {kot.status.toUpperCase()}
                    </span>
                  </div>

                  <div className="kot-items">
                    <h3>Items:</h3>
                    {kot.items.map((item, idx) => (
                      <div key={idx} className="kot-item">
                        <div className="kot-item-info">
                          <span className="kot-item-name">{item.name}</span>
                          {item.notes && (
                            <span className="kot-item-notes">({item.notes})</span>
                          )}
                        </div>
                        <span className="kot-item-qty">Qty: {item.quantity}</span>
                      </div>
                    ))}
                  </div>

                  <div className="kot-actions">
                    {kot.status === 'pending' || kot.status === 'confirmed' ? (
                      <button
                        className="btn btn-primary"
                        onClick={() => handleStatusUpdate(kot.id, 'preparing')}
                      >
                        Start Preparing
                      </button>
                    ) : null}
                    {kot.status === 'preparing' && (
                      <button
                        className="btn btn-success"
                        onClick={() => handleStatusUpdate(kot.id, 'ready')}
                      >
                        Mark Ready
                      </button>
                    )}
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      </div>
    </div>
  );
};

export default KOTs;
