import React from 'react';
import { Container, Typography, Box, Button, Grid, Card, CardContent, IconButton, Tooltip } from '@mui/material';
import { useNavigate } from 'react-router-dom';
import {
  Security as SecurityIcon,
  VerifiedUser as VerifiedIcon,
  Analytics as AnalyticsIcon,
  Speed as SpeedIcon,
  Dashboard as DashboardIcon,
  AdminPanelSettings as AdminIcon,
  Person as PersonIcon,
  LightMode as LightModeIcon,
  DarkMode as DarkModeIcon,
  Logout as LogoutIcon,
} from '@mui/icons-material';
import { motion } from 'framer-motion';
import { useAuth } from '../contexts/AuthContext';
import { useTheme } from '../contexts/ThemeContext';

const features = [
  {
    icon: SecurityIcon,
    title: 'Secure & Encrypted',
    description: 'Bank-level encryption ensures your data remains protected at all times.',
  },
  {
    icon: VerifiedIcon,
    title: 'Granular Control',
    description: 'Fine-grained consent management with purpose-based data sharing.',
  },
  {
    icon: AnalyticsIcon,
    title: 'Real-time Analytics',
    description: 'Track and monitor consent usage with comprehensive analytics dashboard.',
  },
  {
    icon: SpeedIcon,
    title: 'Lightning Fast',
    description: 'Optimized performance for instant consent processing and verification.',
  },
];

