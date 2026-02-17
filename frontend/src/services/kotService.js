import api from './authService';

export const kotService = {
  getKOTs: () => {
    return api.get('/kots');
  },
  getKOT: (id) => {
    return api.get(`/kots/${id}`);
  },
  updateKOTStatus: (id, status) => {
    return api.put(`/kots/${id}/status`, { status });
  },
};
