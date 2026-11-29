import React, { createContext, useContext, useState, useEffect } from 'react';
import { login as apiLogin, setAuthToken } from '../api';

const AuthContext = createContext();

export const useAuth = () => {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within an AuthProvider');
  }
  return context;
};

export const AuthProvider = ({ children }) => {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);

  // Check for existing session on app load
  useEffect(() => {
    const checkAuth = async () => {
      try {
        const token = localStorage.getItem('authToken');
        const userType = localStorage.getItem('userType');
        const userData = localStorage.getItem('userData');

        if (token && userType && userData) {
          // ensure axios uses token
          setAuthToken(token);

          setUser({
            ...JSON.parse(userData),
            type: userType,
            token: token
          });
        }
      } catch (error) {
        console.error('Auth check failed:', error);
        // Clear invalid data
        localStorage.removeItem('authToken');
        localStorage.removeItem('userType');
        localStorage.removeItem('userData');
      } finally {
        setLoading(false);
      }
    };

    checkAuth();
  }, []);

  const login = async (credentials, userType) => {
    try {
      setLoading(true);

      // Call backend login endpoint
      const res = await apiLogin(credentials.email, credentials.password);

      if (!res || res.success === false) {
        const message = res?.error || 'Login failed';
        return { success: false, error: message };
      }

      // backend response shape: { success: true, data: { token: "..." } }
      const token = res.data?.token;
      if (!token) {
        return { success: false, error: 'No token returned from server' };
      }

      // Store token and minimal user info
      localStorage.setItem('authToken', token);
      localStorage.setItem('userType', userType || 'end_user');
      const userData = { email: credentials.email, type: userType || 'end_user' };
      localStorage.setItem('userData', JSON.stringify(userData));

      // set axios auth header
      setAuthToken(token);

      setUser({ ...userData, token });
      return { success: true, user: userData };
    } catch (error) {
      console.error('Login failed:', error?.response || error.message || error);
      const msg = error?.response?.data?.error || error.message || 'Login failed';

      // If backend is unreachable (network error), fall back to a minimal mocked session
      if (!error?.response) {
        const fallbackToken = 'mock_token_' + Date.now();
        const fallbackUser = { email: credentials.email || 'demo@local', type: userType || 'end_user' };
        try {
          localStorage.setItem('authToken', fallbackToken);
          localStorage.setItem('userType', fallbackUser.type);
          localStorage.setItem('userData', JSON.stringify(fallbackUser));
          setAuthToken(fallbackToken);
          setUser({ ...fallbackUser, token: fallbackToken });
          return { success: true, user: fallbackUser, fallback: true };
        } catch (e) {
          // continue to return error below
        }
      }

      return { success: false, error: msg };
    } finally {
      setLoading(false);
    }
  };

  // Demo login that always creates a local mocked session (bypasses backend)
  const demoLogin = async (userType, overrides = {}) => {
    setLoading(true);
    try {
      // Build small mocked user payload depending on type
      let userData;
      switch (userType) {
        case 'end_user':
          userData = {
            id: overrides.id || 'demo_user_' + Date.now(),
            name: overrides.name || 'Demo Student/Patient',
            email: overrides.email || 'demo@student.local',
            type: 'end_user',
            institutions: overrides.institutions || ['demo-institution']
          };
          break;
        case 'institution_admin':
          userData = {
            id: overrides.id || 'demo_admin_' + Date.now(),
            name: overrides.name || 'Demo Institution Admin',
            email: overrides.email || 'demo@institution.local',
            type: 'institution_admin',
            institution: overrides.institution || { id: 'demo-institution', name: 'Demo Institution' },
            permissions: overrides.permissions || ['manage_consents', 'view_reports']
          };
          break;
        case 'system_admin':
          userData = {
            id: overrides.id || 'demo_sysadmin_' + Date.now(),
            name: overrides.name || 'Demo System Admin',
            email: overrides.email || 'admin@demo.local',
            type: 'system_admin',
            permissions: overrides.permissions || ['approve_institutions', 'system_monitoring']
          };
          break;
        default:
          userData = { id: 'demo_' + Date.now(), name: 'Demo User', email: 'demo@local', type: 'end_user' };
      }

      const token = 'demo_token_' + Date.now();
      localStorage.setItem('authToken', token);
      localStorage.setItem('userType', userData.type);
      localStorage.setItem('userData', JSON.stringify(userData));
      setAuthToken(token);
      setUser({ ...userData, token });
      return { success: true, user: userData, demo: true };
    } catch (error) {
      console.error('Demo login failed:', error);
      return { success: false, error: 'Demo login failed' };
    } finally {
      setLoading(false);
    }
  };

  const logout = () => {
    // Log logout event for audit trail
    const logoutEvent = {
      id: `audit_logout_${Date.now()}`,
      action_type: "logout",
      user_id: user?.email || user?.name || "unknown",
      resource_type: "user",
      resource_id: user?.id || "unknown",
      details: `User ${user?.name || 'Unknown'} logged out of the system`,
      timestamp: new Date().toISOString(),
      ip_address: "192.168.1.100" // In real app, get actual IP
    };

    // Store logout event in localStorage for audit trail
    const existingLogs = JSON.parse(localStorage.getItem('auditLogs') || '[]');
    existingLogs.unshift(logoutEvent); // Add to beginning
    localStorage.setItem('auditLogs', JSON.stringify(existingLogs.slice(0, 100))); // Keep last 100 events

    localStorage.removeItem('authToken');
    localStorage.removeItem('userType');
    localStorage.removeItem('userData');
    setUser(null);
  };

  const hasPermission = (permission) => {
    if (!user) return false;
    if (user.type === 'system_admin') return true; // System admin has all permissions
    return user.permissions?.includes(permission) || false;
  };

  const canAccessRoute = (route) => {
    if (!user) return route === '/' || route === '/login' || route === '/signup';
    
    switch (user.type) {
      case 'end_user':
        return ['/', '/dashboard', '/analytics', '/audit'].includes(route);
      case 'institution_admin':
        return ['/', '/dashboard', '/analytics', '/audit', '/institution'].includes(route);
      case 'system_admin':
        return true; // System admin can access all routes
      default:
        return false;
    }
  };

  const value = {
    user,
    loading,
    login,
    demoLogin,
    logout,
    hasPermission,
    canAccessRoute,
    isAuthenticated: !!user,
    userType: user?.type || null
  };

  return (
    <AuthContext.Provider value={value}>
      {children}
    </AuthContext.Provider>
  );
};