function Home() {
  const navigate = useNavigate();
  const { isAuthenticated, user, logout } = useAuth();
  const { mode, toggleColorMode } = useTheme();

  const handleLogout = () => {
    logout();
    navigate("/");
  };

  // Show personalized home for authenticated users
  if (isAuthenticated) {
    return (
      <Box>
        {/* Theme Toggle and Sign Out for authenticated users */}
        <Box sx={{ position: 'fixed', top: 20, right: 20, zIndex: 1300, display: 'flex', gap: 1 }}>
          <Tooltip title={mode === 'dark' ? 'Switch to Light Mode' : 'Switch to Dark Mode'}>
            <IconButton
              onClick={toggleColorMode}
              sx={{
                backgroundColor: 'rgba(255, 255, 255, 0.1)',
                backdropFilter: 'blur(10px)',
                color: 'white',
                border: '1px solid rgba(255, 255, 255, 0.2)',
                '&:hover': {
                  backgroundColor: 'rgba(255, 255, 255, 0.2)',
                },
              }}
            >
              {mode === 'dark' ? <LightModeIcon /> : <DarkModeIcon />}
            </IconButton>
          </Tooltip>
          <Tooltip title="Sign Out">
            <IconButton
              onClick={handleLogout}
              sx={{
                backgroundColor: 'rgba(139, 21, 56, 0.8)',
                backdropFilter: 'blur(10px)',
                color: 'white',
                border: '1px solid rgba(139, 21, 56, 0.3)',
                '&:hover': {
                  backgroundColor: 'rgba(139, 21, 56, 1)',
                },
              }}
            >
              <LogoutIcon />
            </IconButton>
          </Tooltip>
        </Box>

        <Box
          sx={{
            background: 'linear-gradient(135deg, #264653 0%, #2a9d8f 100%)',
            borderRadius: 4,
            p: 6,
            mb: 6,
            color: 'white',
            position: 'relative',
            overflow: 'hidden',
          }}
        >
          <Container maxWidth="lg">
            <motion.div
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.6 }}
            >
              <Box sx={{ textAlign: 'center', mb: 3 }}>
                <Typography sx={{ fontSize: '0.875rem', opacity: 0.9, mb: 1, letterSpacing: '0.1em' }}>
                  WELCOME BACK
                </Typography>
                <Typography
                  variant="h1"
                  sx={{
                    fontSize: { xs: '2rem', md: '2.5rem' },
                    fontWeight: 700,
                    mb: 2,
                    textAlign: 'center',
                  }}
                >
                  Hello, {user?.name || 'User'}!
                </Typography>
                <Box sx={{ width: 96, height: 4, background: '#d4af37', mx: 'auto', mb: 3, borderRadius: 2 }} />
              </Box>
              <Typography
                variant="h6"
                sx={{
                  textAlign: 'center',
                  opacity: 0.95,
                  mb: 4,
                  maxWidth: '600px',
                  mx: 'auto',
                  fontWeight: 400,
                }}
              >
                You're logged in as {user?.type?.replace('_', ' ').replace(/\b\w/g, l => l.toUpperCase())}. 
                Access your personalized dashboard and manage your consent preferences.
              </Typography>
              <Box sx={{ display: 'flex', justifyContent: 'center', gap: 2, flexWrap: 'wrap' }}>
                <Button
                  variant="contained"
                  size="large"
                  onClick={() => navigate('/dashboard')}
                  startIcon={<DashboardIcon />}
                  sx={{
                    background: 'rgba(255, 255, 255, 0.2)',
                    backdropFilter: 'blur(10px)',
                    color: 'white',
                    px: 4,
                    py: 1.5,
                    fontSize: '1rem',
                    fontWeight: 600,
                    border: '1px solid rgba(255, 255, 255, 0.3)',
                    '&:hover': {
                      background: 'rgba(255, 255, 255, 0.3)',
                      transform: 'scale(1.05)',
                    },
                    transition: 'all 0.2s ease',
                  }}
                >
                  My Dashboard
                </Button>
                {user?.type === 'system_admin' && (
                  <Button
                    variant="outlined"
                    size="large"
                    onClick={() => navigate('/admin')}
                    startIcon={<AdminIcon />}
                    sx={{
                      borderColor: 'rgba(255, 255, 255, 0.5)',
                      color: 'white',
                      px: 4,
                      py: 1.5,
                      fontSize: '1rem',
                      fontWeight: 600,
                      '&:hover': {
                        borderColor: 'white',
                        background: 'rgba(255, 255, 255, 0.1)',
                        transform: 'scale(1.05)',
                      },
                      transition: 'all 0.2s ease',
                    }}
                  >
                    Admin Panel
                  </Button>
                )}
                <Button
                  variant="outlined"
                  size="large"
                  onClick={() => navigate('/analytics')}
                  startIcon={<AnalyticsIcon />}
                  sx={{
                    borderColor: 'rgba(255, 255, 255, 0.5)',
                    color: 'white',
                    px: 4,
                    py: 1.5,
                    fontSize: '1rem',
                    fontWeight: 600,
                    '&:hover': {
                      borderColor: 'white',
                      background: 'rgba(255, 255, 255, 0.1)',
                      transform: 'scale(1.05)',
                    },
                    transition: 'all 0.2s ease',
                  }}
                >
                  Analytics
                </Button>
              </Box>
            </motion.div>
          </Container>
        </Box>

        <Container maxWidth="lg">
          <Typography
            variant="h4"
            sx={{
              textAlign: 'center',
              mb: 1,
              fontWeight: 600,
              color: 'text.primary',
            }}
          >
            Quick Access
          </Typography>
          <Typography
            variant="body1"
            sx={{
              textAlign: 'center',
              mb: 5,
              color: 'text.secondary',
              maxWidth: '600px',
              mx: 'auto',
            }}
          >
            Navigate to your most used features and manage your consent preferences efficiently.
          </Typography>

          <Grid container spacing={3} sx={{ maxWidth: '800px', mx: 'auto' }}>
            <Grid item xs={12} sm={6} md={4}>
              <motion.div whileHover={{ y: -8 }}>
                <Card
                  onClick={() => navigate('/dashboard')}
                  sx={{
                    height: '100%',
                    textAlign: 'center',
                    p: 3,
                    cursor: 'pointer',
                    background: (theme) =>
                      theme.palette.mode === 'dark'
                        ? 'linear-gradient(135deg, #1e293b 0%, #0f172a 100%)'
                        : '#ffffff',
                    border: (theme) =>
                      theme.palette.mode === 'dark'
                        ? '1px solid rgba(255, 255, 255, 0.1)'
                        : '1px solid rgba(38, 70, 83, 0.1)',
                    borderRadius: 3,
                    transition: 'all 0.3s ease',
                    '&:hover': {
                      boxShadow: (theme) =>
                        theme.palette.mode === 'dark'
                          ? '0 8px 24px rgba(0, 0, 0, 0.3)'
                          : '0 8px 24px rgba(38, 70, 83, 0.12)',
                      borderColor: (theme) =>
                        theme.palette.mode === 'dark'
                          ? 'rgba(255, 255, 255, 0.2)'
                          : 'rgba(38, 70, 83, 0.2)',
                    }
                  }}
                >
                  <CardContent>
                    <Box
                      sx={{
                        width: 64,
                        height: 64,
                        borderRadius: 3,
                        background: 'linear-gradient(135deg, #264653 0%, #2a9d8f 100%)',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        mx: 'auto',
                        mb: 2,
                      }}
                    >
                      <DashboardIcon sx={{ fontSize: 32, color: 'white' }} />
                    </Box>
                    <Typography variant="h6" sx={{ fontWeight: 600, mb: 1, color: 'text.primary' }}>
                      Dashboard
                    </Typography>
                    <Typography variant="body2" sx={{ color: 'text.secondary' }}>
                      View and manage your consent records
                    </Typography>
                  </CardContent>
                </Card>
              </motion.div>
            </Grid>
            
            <Grid item xs={12} sm={6} md={4}>
              <motion.div whileHover={{ y: -8 }}>
                <Card
                  onClick={() => navigate('/analytics')}
                  sx={{
                    height: '100%',
                    textAlign: 'center',
                    p: 3,
                    cursor: 'pointer',
                    background: (theme) =>
                      theme.palette.mode === 'dark'
                        ? 'linear-gradient(135deg, #1e293b 0%, #0f172a 100%)'
                        : '#ffffff',
                    border: (theme) =>
                      theme.palette.mode === 'dark'
                        ? '1px solid rgba(255, 255, 255, 0.1)'
                        : '1px solid rgba(38, 70, 83, 0.1)',
                    borderRadius: 3,
                    transition: 'all 0.3s ease',
                    '&:hover': {
                      boxShadow: (theme) =>
                        theme.palette.mode === 'dark'
                          ? '0 8px 24px rgba(0, 0, 0, 0.3)'
                          : '0 8px 24px rgba(38, 70, 83, 0.12)',
                      borderColor: (theme) =>
                        theme.palette.mode === 'dark'
                          ? 'rgba(255, 255, 255, 0.2)'
                          : 'rgba(38, 70, 83, 0.2)',
                    }
                  }}
                >
                  <CardContent>
                    <Box
                      sx={{
                        width: 64,
                        height: 64,
                        borderRadius: 3,
                        background: 'linear-gradient(135deg, #d4af37 0%, #f4a261 100%)',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        mx: 'auto',
                        mb: 2,
                      }}
                    >
                      <AnalyticsIcon sx={{ fontSize: 32, color: 'white' }} />
                    </Box>
                    <Typography variant="h6" sx={{ fontWeight: 600, mb: 1, color: 'text.primary' }}>
                      Analytics
                    </Typography>
                    <Typography variant="body2" sx={{ color: 'text.secondary' }}>
                      Track consent usage and patterns
                    </Typography>
                  </CardContent>
                </Card>
              </motion.div>
            </Grid>

            {user?.type === 'system_admin' && (
              <Grid item xs={12} sm={6} md={4}>
                <motion.div whileHover={{ y: -8 }}>
                  <Card
                    onClick={() => navigate('/admin')}
                    sx={{
                      height: '100%',
                      textAlign: 'center',
                      p: 3,
                      cursor: 'pointer',
                      background: (theme) =>
                        theme.palette.mode === 'dark'
                          ? 'linear-gradient(135deg, #1e293b 0%, #0f172a 100%)'
                          : '#ffffff',
                      border: (theme) =>
                        theme.palette.mode === 'dark'
                          ? '1px solid rgba(255, 255, 255, 0.1)'
                          : '1px solid rgba(38, 70, 83, 0.1)',
                      borderRadius: 3,
                      transition: 'all 0.3s ease',
                      '&:hover': {
                        boxShadow: (theme) =>
                          theme.palette.mode === 'dark'
                            ? '0 8px 24px rgba(0, 0, 0, 0.3)'
                            : '0 8px 24px rgba(38, 70, 83, 0.12)',
                        borderColor: (theme) =>
                          theme.palette.mode === 'dark'
                            ? 'rgba(255, 255, 255, 0.2)'
                            : 'rgba(38, 70, 83, 0.2)',
                      }
                    }}
                  >
                    <CardContent>
                      <Box
                        sx={{
                          width: 64,
                          height: 64,
                          borderRadius: 3,
                          background: 'linear-gradient(135deg, #8b1538 0%, #dc2626 100%)',
                          display: 'flex',
                          alignItems: 'center',
                          justifyContent: 'center',
                          mx: 'auto',
                          mb: 2,
                        }}
                      >
                        <AdminIcon sx={{ fontSize: 32, color: 'white' }} />
                      </Box>
                      <Typography variant="h6" sx={{ fontWeight: 600, mb: 1, color: 'text.primary' }}>
                        Admin Panel
                      </Typography>
                      <Typography variant="body2" sx={{ color: 'text.secondary' }}>
                        Manage system and organizations
                      </Typography>
                    </CardContent>
                  </Card>
                </motion.div>
              </Grid>
            )}

            {user?.type === 'institution_admin' && (
              <Grid item xs={12} sm={6} md={4}>
                <motion.div whileHover={{ y: -8 }}>
                  <Card
                    onClick={() => navigate('/institution')}
                    sx={{
                      height: '100%',
                      textAlign: 'center',
                      p: 3,
                      cursor: 'pointer',
                      background: (theme) =>
                        theme.palette.mode === 'dark'
                          ? 'linear-gradient(135deg, #1e293b 0%, #0f172a 100%)'
                          : '#ffffff',
                      border: (theme) =>
                        theme.palette.mode === 'dark'
                          ? '1px solid rgba(255, 255, 255, 0.1)'
                          : '1px solid rgba(38, 70, 83, 0.1)',
                      borderRadius: 3,
                      transition: 'all 0.3s ease',
                      '&:hover': {
                        boxShadow: (theme) =>
                          theme.palette.mode === 'dark'
                            ? '0 8px 24px rgba(0, 0, 0, 0.3)'
                            : '0 8px 24px rgba(38, 70, 83, 0.12)',
                        borderColor: (theme) =>
                          theme.palette.mode === 'dark'
                            ? 'rgba(255, 255, 255, 0.2)'
                            : 'rgba(38, 70, 83, 0.2)',
                      }
                    }}
                  >
                    <CardContent>
                      <Box
                        sx={{
                          width: 64,
                          height: 64,
                          borderRadius: 3,
                          background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
                          display: 'flex',
                          alignItems: 'center',
                          justifyContent: 'center',
                          mx: 'auto',
                          mb: 2,
                        }}
                      >
                        <PersonIcon sx={{ fontSize: 32, color: 'white' }} />
                      </Box>
                      <Typography variant="h6" sx={{ fontWeight: 600, mb: 1, color: 'text.primary' }}>
                        Institution Management
                      </Typography>
                      <Typography variant="body2" sx={{ color: 'text.secondary' }}>
                        Manage users and consents
                      </Typography>
                    </CardContent>
                  </Card>
                </motion.div>
              </Grid>
            )}
          </Grid>
        </Container>
      </Box>
    );
  }

  // Show landing page for unauthenticated users
  return (
    <Box>
      {/* Theme Toggle for unauthenticated users */}
      <Box sx={{ position: 'fixed', top: 20, right: 20, zIndex: 1300 }}>
        <Tooltip title={mode === 'dark' ? 'Switch to Light Mode' : 'Switch to Dark Mode'}>
          <IconButton
            onClick={toggleColorMode}
            sx={{
              backgroundColor: (theme) =>
                theme.palette.mode === 'dark'
                  ? 'rgba(255, 255, 255, 0.1)'
                  : 'rgba(0, 0, 0, 0.1)',
              backdropFilter: 'blur(10px)',
              color: (theme) =>
                theme.palette.mode === 'dark' ? 'white' : 'black',
              border: (theme) =>
                theme.palette.mode === 'dark'
                  ? '1px solid rgba(255, 255, 255, 0.2)'
                  : '1px solid rgba(0, 0, 0, 0.2)',
              '&:hover': {
                backgroundColor: (theme) =>
                  theme.palette.mode === 'dark'
                    ? 'rgba(255, 255, 255, 0.2)'
                    : 'rgba(0, 0, 0, 0.2)',
              },
            }}
          >
            {mode === 'dark' ? <LightModeIcon /> : <DarkModeIcon />}
          </IconButton>
        </Tooltip>
      </Box>

      <Box
        sx={{
          background: 'linear-gradient(135deg, #264653 0%, #2a9d8f 100%)',
          borderRadius: 4,
          p: 6,
          mb: 6,
          color: 'white',
          position: 'relative',
          overflow: 'hidden',
          '&::before': {
            content: '""',
            position: 'absolute',
            top: 0,
            left: 0,
            right: 0,
            bottom: 0,
            background: 'radial-gradient(circle at 20% 50%, rgba(255,255,255,0.1) 0%, transparent 50%)',
          },
        }}
      >
        <Container maxWidth="lg">
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.6 }}
          >
            <Box sx={{ textAlign: 'center', mb: 3 }}>
              <Typography sx={{ fontSize: '0.875rem', opacity: 0.9, mb: 1, letterSpacing: '0.1em' }}>
                LEGAL COMPLIANCE PLATFORM
              </Typography>
              <Typography
                variant="h1"
                sx={{
                  fontSize: { xs: '2.5rem', md: '3.5rem' },
                  fontWeight: 700,
                  mb: 2,
                  textAlign: 'center',
                }}
              >
                DEPA Consent Manager
              </Typography>
              <Box sx={{ width: 96, height: 4, background: '#d4af37', mx: 'auto', mb: 3, borderRadius: 2 }} />
            </Box>
            <Typography
              variant="h5"
              sx={{
                textAlign: 'center',
                opacity: 0.95,
                mb: 4,
                maxWidth: '700px',
                mx: 'auto',
                fontWeight: 400,
              }}
            >
              Secure, granular, and purpose-based data sharing consent for
              institutions and users. Built for <em>HIPAA</em>, <em>FERPA</em>, and <em>DEPA</em> compliance.
            </Typography>
            <Box sx={{ display: 'flex', justifyContent: 'center', gap: 2, flexWrap: 'wrap' }}>
              <Button
                variant="contained"
                size="large"
                onClick={() => navigate('/login')}
                sx={{
                  background: 'rgba(255, 255, 255, 0.2)',
                  backdropFilter: 'blur(10px)',
                  color: 'white',
                  px: 4,
                  py: 1.5,
                  fontSize: '1rem',
                  fontWeight: 600,
                  border: '1px solid rgba(255, 255, 255, 0.3)',
                  '&:hover': {
                    background: 'rgba(255, 255, 255, 0.3)',
                    transform: 'scale(1.05)',
                  },
                  transition: 'all 0.2s ease',
                }}
              >
                Get Started
              </Button>
              <Button
                variant="outlined"
                size="large"
                onClick={() => navigate('/signup')}
                sx={{
                  borderColor: 'rgba(255, 255, 255, 0.5)',
                  color: 'white',
                  px: 4,
                  py: 1.5,
                  fontSize: '1rem',
                  fontWeight: 600,
                  '&:hover': {
                    borderColor: 'white',
                    background: 'rgba(255, 255, 255, 0.1)',
                    transform: 'scale(1.05)',
                  },
                  transition: 'all 0.2s ease',
                }}
              >
                Register Institution
              </Button>
            </Box>
          </motion.div>
        </Container>
      </Box>

      <Container maxWidth="lg">
        <Typography
          variant="h4"
          sx={{
            textAlign: 'center',
            mb: 1,
            fontWeight: 600,
            color: 'text.primary',
          }}
        >
          Why Choose Our Platform?
        </Typography>
        <Typography
          variant="body1"
          sx={{
            textAlign: 'center',
            mb: 5,
            color: 'text.secondary',
            maxWidth: '600px',
            mx: 'auto',
          }}
        >
          Experience the next generation of consent management with cutting-edge
          features designed for modern legal compliance.
        </Typography>

        <Grid container spacing={3}>
          {features.map((feature, index) => {
            const Icon = feature.icon;
            return (
              <Grid item xs={12} sm={6} md={3} key={index}>
                <motion.div
                  initial={{ opacity: 0, y: 20 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ duration: 0.5, delay: index * 0.1 }}
                  whileHover={{ y: -8 }}
                >
                  <Card
                    sx={{
                      height: '100%',
                      textAlign: 'center',
                      p: 3,
                      background: (theme) =>
                        theme.palette.mode === 'dark'
                          ? 'linear-gradient(135deg, #1e293b 0%, #0f172a 100%)'
                          : '#ffffff',
                      border: (theme) =>
                        theme.palette.mode === 'dark'
                          ? '1px solid rgba(255, 255, 255, 0.1)'
                          : '1px solid rgba(38, 70, 83, 0.1)',
                      borderRadius: 3,
                      transition: 'all 0.3s ease',
                      '&:hover': {
                        boxShadow: (theme) =>
                          theme.palette.mode === 'dark'
                            ? '0 8px 24px rgba(0, 0, 0, 0.3)'
                            : '0 8px 24px rgba(38, 70, 83, 0.12)',
                        borderColor: (theme) =>
                          theme.palette.mode === 'dark'
                            ? 'rgba(255, 255, 255, 0.2)'
                            : 'rgba(38, 70, 83, 0.2)',
                      }
                    }}
                  >
                    <CardContent>
                      <Box
                        sx={{
                          width: 64,
                          height: 64,
                          borderRadius: 3,
                          background: index % 2 === 0 
                            ? 'linear-gradient(135deg, #264653 0%, #2a9d8f 100%)'
                            : 'linear-gradient(135deg, #d4af37 0%, #f4a261 100%)',
                          display: 'flex',
                          alignItems: 'center',
                          justifyContent: 'center',
                          mx: 'auto',
                          mb: 2,
                        }}
                      >
                        <Icon sx={{ fontSize: 32, color: 'white' }} />
                      </Box>
                      <Typography variant="h6" sx={{ fontWeight: 600, mb: 1, color: 'text.primary' }}>
                        {feature.title}
                      </Typography>
                      <Typography variant="body2" sx={{ color: 'text.secondary' }}>
                        {feature.description}
                      </Typography>
                    </CardContent>
                  </Card>
                </motion.div>
              </Grid>
            );
          })}
        </Grid>
      </Container>
    </Box>
  );
}

export default Home;
