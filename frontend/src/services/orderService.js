import api from './authService';

export const orderService = {
  getOrders: () => {
    return api.get('/orders');
  },
  getOrder: (id) => {
    return api.get(`/orders/${id}`);
  },
  createOrder: (orderData) => {
    return api.post('/orders', orderData);
  },
  updateOrder: (id, status) => {
    return api.put(`/orders/${id}`, { status });
  },
};
