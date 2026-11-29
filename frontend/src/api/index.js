import axios from "axios";

const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || "http://localhost:8080"
});

// Helper to set or remove the Authorization header
export const setAuthToken = (token) => {
  if (token) {
    api.defaults.headers.common['Authorization'] = `Bearer ${token}`;
  } else {
    delete api.defaults.headers.common['Authorization'];
  }
};

export const login = async (email, password) => {
  const res = await api.post("/auth/login", { email, password });
  return res.data;
};

export const fetchConsents = async (userId) => {
  const res = await api.get(`/users/${userId}/consents`);
  return res.data;
};

export const revokeConsent = async (consentId) => {
  const res = await api.post(`/consents/${consentId}/revoke`);
  return res.data;
};

export const createConsent = async (payload) => {
  const res = await api.post(`/consents`, payload);
  return res.data;
};

export const fetchCMPConfig = async () => {
  const res = await api.get(`/cmp/config`);
  return res.data;
};

export const fetchAssets = async () => {
  const res = await api.get("/admin/assets");
  return res.data;
};

export const createAsset = async (payload) => {
  const res = await api.post("/admin/assets", payload);
  return res.data;
};

export const fetchTemplates = async () => {
  const res = await api.get("/admin/templates");
  return res.data;
};

export const createTemplate = async (payload) => {
  const res = await api.post(`/admin/templates`, payload);
  return res.data;
};

// Purposes
export const fetchPurposes = async () => {
  const res = await api.get(`/admin/purposes`);
  return res.data;
};

export const createPurpose = async (payload) => {
  const res = await api.post(`/admin/purposes`, payload);
  return res.data;
};

export const updatePurpose = async (payload) => {
  const res = await api.put(`/admin/purposes`, payload);
  return res.data;
};

export const deletePurpose = async (id) => {
  const res = await api.delete(`/admin/purposes/${id}`);
  return res.data;
};

// Vendors
export const fetchVendors = async () => {
  const res = await api.get(`/admin/vendors`);
  return res.data;
};

export const createVendor = async (payload) => {
  const res = await api.post(`/admin/vendors`, payload);
  return res.data;
};

export const updateVendor = async (payload) => {
  const res = await api.put(`/admin/vendors`, payload);
  return res.data;
};

export const deleteVendor = async (id) => {
  const res = await api.delete(`/admin/vendors/${id}`);
  return res.data;
};

export const fetchClients = async () => {
  const res = await api.get("/clients");
  return res.data;
};

export const createClient = async (payload) => {
  const res = await api.post("/clients", payload);
  return res.data;
};

export const rotateClientSecret = async (clientId) => {
  const res = await api.post(`/clients/${clientId}/rotate`);
  return res.data;
};

export const fetchAuditLogs = async () => {
  const res = await api.get("/admin/audit");
  return res.data.data?.logs || [];
};

export const requestOrganizationSignup = async (payload) => {
  const res = await api.post("/organizations/signup", payload);
  return res.data;
};

export const fetchOrganizationsByStatus = async (status = "pending") => {
  const res = await api.get("/admin/organizations", {
    params: { status },
  });
  return res.data;
};

export const approveOrganization = async (id, note = "") => {
  const res = await api.post(`/admin/organizations/${id}/approve`, { note });
  return res.data;
};

export const rejectOrganization = async (id, note = "") => {
  const res = await api.post(`/admin/organizations/${id}/reject`, { note });
  return res.data;
};

export default api;
