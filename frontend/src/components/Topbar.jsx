import React from "react";
import { useNavigate } from "react-router-dom";
import {
  AppBar,
  Toolbar,
  Typography,
  Box,
  Button,
  Avatar,
  IconButton,
  Tooltip,
} from "@mui/material";
import {
  Logout as LogoutIcon,
  AccountCircle as AccountIcon,
  LightMode as LightModeIcon,
  DarkMode as DarkModeIcon,
  Home as HomeIcon,
} from "@mui/icons-material";
import { useTheme } from "../contexts/ThemeContext";
import { useAuth } from "../contexts/AuthContext";
import NotificationCenter from "./NotificationCenter";

export default function Topbar() {
  const navigate = useNavigate();
  const { mode, toggleColorMode } = useTheme();
  const { user, logout, isAuthenticated } = useAuth();

  const handleLogout = () => {
    logout();
    navigate("/");
  };

  return (
    <AppBar
      position="fixed"
      elevation={0}
      sx={{
        background: (theme) =>
          theme.palette.mode === 'dark'
            ? "rgba(15, 23, 42, 0.95)"
            : "rgba(250, 248, 243, 0.95)",
        backdropFilter: "blur(20px)",
        borderBottom: (theme) =>
          theme.palette.mode === 'dark'
            ? "1px solid rgba(255, 255, 255, 0.1)"
            : "1px solid rgba(0, 0, 0, 0.08)",
        zIndex: 1200,
      }}
    >
      <Toolbar
        sx={{
          display: "flex",
          justifyContent: "space-between",
          px: 3,
          minHeight: "64px !important",
        }}
      >
        <Box 
          sx={{ display: "flex", alignItems: "center", gap: 2, cursor: "pointer" }}
          onClick={() => navigate(isAuthenticated ? "/dashboard" : "/")}
        >
          <Box
            sx={{
              width: 32,
              height: 32,
              borderRadius: 2,
              background: "linear-gradient(135deg, #264653 0%, #2a9d8f 100%)",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <Typography sx={{ color: "white", fontSize: "0.75rem", fontWeight: 700 }}>
              D
            </Typography>
          </Box>
          <Box>
            <Typography
              variant="h6"
              sx={{
                fontWeight: 700,
                color: 'text.primary',
                fontSize: "1.125rem",
                lineHeight: 1,
              }}
            >
              DEPA Consent Manager
            </Typography>
            <Typography
              sx={{
                fontSize: "0.75rem",
                color: 'text.secondary',
                opacity: 0.8,
                lineHeight: 1,
              }}
            >
              Legal Compliance Platform
            </Typography>
          </Box>
        </Box>

        <Box sx={{ display: "flex", alignItems: "center", gap: 1 }}>
          <Tooltip title={mode === 'dark' ? 'Switch to Light Mode' : 'Switch to Dark Mode'}>
            <IconButton
              onClick={toggleColorMode}
              sx={{
                color: 'text.secondary',
                "&:hover": {
                  backgroundColor: (theme) =>
                    theme.palette.mode === 'dark'
                      ? "rgba(42, 157, 143, 0.1)"
                      : "rgba(38, 70, 83, 0.1)",
                  color: (theme) =>
                    theme.palette.mode === 'dark' ? "#2a9d8f" : "#264653",
                },
              }}
            >
              {mode === 'dark' ? <LightModeIcon /> : <DarkModeIcon />}
            </IconButton>
          </Tooltip>
          
          {/* Notification Center */}
          {isAuthenticated && <NotificationCenter />}
          
          {isAuthenticated ? (
            <>
              <Box sx={{ display: "flex", alignItems: "center", gap: 1, mr: 1 }}>
                <Avatar
                  sx={{
                    width: 36,
                    height: 36,
                    background: "linear-gradient(135deg, #d4af37 0%, #f4a261 100%)",
                  }}
                >
                  <AccountIcon sx={{ fontSize: 20, color: "#1a1611" }} />
                </Avatar>
                <Box sx={{ display: { xs: "none", sm: "block" } }}>
                  <Typography variant="body2" sx={{ color: 'text.primary', fontWeight: 600 }}>
                    {user?.name || 'User'}
                  </Typography>
                  <Typography variant="caption" sx={{ color: 'text.secondary' }}>
                    {user?.type?.replace('_', ' ').replace(/\b\w/g, l => l.toUpperCase()) || 'User'}
                  </Typography>
                </Box>
              </Box>
              <Button
                variant="outlined"
                onClick={() => navigate("/")}
                startIcon={<HomeIcon />}
                sx={{
                  mr: 1,
                  color: (theme) =>
                    theme.palette.mode === 'dark' ? "#2a9d8f" : "#264653",
                  borderColor: (theme) =>
                    theme.palette.mode === 'dark' ? "#2a9d8f" : "#264653",
                  "&:hover": {
                    borderColor: (theme) =>
                      theme.palette.mode === 'dark' ? "#2a9d8f" : "#264653",
                    backgroundColor: (theme) =>
                      theme.palette.mode === 'dark' 
                        ? "rgba(42, 157, 143, 0.1)" 
                        : "rgba(38, 70, 83, 0.04)",
                  }
                }}
              >
                Home
              </Button>
              <Button
                variant="outlined"
                onClick={handleLogout}
                startIcon={<LogoutIcon />}
                sx={{
                  color: "#8b1538",
                  borderColor: "#8b1538",
                  "&:hover": {
                    borderColor: "#8b1538",
                    backgroundColor: "rgba(139, 21, 56, 0.1)",
                  },
                }}
              >
                Sign Out
              </Button>
            </>
          ) : (
            <>
              <Button
                variant="outlined"
                onClick={() => navigate("/signup")}
                sx={{ 
                  fontWeight: 600,
                  color: (theme) =>
                    theme.palette.mode === 'dark' ? "#2a9d8f" : "#264653",
                  borderColor: (theme) =>
                    theme.palette.mode === 'dark' ? "#2a9d8f" : "#264653",
                  "&:hover": {
                    borderColor: (theme) =>
                      theme.palette.mode === 'dark' ? "#2a9d8f" : "#264653",
                    backgroundColor: (theme) =>
                      theme.palette.mode === 'dark' 
                        ? "rgba(42, 157, 143, 0.1)" 
                        : "rgba(38, 70, 83, 0.04)",
                  }
                }}
              >
                Register
              </Button>
              <Button
                variant="contained"
                onClick={() => navigate("/login")}
                sx={{
                  background: "linear-gradient(135deg, #264653 0%, #2a9d8f 100%)",
                  "&:hover": {
                    background: "linear-gradient(135deg, #1d3557 0%, #264653 100%)",
                  },
                }}
              >
                Login
              </Button>
            </>
          )}
        </Box>
      </Toolbar>
    </AppBar>
  );
}
