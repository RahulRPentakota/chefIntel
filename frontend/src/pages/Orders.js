import React, { useState, useEffect } from 'react';
import { useAuth } from '../context/AuthContext';
import { orderService } from '../services/orderService';
import Navbar from '../components/Navbar';
import OrderForm from '../components/OrderForm';
import './Orders.css';

const Orders = () => {
  const { user } = useAuth();
  const [orders, setOrders] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    fetchOrders();
  }, []);

  const fetchOrders = async () => {
    try {
      const response = await orderService.getOrders();
      setOrders(response.data);
      setLoading(false);
    } catch (err) {
      setError('Failed to fetch orders');
      setLoading(false);
    }
  };

  const handleCreateOrder = async (orderData) => {
    try {
      await orderService.createOrder(orderData);
      setShowForm(false);
      fetchOrders();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to create order');
    }
  };

  const handleUpdateStatus = async (orderId, status) => {
    try {
      await orderService.updateOrder(orderId, status);
      fetchOrders();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to update order');
    }
  };

  const getStatusColor = (status) => {
    const colors = {
      pending: '#ffc107',
      confirmed: '#17a2b8',
      preparing: '#007bff',
      ready: '#28a745',
      served: '#6c757d',
      cancelled: '#dc3545',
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
        <div className="orders-page">
          <div className="orders-header">
            <h1>Orders</h1>
            {(user?.role === 'front_desk' || user?.role === 'admin') && (
              <button
                className="btn btn-primary"
                onClick={() => setShowForm(!showForm)}
              >
                {showForm ? 'Cancel' : 'New Order'}
              </button>
            )}
          </div>

          {error && <div className="error">{error}</div>}

          {showForm && (
            <OrderForm
              onSubmit={handleCreateOrder}
              onCancel={() => setShowForm(false)}
            />
          )}

          <div className="orders-list">
            {orders.length === 0 ? (
              <div className="no-orders">No orders found</div>
            ) : (
              orders.map((order) => (
                <div key={order.id} className="order-card">
                  <div className="order-header">
                    <div>
                      <h3>Order #{order.order_number}</h3>
                      <p>Table: {order.table_number}</p>
                    </div>
                    <span
                      className="order-status"
                      style={{ backgroundColor: getStatusColor(order.status) }}
                    >
                      {order.status.toUpperCase()}
                    </span>
                  </div>
                  <div className="order-items">
                    {order.items.map((item, idx) => (
                      <div key={idx} className="order-item">
                        <span>{item.name}</span>
                        <span>
                          {item.quantity} x ${item.price.toFixed(2)}
                        </span>
                      </div>
                    ))}
                  </div>
                  <div className="order-footer">
                    <div className="order-total">
                      Total: ${order.total_amount.toFixed(2)}
                    </div>
                    {(user?.role === 'front_desk' || user?.role === 'admin') && (
                      <div className="order-actions">
                        {order.status === 'pending' && (
                          <button
                            className="btn btn-success"
                            onClick={() => handleUpdateStatus(order.id, 'confirmed')}
                          >
                            Confirm
                          </button>
                        )}
                        {order.status === 'confirmed' && (
                          <button
                            className="btn btn-primary"
                            onClick={() => handleUpdateStatus(order.id, 'preparing')}
                          >
                            Start Preparing
                          </button>
                        )}
                        {order.status === 'ready' && (
                          <button
                            className="btn btn-success"
                            onClick={() => handleUpdateStatus(order.id, 'served')}
                          >
                            Mark Served
                          </button>
                        )}
                        {order.status !== 'cancelled' && order.status !== 'served' && (
                          <button
                            className="btn btn-danger"
                            onClick={() => handleUpdateStatus(order.id, 'cancelled')}
                          >
                            Cancel
                          </button>
                        )}
                      </div>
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

export default Orders;
