import React, { useState } from 'react';
import {
  Box,
  Typography,
  Card,
  CardContent,
  Button,
  Chip,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  List,
  ListItem,
  ListItemText,
  Divider,
  Alert,
  Grid,
  IconButton,
  Collapse,
  TextField,
} from '@mui/material';
import {
  Notifications as NotificationsIcon,
  CheckCircle as ApproveIcon,
  Cancel as RejectIcon,
  ExpandMore as ExpandMoreIcon,
  ExpandLess as ExpandLessIcon,
  Schedule as ScheduleIcon,
  Person as PersonIcon,
  Security as SecurityIcon,
} from '@mui/icons-material';
import { motion } from 'framer-motion';
import { format } from 'date-fns';
import { useAuth } from '../contexts/AuthContext';
import { useConsentRequests } from '../contexts/ConsentRequestContext';

const PendingConsentRequests = () => {
  const [selectedRequest, setSelectedRequest] = useState(null);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [expandedRequest, setExpandedRequest] = useState(null);
  const [actionType, setActionType] = useState(null); // 'approve' or 'reject'
  const [rejectionReason, setRejectionReason] = useState('');
  
  const { user } = useAuth();
  const { getPendingRequestsForUser, approveConsentRequest, rejectConsentRequest } = useConsentRequests();

  const pendingRequests = getPendingRequestsForUser(user?.email || 'rajesh.sharma@email.com');

  const handleViewDetails = (request, action = 'view') => {
    setSelectedRequest(request);
    setActionType(action);
    setDialogOpen(true);
  };

  const handleApprove = () => {
    if (selectedRequest) {
      approveConsentRequest(selectedRequest.id);
      setDialogOpen(false);
      setSelectedRequest(null);
      setActionType(null);
    }
  };

  const handleReject = () => {
    if (selectedRequest) {
      rejectConsentRequest(selectedRequest.id, rejectionReason);
      setDialogOpen(false);
      setSelectedRequest(null);
      setActionType(null);
      setRejectionReason('');
    }
  };

  const getUrgencyColor = (urgency) => {
    switch (urgency) {
      case 'emergency': return 'error';
      case 'high': return 'warning';
      case 'normal': return 'primary';
      case 'low': return 'default';
      default: return 'default';
    }
  };

  const toggleExpanded = (requestId) => {
    setExpandedRequest(expandedRequest === requestId ? null : requestId);
  };

  if (pendingRequests.length === 0) {
    return (
      <Card sx={{ borderRadius: 3, textAlign: 'center', p: 4 }}>
        <NotificationsIcon sx={{ fontSize: 64, color: 'text.secondary', mb: 2 }} />
        <Typography variant="h6" color="text.secondary" sx={{ mb: 1 }}>
          No Pending Requests
        </Typography>
        <Typography variant="body2" color="text.secondary">
          You don't have any pending consent requests at the moment.
        </Typography>
      </Card>
    );
  }

  return (
    <Box>
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, mb: 3 }}>
        <NotificationsIcon sx={{ color: 'warning.main', fontSize: 28 }} />
        <Box>
          <Typography variant="h5" sx={{ fontWeight: 700 }}>
            Pending Consent Requests
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {pendingRequests.length} request{pendingRequests.length !== 1 ? 's' : ''} awaiting your response
          </Typography>
        </Box>
      </Box>

      <Grid container spacing={3}>
        {pendingRequests.map((request, index) => (
          <Grid item xs={12} key={request.id}>
            <motion.div
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.5, delay: index * 0.1 }}
            >
              <Card
                sx={{
                  borderRadius: 3,
                  border: '2px solid',
                  borderColor: request.urgency === 'emergency' ? 'error.main' :
                              request.urgency === 'high' ? 'warning.main' : 'primary.main',
                  background: (theme) =>
                    theme.palette.mode === 'dark'
                      ? 'linear-gradient(135deg, #1e293b 0%, rgba(239, 68, 68, 0.05) 100%)'
                      : 'linear-gradient(135deg, #ffffff 0%, rgba(239, 68, 68, 0.02) 100%)',
                }}
              >
                <CardContent sx={{ p: 3 }}>
                  <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', mb: 2 }}>
                    <Box sx={{ flex: 1 }}>
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, mb: 1 }}>
                        <Typography variant="h6" sx={{ fontWeight: 700 }}>
                          {request.requestedBy}
                        </Typography>
                        <Chip
                          label={request.urgency.toUpperCase()}
                          size="small"
                          color={getUrgencyColor(request.urgency)}
                          sx={{ fontWeight: 600 }}
                        />
                      </Box>
                      <Typography variant="body1" sx={{ fontWeight: 600, mb: 1 }}>
                        {request.purpose}
                      </Typography>
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, mb: 2 }}>
                        <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
                          <ScheduleIcon sx={{ fontSize: 16, color: 'text.secondary' }} />
                          <Typography variant="caption" color="text.secondary">
                            Requested {format(new Date(request.requestedAt), 'MMM dd, yyyy')}
                          </Typography>
                        </Box>
                        <Box sx={{ display: 'flex', alignItems: 'center', gap: 0.5 }}>
                          <PersonIcon sx={{ fontSize: 16, color: 'text.secondary' }} />
                          <Typography variant="caption" color="text.secondary">
                            {request.dataFields.length} data fields
                          </Typography>
                        </Box>
                      </Box>
                    </Box>
                    <Box sx={{ display: 'flex', gap: 1 }}>
                      <Button
                        variant="outlined"
                        color="error"
                        startIcon={<RejectIcon />}
                        onClick={() => handleViewDetails(request, 'reject')}
                        size="small"
                      >
                        Reject
                      </Button>
                      <Button
                        variant="contained"
                        color="success"
                        startIcon={<ApproveIcon />}
                        onClick={() => handleViewDetails(request, 'approve')}
                        size="small"
                      >
                        Approve
                      </Button>
                    </Box>
                  </Box>

                  <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                    <Typography variant="body2" color="text.secondary" sx={{ flex: 1 }}>
                      {request.description?.substring(0, 100)}
                      {request.description?.length > 100 ? '...' : ''}
                    </Typography>
                    <IconButton
                      onClick={() => toggleExpanded(request.id)}
                      size="small"
                    >
                      {expandedRequest === request.id ? <ExpandLessIcon /> : <ExpandMoreIcon />}
                    </IconButton>
                  </Box>

                  <Collapse in={expandedRequest === request.id}>
                    <Box sx={{ mt: 2, pt: 2, borderTop: '1px solid', borderColor: 'divider' }}>
                      <Typography variant="subtitle2" sx={{ fontWeight: 600, mb: 1 }}>
                        Requested Data Fields:
                      </Typography>
                      <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 0.5, mb: 2 }}>
                        {request.dataFields.map((field) => (
                          <Chip key={field} label={field} size="small" variant="outlined" />
                        ))}
                      </Box>
                      <Typography variant="body2" color="text.secondary">
                        <strong>Full Description:</strong> {request.description}
                      </Typography>
                      <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>
                        <strong>Duration:</strong> {request.expiryDays} days (expires {format(new Date(request.expiresAt), 'MMM dd, yyyy')})
                      </Typography>
                    </Box>
                  </Collapse>
                </CardContent>
              </Card>
            </motion.div>
          </Grid>
        ))}
      </Grid>

      {/* Detailed Review Dialog */}
      <Dialog open={dialogOpen} onClose={() => setDialogOpen(false)} maxWidth="md" fullWidth>
        {selectedRequest && (
          <>
            <DialogTitle>
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 2 }}>
                <SecurityIcon sx={{ color: 'primary.main' }} />
                <Box>
                  <Typography variant="h5" sx={{ fontWeight: 700 }}>
                    {actionType === 'approve' ? 'Approve Consent Request' : 
                     actionType === 'reject' ? 'Reject Consent Request' : 'Consent Request Review'}
                  </Typography>
                  <Typography variant="body2" color="text.secondary">
                    {selectedRequest.requestedBy}
                  </Typography>
                </Box>
              </Box>
            </DialogTitle>

            <DialogContent>
              <Alert 
                severity={selectedRequest.urgency === 'emergency' ? 'error' : 'info'} 
                sx={{ mb: 3 }}
              >
                <strong>Urgency Level: {selectedRequest.urgency.toUpperCase()}</strong>
                {selectedRequest.urgency === 'emergency' && 
                  ' - This is an emergency request requiring immediate attention.'}
              </Alert>

              <Grid container spacing={3}>
                <Grid item xs={12} md={6}>
                  <Typography variant="h6" sx={{ fontWeight: 600, mb: 2 }}>
                    Request Details
                  </Typography>
                  <List dense>
                    <ListItem>
                      <ListItemText
                        primary="Purpose"
                        secondary={selectedRequest.purpose}
                      />
                    </ListItem>
                    <ListItem>
                      <ListItemText
                        primary="Requested By"
                        secondary={selectedRequest.requestedBy}
                      />
                    </ListItem>
                    <ListItem>
                      <ListItemText
                        primary="Request Date"
                        secondary={format(new Date(selectedRequest.requestedAt), 'MMM dd, yyyy HH:mm')}
                      />
                    </ListItem>
                    <ListItem>
                      <ListItemText
                        primary="Duration"
                        secondary={`${selectedRequest.expiryDays} days (expires ${format(new Date(selectedRequest.expiresAt), 'MMM dd, yyyy')})`}
                      />
                    </ListItem>
                  </List>
                </Grid>

                <Grid item xs={12} md={6}>
                  <Typography variant="h6" sx={{ fontWeight: 600, mb: 2 }}>
                    Data Fields Requested
                  </Typography>
                  <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1 }}>
                    {selectedRequest.dataFields.map((field) => (
                      <Box key={field} sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
                        <SecurityIcon sx={{ fontSize: 16, color: 'primary.main' }} />
                        <Typography variant="body2">{field}</Typography>
                      </Box>
                    ))}
                  </Box>
                </Grid>

                <Grid item xs={12}>
                  <Divider sx={{ my: 2 }} />
                  <Typography variant="h6" sx={{ fontWeight: 600, mb: 1 }}>
                    Description
                  </Typography>
                  <Typography variant="body2" color="text.secondary">
                    {selectedRequest.description}
                  </Typography>
                </Grid>

                {actionType === 'reject' && (
                  <Grid item xs={12}>
                    <TextField
                      fullWidth
                      label="Rejection Reason (Optional)"
                      multiline
                      rows={3}
                      value={rejectionReason}
                      onChange={(e) => setRejectionReason(e.target.value)}
                      placeholder="Please provide a reason for rejecting this consent request..."
                    />
                  </Grid>
                )}
              </Grid>
            </DialogContent>

            <DialogActions sx={{ p: 3, gap: 1 }}>
              <Button onClick={() => setDialogOpen(false)} color="inherit">
                Cancel
              </Button>
              {actionType === 'reject' ? (
                <Button
                  onClick={handleReject}
                  variant="contained"
                  color="error"
                  startIcon={<RejectIcon />}
                >
                  Reject Request
                </Button>
              ) : actionType === 'approve' ? (
                <Button
                  onClick={handleApprove}
                  variant="contained"
                  color="success"
                  startIcon={<ApproveIcon />}
                >
                  Approve Request
                </Button>
              ) : (
                <>
                  <Button
                    onClick={() => setActionType('reject')}
                    variant="outlined"
                    color="error"
                    startIcon={<RejectIcon />}
                  >
                    Reject Request
                  </Button>
                  <Button
                    onClick={() => setActionType('approve')}
                    variant="contained"
                    color="success"
                    startIcon={<ApproveIcon />}
                  >
                    Approve Request
                  </Button>
                </>
              )}
            </DialogActions>
          </>
        )}
      </Dialog>
    </Box>
  );
};

export default PendingConsentRequests;