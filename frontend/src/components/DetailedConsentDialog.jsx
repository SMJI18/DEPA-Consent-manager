import React, { useState } from 'react';
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Button,
  Typography,
  Box,
  Chip,
  Switch,
  FormControlLabel,
  Divider,
  Alert,
  List,
  ListItem,
  ListItemText,
  ListItemSecondaryAction,
  IconButton,
} from '@mui/material';
import {
  Close as CloseIcon,
  Security as SecurityIcon,
  Warning as WarningIcon,
  CheckCircle as CheckIcon,
} from '@mui/icons-material';

const DetailedConsentDialog = ({ open, onClose, consent, onUpdateConsent }) => {
  const [dataFields, setDataFields] = useState(() => {
    if (!consent?.data_details) return {};
    
    // Initialize all fields as consented (true)
    const fields = {};
    Object.keys(consent.data_details).forEach(key => {
      fields[key] = true;
    });
    return fields;
  });

  const handleFieldToggle = (fieldName) => {
    setDataFields(prev => ({
      ...prev,
      [fieldName]: !prev[fieldName]
    }));
  };

  const handleSaveChanges = () => {
    const revokedFields = Object.entries(dataFields)
      .filter(([_, consented]) => !consented)
      .map(([field, _]) => field);
    
    if (revokedFields.length > 0) {
      // If all fields are revoked, revoke the entire consent
      if (revokedFields.length === Object.keys(dataFields).length) {
        onUpdateConsent(consent.id, 'revoked');
      } else {
        // Partial revocation - update the consent with remaining fields
        onUpdateConsent(consent.id, 'partial', revokedFields);
      }
    }
    
    onClose();
  };

  if (!consent) return null;

  const getCategoryColor = (category) => {
    switch (category) {
      case 'healthcare': return '#dc2626';
      case 'education': return '#2563eb';
      case 'financial': return '#059669';
      case 'marketing': return '#7c3aed';
      default: return '#6b7280';
    }
  };

  const categoryColor = getCategoryColor(consent.category);
  const activeFields = Object.values(dataFields).filter(Boolean).length;
  const totalFields = Object.keys(dataFields).length;

  return (
    <Dialog 
      open={open} 
      onClose={onClose} 
      maxWidth="md" 
      fullWidth
      PaperProps={{
        sx: {
          borderRadius: 3,
          maxHeight: '90vh',
        }
      }}
    >
      <DialogTitle sx={{ pb: 1 }}>
        <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 2 }}>
            <Box
              sx={{
                width: 48,
                height: 48,
                borderRadius: 2,
                backgroundColor: categoryColor,
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
              }}
            >
              <SecurityIcon sx={{ color: 'white', fontSize: 24 }} />
            </Box>
            <Box>
              <Typography variant="h6" sx={{ fontWeight: 700 }}>
                Manage Data Consent
              </Typography>
              <Typography variant="body2" color="text.secondary">
                {consent.scope} • {consent.provider}
              </Typography>
            </Box>
          </Box>
          <IconButton onClick={onClose} size="small">
            <CloseIcon />
          </IconButton>
        </Box>
      </DialogTitle>

      <DialogContent sx={{ pt: 2 }}>
        <Box sx={{ mb: 3 }}>
          <Chip
            label={consent.category?.toUpperCase()}
            sx={{
              backgroundColor: categoryColor,
              color: 'white',
              fontWeight: 600,
              mb: 2,
            }}
          />
          
          <Typography variant="body1" sx={{ mb: 2 }}>
            <strong>Purpose:</strong> {consent.purpose}
          </Typography>
          
          <Alert 
            severity="info" 
            sx={{ mb: 3 }}
            icon={<CheckIcon />}
          >
            You can selectively revoke consent for specific data fields. 
            The organization will no longer be able to access revoked data.
          </Alert>
        </Box>

        <Box sx={{ mb: 3 }}>
          <Typography variant="h6" sx={{ mb: 2, display: 'flex', alignItems: 'center', gap: 1 }}>
            <SecurityIcon sx={{ fontSize: 20 }} />
            Data Fields ({activeFields}/{totalFields} active)
          </Typography>
          
          <List sx={{ bgcolor: 'background.paper', borderRadius: 2, border: '1px solid', borderColor: 'divider' }}>
            {consent.data_details && Object.entries(consent.data_details).map(([key, value], index) => (
              <React.Fragment key={key}>
                <ListItem sx={{ py: 2 }}>
                  <ListItemText
                    primary={
                      <Typography sx={{ fontWeight: 600, textTransform: 'capitalize' }}>
                        {key.replace(/_/g, ' ')}
                      </Typography>
                    }
                    secondary={
                      <Box sx={{ mt: 1 }}>
                        <Typography variant="body2" color="text.secondary">
                          {String(value)}
                        </Typography>
                        <Chip
                          size="small"
                          label={dataFields[key] ? 'Consented' : 'Revoked'}
                          color={dataFields[key] ? 'success' : 'error'}
                          sx={{ mt: 1, fontSize: '0.7rem' }}
                        />
                      </Box>
                    }
                  />
                  <ListItemSecondaryAction>
                    <FormControlLabel
                      control={
                        <Switch
                          checked={dataFields[key]}
                          onChange={() => handleFieldToggle(key)}
                          color="primary"
                        />
                      }
                      label=""
                    />
                  </ListItemSecondaryAction>
                </ListItem>
                {index < Object.keys(consent.data_details).length - 1 && <Divider />}
              </React.Fragment>
            ))}
          </List>
        </Box>

        {activeFields < totalFields && (
          <Alert 
            severity="warning" 
            sx={{ mb: 2 }}
            icon={<WarningIcon />}
          >
            {activeFields === 0 
              ? 'Revoking all data fields will completely revoke this consent.'
              : `${totalFields - activeFields} data field(s) will be revoked. The organization will lose access to this information.`
            }
          </Alert>
        )}

        <Box sx={{ p: 2, bgcolor: 'background.default', borderRadius: 2 }}>
          <Typography variant="caption" color="text.secondary">
            <strong>Valid Period:</strong> {' '}
            {consent.created_at && new Date(consent.created_at).toLocaleDateString()} - {' '}
            {consent.expires_at && new Date(consent.expires_at).toLocaleDateString()}
          </Typography>
        </Box>
      </DialogContent>

      <DialogActions sx={{ p: 3, pt: 1 }}>
        <Button onClick={onClose} variant="outlined">
          Cancel
        </Button>
        <Button 
          onClick={handleSaveChanges}
          variant="contained"
          sx={{
            backgroundColor: categoryColor,
            '&:hover': {
              backgroundColor: categoryColor + 'dd',
            },
          }}
          disabled={activeFields === totalFields} // Disable if no changes
        >
          {activeFields === 0 ? 'Revoke All' : 'Save Changes'}
        </Button>
      </DialogActions>
    </Dialog>
  );
};

export default DetailedConsentDialog;