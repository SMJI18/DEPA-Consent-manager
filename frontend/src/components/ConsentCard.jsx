import React from 'react';
import {
  Card,
  CardContent,
  Typography,
  Box,
  Chip,
  Button,
  Divider,
  Stack,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Alert,
} from '@mui/material';
import { styled } from '@mui/material/styles';
import { motion } from 'framer-motion';
import {
  CheckCircle as CheckIcon,
  Cancel as CancelIcon,
  CalendarToday as CalendarIcon,
  Fingerprint as FingerprintIcon,
  Security as SecurityIcon,
  Visibility as VisibilityIcon,
  Schedule as ScheduleIcon,
  Warning as WarningIcon,
  History as HistoryIcon,
} from '@mui/icons-material';

// Custom red button that overrides all theme colors
const RedButton = styled(Button)(({ theme }) => ({
  backgroundColor: '#dc2626 !important',
  color: 'white !important',
  borderRadius: '12px',
  textTransform: 'none',
  fontWeight: 600,
  padding: '12px 0',
  border: 'none !important',
  boxShadow: '0px 4px 12px rgba(220, 38, 38, 0.4) !important',
  '&:hover': {
    backgroundColor: '#b91c1c !important',
  },
  '&:focus': {
    backgroundColor: '#b91c1c !important',
  },
  '&:active': {
    backgroundColor: '#991b1b !important',
  },
  '&.Mui-focusVisible': {
    backgroundColor: '#b91c1c !important',
  },
  '&.MuiButton-contained': {
    backgroundColor: '#dc2626 !important',
  },
  '&.MuiButton-containedPrimary': {
    backgroundColor: '#dc2626 !important',
  },
  '&.MuiButton-containedSecondary': {
    backgroundColor: '#dc2626 !important',
  },
  '&.MuiButton-root': {
    backgroundColor: '#dc2626 !important',
  },
}));

