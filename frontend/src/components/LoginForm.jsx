import React, { useState } from 'react';
import {
  TextField,
  Button,
  Box,
  Typography,
  Alert,
  Card,
  CardContent,
  InputAdornment,
  Tabs,
  Tab,
  Divider,
  CircularProgress,
} from '@mui/material';
import {
  Email as EmailIcon,
  Lock as LockIcon,
  Person as PersonIcon,
  Business as BusinessIcon,
  AdminPanelSettings as AdminIcon,
} from '@mui/icons-material';
import { motion } from 'framer-motion';
import { useAuth } from '../contexts/AuthContext';
import { useNavigate } from 'react-router-dom';

function LoginForm({ onLogin }) {
  const [userType, setUserType] = useState(0); // 0: End User, 1: Institution, 2: System Admin
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const { login, demoLogin } = useAuth();
  const navigate = useNavigate();

  const userTypes = [
    { label: 'Student/Patient', icon: PersonIcon, type: 'end_user' },
    { label: 'Institution', icon: BusinessIcon, type: 'institution_admin' },
    { label: 'System Admin', icon: AdminIcon, type: 'system_admin' },
  ];

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setLoading(true);

    try {
      const result = await login({ email, password }, userTypes[userType].type);
      
      if (result.success) {
        // Redirect based on user type
        switch (result.user.type) {
          case 'end_user':
            navigate('/dashboard');
            break;
          case 'institution_admin':
            navigate('/admin');
            break;
          case 'system_admin':
            navigate('/admin');
            break;
          default:
            navigate('/dashboard');
        }
        if (onLogin) onLogin();
      } else {
        setError(result.error || 'Login failed');
      }
    } catch (err) {
      setError('Login failed. Please try again.');
    } finally {
      setLoading(false);
    }
  };

  const handleDemoLogin = (demoType) => {
    const demoCredentials = {
      // added a simple demo credential matching the screenshot (customer1)
      end_user: { email: 'customer1', password: 'password123' },
      institution_admin: { email: 'admin@apollo.com', password: 'demo123' },
      system_admin: { email: 'admin@depa.gov.in', password: 'demo123' },
    };

    setEmail(demoCredentials[demoType].email);
    setPassword(demoCredentials[demoType].password);

    // Auto-login with demo credentials and handle errors / loading
    (async () => {
      setError('');
      setLoading(true);
      try {
        // Use demoLogin to bypass the backend and always succeed locally
        const result = await demoLogin(userTypes.find((t) => t.type === demoType).type, {
          email: demoCredentials[demoType].email
        });
        if (result.success) {
          switch (demoType) {
            case 'end_user':
              navigate('/dashboard');
              break;
            case 'institution_admin':
            case 'system_admin':
              navigate('/admin');
              break;
            default:
              navigate('/dashboard');
          }
          if (onLogin) onLogin();
        } else {
          setError(result.error || 'Demo login failed');
        }
      } catch (err) {
        setError('Demo login failed. Please try again.');
      } finally {
        setLoading(false);
      }
    })();
  };

  return (
    <Card
      sx={{
        maxWidth: 480,
        mx: 'auto',
        background: (theme) =>
          theme.palette.mode === 'dark'
            ? 'rgba(30, 41, 59, 0.95)'
            : 'rgba(255, 255, 255, 0.95)',
        backdropFilter: 'blur(20px)',
        boxShadow: (theme) =>
          theme.palette.mode === 'dark'
            ? '0px 20px 25px -5px rgba(0, 0, 0, 0.5), 0px 10px 10px -5px rgba(0, 0, 0, 0.3)'
            : '0px 20px 25px -5px rgba(0, 0, 0, 0.1), 0px 10px 10px -5px rgba(0, 0, 0, 0.04)',
        borderRadius: 4,
        border: (theme) =>
          theme.palette.mode === 'dark'
            ? '1px solid rgba(255, 255, 255, 0.1)'
            : '1px solid rgba(255, 255, 255, 0.3)',
      }}
    >
      <CardContent sx={{ p: 4 }}>
        <Box sx={{ textAlign: 'center', mb: 4 }}>
          <Typography
            variant="h4"
            sx={{
              fontWeight: 700,
              mb: 1,
              background: 'linear-gradient(135deg, #2a9d8f 0%, #264653 100%)',
              WebkitBackgroundClip: 'text',
              WebkitTextFillColor: 'transparent',
              backgroundClip: 'text',
            }}
          >
            Welcome Back
          </Typography>
          <Typography variant="body2" color="text.secondary">
            Sign in to continue to DEPA Consent Manager
          </Typography>
        </Box>

        <Tabs
          value={userType}
          onChange={(e, newValue) => setUserType(newValue)}
          sx={{ mb: 3 }}
          variant="fullWidth"
        >
          {userTypes.map((type, index) => {
            const Icon = type.icon;
            return (
              <Tab
                key={index}
                icon={<Icon sx={{ fontSize: 20 }} />}
                label={type.label}
                sx={{
                  textTransform: 'none',
                  fontWeight: 600,
                  fontSize: '0.875rem',
                }}
              />
            );
          })}
        </Tabs>

        {error && (
          <Alert
            severity="error"
            sx={{
              mb: 3,
              borderRadius: 2,
              '& .MuiAlert-icon': {
                alignItems: 'center',
              },
            }}
          >
            {error}
          </Alert>
        )}

        <Box component="form" onSubmit={handleSubmit}>
          <TextField
            label="Email"
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            fullWidth
            margin="normal"
            required
            sx={{ mb: 2 }}
            InputProps={{
              startAdornment: (
                <InputAdornment position="start">
                  <EmailIcon sx={{ color: 'text.secondary' }} />
                </InputAdornment>
              ),
            }}
          />
          <TextField
            label="Password"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            fullWidth
            margin="normal"
            required
            sx={{ mb: 3 }}
            InputProps={{
              startAdornment: (
                <InputAdornment position="start">
                  <LockIcon sx={{ color: 'text.secondary' }} />
                </InputAdornment>
              ),
            }}
          />
          <motion.div whileHover={{ scale: 1.02 }} whileTap={{ scale: 0.98 }}>
            <Button
              type="submit"
              variant="contained"
              fullWidth
              disabled={loading}
              sx={{
                py: 1.5,
                fontSize: '1rem',
                fontWeight: 600,
                background: 'linear-gradient(135deg, #2a9d8f 0%, #264653 100%)',
                '&:hover': {
                  background: 'linear-gradient(135deg, #238b82 0%, #1d4e4a 100%)',
                },
                '&:disabled': {
                  background: 'rgba(42, 157, 143, 0.5)',
                },
              }}
            >
              {loading ? <CircularProgress size={24} color="inherit" /> : 'Sign In'}
            </Button>
          </motion.div>
        </Box>

        <Divider sx={{ my: 3 }}>
          <Typography variant="caption" color="text.secondary">
            Demo Access
          </Typography>
        </Divider>

        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
          <Button
            variant="outlined"
            size="small"
            onClick={() => handleDemoLogin('end_user')}
            startIcon={<PersonIcon />}
            sx={{ textTransform: 'none' }}
          >
            Demo as Student/Patient
          </Button>
          <Button
            variant="outlined"
            size="small"
            onClick={() => handleDemoLogin('institution_admin')}
            startIcon={<BusinessIcon />}
            sx={{ textTransform: 'none' }}
          >
            Demo as Institution Admin
          </Button>
          <Button
            variant="outlined"
            size="small"
            onClick={() => handleDemoLogin('system_admin')}
            startIcon={<AdminIcon />}
            sx={{ textTransform: 'none' }}
          >
            Demo as System Admin
          </Button>
        </Box>
      </CardContent>
    </Card>
  );
}

export default LoginForm;
