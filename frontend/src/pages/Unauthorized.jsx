import React from 'react';
import {
  Box,
  Typography,
  Button,
  Card,
  CardContent,
} from '@mui/material';
import {
  Block as BlockIcon,
  Home as HomeIcon,
} from '@mui/icons-material';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';

const Unauthorized = () => {
  const navigate = useNavigate();
  const { user, userType } = useAuth();

  const handleGoHome = () => {
    switch (userType) {
      case 'end_user':
        navigate('/dashboard');
        break;
      case 'institution_admin':
      case 'system_admin':
        navigate('/admin');
        break;
      default:
        navigate('/');
    }
  };

  return (
    <Box
      sx={{
        minHeight: '100vh',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        background: (theme) =>
          theme.palette.mode === 'dark'
            ? 'linear-gradient(180deg, #0f172a 0%, #1e293b 100%)'
            : 'linear-gradient(180deg, #faf8f3 0%, #ffffff 100%)',
        p: 2,
      }}
    >
      <Card
        sx={{
          maxWidth: 480,
          width: '100%',
          borderRadius: 4,
          textAlign: 'center',
        }}
      >
        <CardContent sx={{ p: 4 }}>
          <Box
            sx={{
              width: 80,
              height: 80,
              borderRadius: '50%',
              backgroundColor: '#dc2626',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              mx: 'auto',
              mb: 3,
            }}
          >
            <BlockIcon sx={{ color: 'white', fontSize: 40 }} />
          </Box>
          
          <Typography variant="h4" sx={{ fontWeight: 700, mb: 2 }}>
            Access Denied
          </Typography>
          
          <Typography variant="body1" color="text.secondary" sx={{ mb: 3 }}>
            You don't have permission to access this page. 
            {user && (
              <>
                <br />
                You are logged in as: <strong>{userType?.replace('_', ' ')}</strong>
              </>
            )}
          </Typography>

          <Box sx={{ display: 'flex', gap: 2, justifyContent: 'center' }}>
            <Button
              variant="contained"
              startIcon={<HomeIcon />}
              onClick={handleGoHome}
              sx={{
                background: 'linear-gradient(135deg, #2a9d8f 0%, #264653 100%)',
                '&:hover': {
                  background: 'linear-gradient(135deg, #238b82 0%, #1d4e4a 100%)',
                },
              }}
            >
              Go to Dashboard
            </Button>
            <Button
              variant="outlined"
              onClick={() => navigate('/login')}
            >
              Login as Different User
            </Button>
          </Box>
        </CardContent>
      </Card>
    </Box>
  );
};

export default Unauthorized;