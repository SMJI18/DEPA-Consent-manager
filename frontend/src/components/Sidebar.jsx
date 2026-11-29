import React from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { useAuth } from "../contexts/AuthContext";
import {
  Box,
  List,
  ListItemButton,
  ListItemIcon,
  ListItemText,
  Divider,
  Typography,
} from "@mui/material";
import {
  Home as HomeIcon,
  Dashboard as DashboardIcon,
  AdminPanelSettings as AdminIcon,
  Analytics as AnalyticsIcon,
  History as HistoryIcon,
  Business as BusinessIcon,
  People as PeopleIcon,
  Settings as SettingsIcon,
} from "@mui/icons-material";

export default function Sidebar() {
  const location = useLocation();
  const navigate = useNavigate();
  const { user, userType } = useAuth();

  // Define navigation items based on user type
  const getNavigationItems = () => {
    const baseItems = [
      { path: "/", label: "Home", icon: HomeIcon },
      { path: "/dashboard", label: "Dashboard", icon: DashboardIcon },
    ];

    switch (userType) {
      case 'end_user':
        return [
          ...baseItems,
          { path: "/analytics", label: "My Analytics", icon: AnalyticsIcon },
          { path: "/audit", label: "My Activity", icon: HistoryIcon },
        ];

      case 'institution_admin':
        return [
          ...baseItems,
          { path: "/institution", label: "Institution Management", icon: BusinessIcon },
          { path: "/analytics", label: "Institution Analytics", icon: AnalyticsIcon },
          { path: "/audit", label: "Institution Audit", icon: HistoryIcon },
        ];

      case 'system_admin':
        return [
          ...baseItems,
          { path: "/analytics", label: "System Analytics", icon: AnalyticsIcon },
          { path: "/admin", label: "System Admin", icon: AdminIcon },
          { path: "/audit", label: "System Audit", icon: HistoryIcon },
        ];

      default:
        return baseItems;
    }
  };

  const menuItems = getNavigationItems();

  if (!user) {
    return null; // Don't show sidebar if not authenticated
  }

  return (
    <Box
      sx={{
        width: 280,
        height: "100vh",
        pt: 10,
        background: (theme) =>
          theme.palette.mode === 'dark'
            ? 'linear-gradient(180deg, #1e293b 0%, #0f172a 100%)'
            : 'linear-gradient(180deg, #ffffff 0%, #f8fafc 100%)',
        borderRight: (theme) =>
          theme.palette.mode === 'dark'
            ? '1px solid rgba(255, 255, 255, 0.1)'
            : '1px solid rgba(0, 0, 0, 0.08)',
        position: "sticky",
        top: 0,
      }}
    >
      <Box sx={{ px: 2, mb: 2 }}>
        <Box
          sx={{
            background: "linear-gradient(135deg, #264653 0%, #2a9d8f 100%)",
            borderRadius: 2,
            p: 2,
            color: "white",
            textAlign: "center",
          }}
        >
          <Box sx={{ fontSize: "0.875rem", opacity: 0.9, mb: 0.5 }}>
            DEPA
          </Box>
          <Box sx={{ fontSize: "1.125rem", fontWeight: 700 }}>
            Consent Manager
          </Box>
          <Box sx={{ fontSize: "0.75rem", opacity: 0.8, mt: 0.5 }}>
            Legal Compliance Suite
          </Box>
        </Box>
      </Box>

      {/* User Info */}
      <Box sx={{ px: 2, mb: 2 }}>
        <Box
          sx={{
            p: 2,
            borderRadius: 2,
            backgroundColor: (theme) =>
              theme.palette.mode === 'dark'
                ? 'rgba(255, 255, 255, 0.05)'
                : 'rgba(0, 0, 0, 0.02)',
            border: '1px solid',
            borderColor: 'divider',
          }}
        >
          <Typography variant="body2" sx={{ fontWeight: 600, mb: 0.5 }}>
            {user.name || 'User'}
          </Typography>
          <Typography variant="caption" color="text.secondary" sx={{ textTransform: 'capitalize' }}>
            {userType?.replace('_', ' ') || 'User'}
          </Typography>
          {user.institution?.name && (
            <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mt: 0.5 }}>
              {user.institution.name}
            </Typography>
          )}
        </Box>
      </Box>

      <Divider sx={{ mx: 2, mb: 1 }} />
      <List sx={{ px: 2 }}>
        {menuItems.map((item) => {
          const Icon = item.icon;
          const isActive = location.pathname === item.path;
          return (
            <ListItemButton
              key={item.path}
              onClick={() => navigate(item.path)}
              sx={{
                mb: 0.5,
                borderRadius: 2,
                py: 1.5,
                px: 2,
                backgroundColor: isActive
                  ? (theme) =>
                      theme.palette.mode === 'dark'
                        ? "rgba(42, 157, 143, 0.2)"
                        : "rgba(38, 70, 83, 0.15)"
                  : "transparent",
                color: isActive 
                  ? (theme) =>
                      theme.palette.mode === 'dark' ? "#2a9d8f" : "#264653"
                  : "text.primary",
                borderLeft: isActive ? "4px solid" : "4px solid transparent",
                borderLeftColor: isActive 
                  ? (theme) =>
                      theme.palette.mode === 'dark' ? "#2a9d8f" : "#264653"
                  : "transparent",
                "&:hover": {
                  backgroundColor: isActive
                    ? (theme) =>
                        theme.palette.mode === 'dark'
                          ? "rgba(42, 157, 143, 0.25)"
                          : "rgba(38, 70, 83, 0.2)"
                    : (theme) =>
                        theme.palette.mode === 'dark'
                          ? "rgba(255, 255, 255, 0.05)"
                          : "rgba(0, 0, 0, 0.04)",
                  transform: "translateX(4px)",
                },
                transition: "all 0.2s ease",
                "& .MuiListItemIcon-root": {
                  color: isActive 
                    ? (theme) =>
                        theme.palette.mode === 'dark' ? "#2a9d8f" : "#264653"
                    : "text.secondary",
                  minWidth: 40,
                },
              }}
            >
              <ListItemIcon>
                <Icon />
              </ListItemIcon>
              <ListItemText
                primary={item.label}
                primaryTypographyProps={{
                  fontWeight: isActive ? 700 : 500,
                  fontSize: "0.9375rem",
                }}
              />
            </ListItemButton>
          );
        })}
      </List>
    </Box>
  );
}