const ConsentCard = ({ consent, onRevoke, userType }) => {
  const [revokeDialogOpen, setRevokeDialogOpen] = React.useState(false);
  
  const {
    id,
    asset_key,
    scope,
    attributes,
    purpose,
    status,
    created_at,
    expires_at,
    user_id,
    data_details,
    provider,
    category,
    revoked_at,
    organization,
    user,
    granted_at,
    last_modified,
  } = consent;

  // Check if consent is expired
  const isExpired = expires_at && new Date(expires_at) < new Date();
  const isActive = (status === 'active' || status === 'granted') && !isExpired;
  const isRevoked = status === 'revoked';
  
  // Calculate days until expiry
  const daysUntilExpiry = expires_at ? Math.ceil((new Date(expires_at) - new Date()) / (1000 * 60 * 60 * 24)) : null;
  const isExpiringSoon = daysUntilExpiry !== null && daysUntilExpiry <= 30 && daysUntilExpiry > 0;

  const displayScope = scope || asset_key || organization || 'Data Asset';
  const displayPurpose = purpose || 'General Purpose';
  const displayProvider = provider || organization || 'System';
  const displayUser = user || 'User';

  // Get category color
  const getCategoryColor = (cat) => {
    switch (cat) {
      case 'healthcare': return { primary: '#dc2626', secondary: '#fef2f2' };
      case 'education': return { primary: '#2563eb', secondary: '#eff6ff' };
      case 'financial': return { primary: '#059669', secondary: '#f0fdf4' };
      case 'marketing': return { primary: '#7c3aed', secondary: '#faf5ff' };
      default: return { primary: '#6b7280', secondary: '#f9fafb' };
    }
  };

  const categoryColors = getCategoryColor(category);

  // Get status info
  const getStatusInfo = () => {
    if (isExpired) {
      return {
        label: 'Expired',
        icon: ScheduleIcon,
        color: '#8b1538',
        bgColor: 'rgba(139, 21, 56, 0.1)',
      };
    }
    if (isRevoked) {
      return {
        label: 'Revoked',
        icon: CancelIcon,
        color: '#8b1538',
        bgColor: 'rgba(139, 21, 56, 0.1)',
      };
    }
    if (isExpiringSoon) {
      return {
        label: 'Expiring Soon',
        icon: WarningIcon,
        color: '#f59e0b',
        bgColor: 'rgba(245, 158, 11, 0.1)',
      };
    }
    return {
      label: 'Active',
      icon: CheckIcon,
      color: categoryColors.primary,
      bgColor: categoryColors.secondary,
    };
  };

  const statusInfo = getStatusInfo();
  const StatusIcon = statusInfo.icon;

  const handleRevokeClick = () => {
    if (userType === 'system_admin') {
      // System admin gets confirmation dialog for compliance reasons
      setRevokeDialogOpen(true);
    } else {
      // End users get direct revoke with confirmation
      setRevokeDialogOpen(true);
    }
  };

  const handleConfirmRevoke = () => {
    onRevoke && onRevoke(id);
    setRevokeDialogOpen(false);
  };

  return (
    <>
      <motion.div
        initial={{ opacity: 0, scale: 0.95 }}
        animate={{ opacity: 1, scale: 1 }}
        transition={{ duration: 0.3 }}
        whileHover={{ y: -4 }}
      >
        <Card
          sx={{
            height: '100%',
            borderRadius: 4,
            border: (theme) => 
              theme.palette.mode === 'dark'
                ? `1px solid ${isActive ? 'rgba(42, 157, 143, 0.3)' : isExpired ? 'rgba(139, 21, 56, 0.3)' : 'rgba(255, 255, 255, 0.1)'}`
                : `1px solid ${isActive ? 'rgba(38, 70, 83, 0.2)' : isExpired ? 'rgba(139, 21, 56, 0.2)' : 'rgba(0, 0, 0, 0.08)'}`,
            background: (theme) =>
              theme.palette.mode === 'dark'
                ? isActive
                  ? 'linear-gradient(135deg, #1e293b 0%, rgba(42, 157, 143, 0.05) 100%)'
                  : isExpired
                    ? 'linear-gradient(135deg, #1e293b 0%, rgba(139, 21, 56, 0.05) 100%)'
                    : 'linear-gradient(135deg, #1e293b 0%, rgba(139, 21, 56, 0.05) 100%)'
                : isActive
                  ? `linear-gradient(135deg, #ffffff 0%, ${categoryColors.secondary} 100%)`
                  : isExpired
                    ? 'linear-gradient(135deg, #ffffff 0%, rgba(139, 21, 56, 0.02) 100%)'
                    : 'linear-gradient(135deg, #ffffff 0%, rgba(139, 21, 56, 0.02) 100%)',
            transition: 'all 0.3s ease',
            position: 'relative',
            overflow: 'hidden',
            opacity: isExpired ? 0.8 : 1,
            '&:hover': {
              boxShadow: (theme) =>
                theme.palette.mode === 'dark'
                  ? '0px 20px 25px -5px rgba(0, 0, 0, 0.3), 0px 10px 10px -5px rgba(0, 0, 0, 0.2)'
                  : '0px 20px 25px -5px rgba(0, 0, 0, 0.1), 0px 10px 10px -5px rgba(0, 0, 0, 0.04)',
              transform: 'translateY(-2px)',
            },
            '&::before': {
              content: '""',
              position: 'absolute',
              top: 0,
              left: 0,
              right: 0,
              height: 4,
              background: isActive
                ? `linear-gradient(90deg, ${categoryColors.primary} 0%, ${categoryColors.primary}aa 100%)`
                : isExpired
                  ? 'linear-gradient(90deg, #8b1538 0%, #e76f51 100%)'
                  : 'linear-gradient(90deg, #8b1538 0%, #e76f51 100%)',
            },
          }}
        >
          <CardContent sx={{ p: 3, pt: 4 }}>
            {/* Header Section */}
            <Box
              sx={{
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'flex-start',
                mb: 3,
              }}
            >
              <Box sx={{ flex: 1 }}>
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1 }}>
                  <SecurityIcon 
                    sx={{ 
                      fontSize: 18, 
                      color: categoryColors.primary,
                    }} 
                  />
                  <Chip
                    label={category?.toUpperCase() || 'DATA'}
                    size="small"
                    sx={{
                      backgroundColor: categoryColors.primary,
                      color: 'white',
                      fontSize: '0.7rem',
                      fontWeight: 600,
                      height: 20,
                    }}
                  />
                  {isExpiringSoon && (
                    <Chip
                      label={`${daysUntilExpiry} days left`}
                      size="small"
                      icon={<WarningIcon sx={{ fontSize: 12 }} />}
                      sx={{
                        backgroundColor: '#f59e0b',
                        color: 'white',
                        fontSize: '0.6rem',
                        fontWeight: 600,
                        height: 20,
                      }}
                    />
                  )}
                </Box>
                <Typography 
                  variant="h6" 
                  sx={{ 
                    fontWeight: 700, 
                    mb: 0.5,
                    color: 'text.primary',
                    fontSize: '1.1rem',
                  }}
                >
                  {displayScope}
                </Typography>
                <Typography 
                  variant="body2" 
                  sx={{ 
                    color: 'text.secondary',
                    fontSize: '0.85rem',
                    mb: 1,
                  }}
                >
                  {displayProvider}
                  {userType === 'institution_admin' && user && (
                    <> • Patient: {displayUser}</>
                  )}
                </Typography>
              </Box>
              <Chip
                icon={<StatusIcon />}
                label={statusInfo.label}
                sx={{
                  fontWeight: 600,
                  textTransform: 'capitalize',
                  height: 32,
                  borderRadius: 2,
                  backgroundColor: statusInfo.color,
                  color: 'white',
                  '& .MuiChip-icon': {
                    color: 'white',
                  },
                }}
              />
            </Box>

            {/* Content Section */}
            <Stack spacing={2.5}>
              <Box>
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1 }}>
                  <VisibilityIcon sx={{ fontSize: 16, color: 'text.secondary' }} />
                  <Typography
                    variant="caption"
                    sx={{
                      color: 'text.secondary',
                      fontWeight: 600,
                      textTransform: 'uppercase',
                      letterSpacing: 0.5,
                      fontSize: '0.7rem',
                    }}
                  >
                    Purpose
                  </Typography>
                </Box>
                <Typography 
                  variant="body2" 
                  sx={{ 
                    fontWeight: 500,
                    color: 'text.primary',
                    pl: 3,
                  }}
                >
                  {displayPurpose}
                </Typography>
              </Box>

              {/* Data Details Section */}
              {data_details && (
                <Box>
                  <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1 }}>
                    <FingerprintIcon sx={{ fontSize: 16, color: 'text.secondary' }} />
                    <Typography
                      variant="caption"
                      sx={{
                        color: 'text.secondary',
                        fontWeight: 600,
                        textTransform: 'uppercase',
                        letterSpacing: 0.5,
                        fontSize: '0.7rem',
                      }}
                    >
                      Data Included
                    </Typography>
                  </Box>
                  <Box sx={{ pl: 3 }}>
                    {Object.entries(data_details).slice(0, 3).map(([key, value]) => (
                      <Box key={key} sx={{ mb: 0.5 }}>
                        <Typography
                          variant="caption"
                          sx={{ 
                            color: 'text.secondary', 
                            textTransform: 'capitalize',
                            fontSize: '0.7rem',
                          }}
                        >
                          {key.replace(/_/g, ' ')}:
                        </Typography>
                        <Typography 
                          variant="body2" 
                          sx={{ 
                            fontWeight: 500, 
                            fontSize: '0.8rem',
                            ml: 1,
                            display: 'inline',
                          }}
                        >
                          {String(value).length > 30 ? String(value).substring(0, 30) + '...' : String(value)}
                        </Typography>
                      </Box>
                    ))}
                    {Object.keys(data_details).length > 3 && (
                      <Typography
                        variant="caption"
                        sx={{ 
                          color: categoryColors.primary,
                          fontWeight: 600,
                          fontSize: '0.7rem',
                        }}
                      >
                        +{Object.keys(data_details).length - 3} more fields
                      </Typography>
                    )}
                  </Box>
                </Box>
              )}

              {/* Dates Section */}
              <Box>
                <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1 }}>
                  <CalendarIcon sx={{ fontSize: 16, color: 'text.secondary' }} />
                  <Typography
                    variant="caption"
                    sx={{
                      color: 'text.secondary',
                      fontWeight: 600,
                      textTransform: 'uppercase',
                      letterSpacing: 0.5,
                      fontSize: '0.7rem',
                    }}
                  >
                    {isActive ? 'Validity Period' : isExpired ? 'Expired' : 'Revoked'}
                  </Typography>
                </Box>
                <Box sx={{ pl: 3 }}>
                  {isActive || isExpired ? (
                    <Stack direction="row" spacing={3}>
                      {(created_at || granted_at) && (
                        <Box>
                          <Typography
                            variant="caption"
                            sx={{ color: 'text.secondary', display: 'block', fontSize: '0.7rem' }}
                          >
                            From
                          </Typography>
                          <Typography variant="body2" sx={{ fontWeight: 500, fontSize: '0.85rem' }}>
                            {new Date(created_at || granted_at).toLocaleDateString()}
                          </Typography>
                        </Box>
                      )}
                      {expires_at && (
                        <Box>
                          <Typography
                            variant="caption"
                            sx={{ color: 'text.secondary', display: 'block', fontSize: '0.7rem' }}
                          >
                            {isExpired ? 'Expired' : 'Until'}
                          </Typography>
                          <Typography 
                            variant="body2" 
                            sx={{ 
                              fontWeight: 500, 
                              fontSize: '0.85rem',
                              color: isExpired ? '#8b1538' : 'text.primary'
                            }}
                          >
                            {new Date(expires_at).toLocaleDateString()}
                          </Typography>
                        </Box>
                      )}
                    </Stack>
                  ) : (
                    <Typography variant="body2" sx={{ fontWeight: 500, fontSize: '0.85rem', color: '#8b1538' }}>
                      {revoked_at ? `Revoked on ${new Date(revoked_at).toLocaleDateString()}` : 'Consent revoked'}
                    </Typography>
                  )}
                </Box>
              </Box>

              {/* Last Modified (for Institution Admins) */}
              {userType === 'institution_admin' && last_modified && (
                <Box>
                  <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1 }}>
                    <HistoryIcon sx={{ fontSize: 16, color: 'text.secondary' }} />
                    <Typography
                      variant="caption"
                      sx={{
                        color: 'text.secondary',
                        fontWeight: 600,
                        textTransform: 'uppercase',
                        letterSpacing: 0.5,
                        fontSize: '0.7rem',
                      }}
                    >
                      Last Modified
                    </Typography>
                  </Box>
                  <Typography variant="body2" sx={{ fontWeight: 500, fontSize: '0.85rem', pl: 3 }}>
                    {new Date(last_modified).toLocaleDateString()}
                  </Typography>
                </Box>
              )}
            </Stack>

            {/* Action Section */}
            {(isActive || isExpired) && (
              <Box sx={{ mt: 3, pt: 2, borderTop: '1px solid', borderColor: 'divider' }}>
                <Stack direction="row" spacing={1}>
                  <Box
                    component="button"
                    onClick={() => onRevoke && onRevoke(id, 'details')}
                    sx={{
                      flex: 1,
                      backgroundColor: 'transparent',
                      color: categoryColors.primary,
                      border: `2px solid ${categoryColors.primary}`,
                      borderRadius: '12px',
                      padding: '10px 0',
                      fontSize: '0.875rem',
                      fontWeight: 600,
                      textTransform: 'none',
                      cursor: onRevoke ? 'pointer' : 'default',
                      opacity: onRevoke ? 1 : 0.6,
                      transition: 'all 0.2s ease',
                      '&:hover': {
                        backgroundColor: onRevoke ? categoryColors.primary + '10' : 'transparent',
                        transform: onRevoke ? 'translateY(-1px)' : 'none',
                      },
                      '&:active': {
                        transform: onRevoke ? 'translateY(0px)' : 'none',
                      },
                      '&:focus': {
                        outline: 'none',
                        backgroundColor: onRevoke ? categoryColors.primary + '10' : 'transparent',
                      },
                    }}
                  >
                    {userType === 'institution_admin' ? 'View Details' : 'Manage Details'}
                  </Box>
                  {onRevoke && isActive && (
                    <Box
                      component="button"
                      onClick={handleRevokeClick}
                      sx={{
                        flex: 1,
                        backgroundColor: '#dc2626',
                        color: 'white',
                        border: 'none',
                        borderRadius: '12px',
                        padding: '12px 0',
                        fontSize: '0.875rem',
                        fontWeight: 600,
                        textTransform: 'none',
                        cursor: 'pointer',
                        boxShadow: '0px 4px 12px rgba(220, 38, 38, 0.4)',
                        transition: 'all 0.2s ease',
                        '&:hover': {
                          backgroundColor: '#b91c1c',
                          transform: 'translateY(-1px)',
                          boxShadow: '0px 6px 16px rgba(220, 38, 38, 0.5)',
                        },
                        '&:active': {
                          backgroundColor: '#991b1b',
                          transform: 'translateY(0px)',
                        },
                        '&:focus': {
                          outline: 'none',
                          backgroundColor: '#b91c1c',
                        },
                      }}
                    >
                      {userType === 'system_admin' ? 'Force Revoke' : 'Revoke All'}
                    </Box>
                  )}
                  {!onRevoke && userType === 'institution_admin' && (
                    <Box
                      sx={{
                        flex: 1,
                        backgroundColor: 'rgba(156, 163, 175, 0.2)',
                        color: 'text.secondary',
                        border: 'none',
                        borderRadius: '12px',
                        padding: '12px 0',
                        fontSize: '0.875rem',
                        fontWeight: 600,
                        textTransform: 'none',
                        textAlign: 'center',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                      }}
                    >
                      View Only
                    </Box>
                  )}
                </Stack>
              </Box>
            )}
          </CardContent>
        </Card>
      </motion.div>

      {/* Revoke Confirmation Dialog */}
      <Dialog open={revokeDialogOpen} onClose={() => setRevokeDialogOpen(false)}>
        <DialogTitle>
          <Typography variant="h6" sx={{ fontWeight: 700 }}>
            {userType === 'system_admin' ? 'Force Revoke Consent' : 'Revoke Consent'}
          </Typography>
        </DialogTitle>
        <DialogContent>
          <Typography variant="body1" sx={{ mb: 2 }}>
            {userType === 'system_admin' 
              ? 'Are you sure you want to force revoke this consent? This action should only be taken for compliance or security reasons and will be logged for audit purposes.'
              : 'Are you sure you want to revoke this consent? This will immediately stop data sharing for this purpose.'
            }
          </Typography>
          <Typography variant="body2" color="text.secondary">
            <strong>Organization:</strong> {displayProvider}<br/>
            <strong>Purpose:</strong> {displayPurpose}
            {userType === 'system_admin' && (
              <>
                <br/><strong>Compliance Note:</strong> This action will be logged for regulatory compliance and audit purposes.
                <br/><strong>Reason Required:</strong> Force revocation should only be used for security breaches, legal compliance, or regulatory requirements.
              </>
            )}
          </Typography>
          {userType === 'system_admin' && (
            <Alert severity="warning" sx={{ mt: 2 }}>
              <strong>System Admin Notice:</strong> You are performing a compliance-based revocation. 
              This action overrides user consent and should only be used when legally required or for security purposes.
            </Alert>
          )}
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setRevokeDialogOpen(false)} color="inherit">
            Cancel
          </Button>
          <Button 
            onClick={handleConfirmRevoke} 
            color="error" 
            variant="contained"
            sx={{
              backgroundColor: '#dc2626',
              '&:hover': {
                backgroundColor: '#b91c1c',
              }
            }}
          >
            {userType === 'system_admin' ? 'Force Revoke' : 'Revoke Consent'}
          </Button>
        </DialogActions>
      </Dialog>
    </>
  );
};

export default ConsentCard;