import React, { useEffect, useState } from 'react';
import {
  Snackbar,
  Alert,
  Badge,
  IconButton,
  Menu,
  MenuItem,
  Typography,
  Box,
  Chip,
  Divider,
  List,
  ListItem,
  ListItemText,
  ListItemIcon
} from '@mui/material';
import {
  Notifications as NotificationsIcon,
  CheckCircle as CheckIcon,
  Cancel as CancelIcon,
  Info as InfoIcon,
  Warning as WarningIcon
} from '@mui/icons-material';
import { formatDistanceToNow } from 'date-fns';
import useWebSocket from '../hooks/useWebSocket';
import toast from 'react-hot-toast';

const RealTimeNotifications = () => {
  const [notifications, setNotifications] = useState([]);
  const [anchorEl, setAnchorEl] = useState(null);
  const [unreadCount, setUnreadCount] = useState(0);
  const [snackbarOpen, setSnackbarOpen] = useState(false);
  const [currentSnackbar, setCurrentSnackbar] = useState(null);

  const wsUrl = `ws://localhost:8080/realtime/ws`;
  
  const { isConnected, lastMessage, connectionError } = useWebSocket(wsUrl, {
    onMessage: handleWebSocketMessage,
    maxReconnectAttempts: 5,
    reconnectInterval: 3000
  });

  function handleWebSocketMessage(message) {
    console.log('Received WebSocket message:', message);

    switch (message.type) {
      case 'event':
        handleEventMessage(message);
        break;
      case 'notification':
        handleNotificationMessage(message);
        break;
      case 'welcome':
        console.log('Connected to DEPA Consent Manager');
        break;
      case 'pong':
        // Handle ping response
        break;
      default:
        console.log('Unknown message type:', message.type);
    }
  }

  function handleEventMessage(message) {
    const { event_type, data, timestamp } = message;
    
    let notificationData = {
      id: Date.now() + Math.random(),
      type: 'info',
      title: getEventTitle(event_type),
      message: getEventMessage(event_type, data),
      timestamp: new Date(timestamp),
      read: false,
      eventType: event_type,
      data: data
    };

    // Determine notification type and severity
    switch (event_type) {
      case 'consent_created':
        notificationData.type = 'success';
        break;
      case 'consent_revoked':
        notificationData.type = 'warning';
        break;
      case 'request_approved':
        notificationData.type = 'success';
        break;
      case 'request_rejected':
        notificationData.type = 'error';
        break;
      case 'consent_verified':
        notificationData.type = 'info';
        break;
      default:
        notificationData.type = 'info';
    }

    addNotification(notificationData);
  }

  function handleNotificationMessage(message) {
    const { data } = message;
    
    const notificationData = {
      id: Date.now() + Math.random(),
      type: data.notification_type || 'info',
      title: data.title,
      message: data.message,
      timestamp: new Date(),
      read: false,
      data: data.data
    };

    addNotification(notificationData);
  }

  function addNotification(notification) {
    setNotifications(prev => [notification, ...prev.slice(0, 49)]); // Keep last 50
    setUnreadCount(prev => prev + 1);

    // Show snackbar for important notifications
    if (['success', 'error', 'warning'].includes(notification.type)) {
      setCurrentSnackbar(notification);
      setSnackbarOpen(true);
    }

    // Show toast for less important notifications
    if (notification.type === 'info') {
      toast(notification.message, {
        icon: '📢',
        duration: 3000,
      });
    }
  }

  function getEventTitle(eventType) {
    const titles = {
      'consent_created': 'Consent Granted',
      'consent_revoked': 'Consent Revoked',
      'consent_verified': 'Consent Verified',
      'request_created': 'New Consent Request',
      'request_approved': 'Request Approved',
      'request_rejected': 'Request Rejected',
      'artifact_created': 'Consent Artifact Created',
      'artifact_revoked': 'Consent Artifact Revoked'
    };
    return titles[eventType] || 'System Event';
  }

  function getEventMessage(eventType, data) {
    switch (eventType) {
      case 'consent_created':
        return `New consent granted for ${data.purposes?.join(', ') || 'data processing'}`;
      case 'consent_revoked':
        return `Consent has been revoked`;
      case 'consent_verified':
        return `Consent verified for ${data.purpose} on ${data.asset_key}`;
      case 'request_created':
        return `New consent request for ${data.asset_keys?.join(', ') || 'data access'}`;
      case 'request_approved':
        return `Your consent request has been approved`;
      case 'request_rejected':
        return `Your consent request has been rejected`;
      case 'artifact_created':
        return `New consent artifact created`;
      case 'artifact_revoked':
        return `Consent artifact has been revoked`;
      default:
        return 'System event occurred';
    }
  }

  function getNotificationIcon(type) {
    switch (type) {
      case 'success':
        return <CheckIcon color="success" />;
      case 'error':
        return <CancelIcon color="error" />;
      case 'warning':
        return <WarningIcon color="warning" />;
      default:
        return <InfoIcon color="info" />;
    }
  }

  function getNotificationSeverity(type) {
    switch (type) {
      case 'success':
        return 'success';
      case 'error':
        return 'error';
      case 'warning':
        return 'warning';
      default:
        return 'info';
    }
  }

  const handleNotificationClick = (event) => {
    setAnchorEl(event.currentTarget);
  };

  const handleNotificationClose = () => {
    setAnchorEl(null);
  };

  const markAllAsRead = () => {
    setNotifications(prev => prev.map(n => ({ ...n, read: true })));
    setUnreadCount(0);
  };

  const clearNotifications = () => {
    setNotifications([]);
    setUnreadCount(0);
  };

  useEffect(() => {
    if (connectionError) {
      toast.error('Real-time connection lost. Some features may not work properly.');
    }
  }, [connectionError]);

  return (
    <>
      {/* Notification Bell Icon */}
      <IconButton
        color="inherit"
        onClick={handleNotificationClick}
        sx={{ ml: 1 }}
      >
        <Badge badgeContent={unreadCount} color="error">
          <NotificationsIcon />
        </Badge>
      </IconButton>

      {/* Connection Status Indicator */}
      {!isConnected && (
        <Chip
          label="Offline"
          color="error"
          size="small"
          sx={{ ml: 1 }}
        />
      )}

      {/* Notifications Menu */}
      <Menu
        anchorEl={anchorEl}
        open={Boolean(anchorEl)}
        onClose={handleNotificationClose}
        PaperProps={{
          sx: { width: 400, maxHeight: 500 }
        }}
      >
        <Box sx={{ p: 2, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <Typography variant="h6">Notifications</Typography>
          <Box>
            <IconButton size="small" onClick={markAllAsRead} title="Mark all as read">
              <CheckIcon fontSize="small" />
            </IconButton>
            <IconButton size="small" onClick={clearNotifications} title="Clear all">
              <CancelIcon fontSize="small" />
            </IconButton>
          </Box>
        </Box>
        <Divider />
        
        {notifications.length === 0 ? (
          <MenuItem>
            <Typography variant="body2" color="text.secondary">
              No notifications
            </Typography>
          </MenuItem>
        ) : (
          <List sx={{ maxHeight: 300, overflow: 'auto' }}>
            {notifications.map((notification) => (
              <ListItem
                key={notification.id}
                sx={{
                  backgroundColor: notification.read ? 'transparent' : 'action.hover',
                  borderLeft: notification.read ? 'none' : '3px solid',
                  borderLeftColor: `${getNotificationSeverity(notification.type)}.main`
                }}
              >
                <ListItemIcon>
                  {getNotificationIcon(notification.type)}
                </ListItemIcon>
                <ListItemText
                  primary={notification.title}
                  secondary={
                    <Box>
                      <Typography variant="body2" color="text.secondary">
                        {notification.message}
                      </Typography>
                      <Typography variant="caption" color="text.secondary">
                        {formatDistanceToNow(notification.timestamp, { addSuffix: true })}
                      </Typography>
                    </Box>
                  }
                />
              </ListItem>
            ))}
          </List>
        )}
      </Menu>

      {/* Snackbar for Important Notifications */}
      <Snackbar
        open={snackbarOpen}
        autoHideDuration={6000}
        onClose={() => setSnackbarOpen(false)}
        anchorOrigin={{ vertical: 'top', horizontal: 'right' }}
      >
        {currentSnackbar && (
          <Alert
            onClose={() => setSnackbarOpen(false)}
            severity={getNotificationSeverity(currentSnackbar.type)}
            variant="filled"
          >
            <Typography variant="subtitle2">{currentSnackbar.title}</Typography>
            <Typography variant="body2">{currentSnackbar.message}</Typography>
          </Alert>
        )}
      </Snackbar>
    </>
  );
};

export default RealTimeNotifications;