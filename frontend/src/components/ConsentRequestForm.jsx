import React, { useState } from 'react';
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Button,
  TextField,
  FormControl,
  InputLabel,
  Select,
  MenuItem,
  Chip,
  Box,
  Typography,
  FormControlLabel,
  Checkbox,
  Alert,
  Stepper,
  Step,
  StepLabel,
  Card,
  CardContent,
} from '@mui/material';
import {
  Send as SendIcon,
  Person as PersonIcon,
  Description as DescriptionIcon,
  Security as SecurityIcon,
} from '@mui/icons-material';
import { motion } from 'framer-motion';
import { useConsentRequests } from '../contexts/ConsentRequestContext';

const ConsentRequestForm = ({ open, onClose }) => {
  const [activeStep, setActiveStep] = useState(0);
  const [formData, setFormData] = useState({
    patientName: '',
    patientEmail: '',
    purpose: '',
    dataFields: [],
    expiryDays: 365,
    urgency: 'normal',
    description: '',
  });

  const { createConsentRequest } = useConsentRequests();

  const steps = ['Patient Details', 'Data Requirements', 'Review & Send'];

  const availableDataFields = [
    'Full Name',
    'Date of Birth',
    'Phone Number',
    'Email Address',
    'Aadhar Number',
    'Address',
    'Blood Group',
    'Medical History',
    'Allergies',
    'Current Medications',
    'Insurance Details',
    'Emergency Contact',
  ];

  const purposeOptions = [
    'Emergency Treatment',
    'Routine Checkup',
    'Specialist Consultation',
    'Medical Research',
    'Insurance Claims',
    'Second Opinion',
    'Diagnostic Tests',
    'Surgery Preparation',
  ];

  const handleNext = () => {
    setActiveStep((prevStep) => prevStep + 1);
  };

  const handleBack = () => {
    setActiveStep((prevStep) => prevStep - 1);
  };

  const handleSubmit = () => {
    const requestData = {
      ...formData,
      requestedBy: 'Apollo Hospitals Delhi',
      requestedByAdmin: 'Dr. Priya Sharma',
      expiresAt: new Date(Date.now() + formData.expiryDays * 24 * 60 * 60 * 1000).toISOString(),
    };
    
    createConsentRequest(requestData);
    onClose();
    setActiveStep(0);
    setFormData({
      patientName: '',
      patientEmail: '',
      purpose: '',
      dataFields: [],
      expiryDays: 365,
      urgency: 'normal',
      description: '',
    });
  };

  const handleDataFieldToggle = (field) => {
    setFormData(prev => ({
      ...prev,
      dataFields: prev.dataFields.includes(field)
        ? prev.dataFields.filter(f => f !== field)
        : [...prev.dataFields, field]
    }));
  };

  const renderStepContent = (step) => {
    switch (step) {
      case 0:
        return (
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, mb: 2 }}>
              <PersonIcon sx={{ color: 'primary.main' }} />
              <Typography variant="h6">Patient Information</Typography>
            </Box>
            <TextField
              fullWidth
              label="Patient Name"
              value={formData.patientName}
              onChange={(e) => setFormData(prev => ({ ...prev, patientName: e.target.value }))}
              required
            />
            <TextField
              fullWidth
              label="Patient Email"
              type="email"
              value={formData.patientEmail}
              onChange={(e) => setFormData(prev => ({ ...prev, patientEmail: e.target.value }))}
              required
            />
            <FormControl fullWidth>
              <InputLabel>Urgency Level</InputLabel>
              <Select
                value={formData.urgency}
                onChange={(e) => setFormData(prev => ({ ...prev, urgency: e.target.value }))}
              >
                <MenuItem value="low">Low - Routine</MenuItem>
                <MenuItem value="normal">Normal - Standard</MenuItem>
                <MenuItem value="high">High - Urgent</MenuItem>
                <MenuItem value="emergency">Emergency - Immediate</MenuItem>
              </Select>
            </FormControl>
          </Box>
        );

      case 1:
        return (
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, mb: 2 }}>
              <SecurityIcon sx={{ color: 'primary.main' }} />
              <Typography variant="h6">Data Requirements</Typography>
            </Box>
            <FormControl fullWidth>
              <InputLabel>Purpose of Data Access</InputLabel>
              <Select
                value={formData.purpose}
                onChange={(e) => setFormData(prev => ({ ...prev, purpose: e.target.value }))}
                required
              >
                {purposeOptions.map((purpose) => (
                  <MenuItem key={purpose} value={purpose}>{purpose}</MenuItem>
                ))}
              </Select>
            </FormControl>
            
            <Typography variant="subtitle1" sx={{ fontWeight: 600 }}>
              Required Data Fields:
            </Typography>
            <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 1 }}>
              {availableDataFields.map((field) => (
                <FormControlLabel
                  key={field}
                  control={
                    <Checkbox
                      checked={formData.dataFields.includes(field)}
                      onChange={() => handleDataFieldToggle(field)}
                    />
                  }
                  label={field}
                  sx={{ minWidth: '200px' }}
                />
              ))}
            </Box>

            <TextField
              fullWidth
              label="Consent Duration (Days)"
              type="number"
              value={formData.expiryDays}
              onChange={(e) => setFormData(prev => ({ ...prev, expiryDays: parseInt(e.target.value) }))}
              inputProps={{ min: 1, max: 1095 }}
            />

            <TextField
              fullWidth
              label="Additional Description"
              multiline
              rows={3}
              value={formData.description}
              onChange={(e) => setFormData(prev => ({ ...prev, description: e.target.value }))}
              placeholder="Provide additional context for this consent request..."
            />
          </Box>
        );

      case 2:
        return (
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, mb: 2 }}>
              <DescriptionIcon sx={{ color: 'primary.main' }} />
              <Typography variant="h6">Review Consent Request</Typography>
            </Box>
            
            <Card variant="outlined">
              <CardContent>
                <Typography variant="subtitle1" sx={{ fontWeight: 600, mb: 2 }}>
                  Request Summary
                </Typography>
                <Box sx={{ display: 'grid', gap: 2 }}>
                  <Box>
                    <Typography variant="body2" color="text.secondary">Patient:</Typography>
                    <Typography variant="body1">{formData.patientName} ({formData.patientEmail})</Typography>
                  </Box>
                  <Box>
                    <Typography variant="body2" color="text.secondary">Purpose:</Typography>
                    <Typography variant="body1">{formData.purpose}</Typography>
                  </Box>
                  <Box>
                    <Typography variant="body2" color="text.secondary">Urgency:</Typography>
                    <Chip 
                      label={formData.urgency.toUpperCase()} 
                      size="small"
                      color={
                        formData.urgency === 'emergency' ? 'error' :
                        formData.urgency === 'high' ? 'warning' :
                        formData.urgency === 'normal' ? 'primary' : 'default'
                      }
                    />
                  </Box>
                  <Box>
                    <Typography variant="body2" color="text.secondary">Data Fields:</Typography>
                    <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 0.5, mt: 1 }}>
                      {formData.dataFields.map((field) => (
                        <Chip key={field} label={field} size="small" variant="outlined" />
                      ))}
                    </Box>
                  </Box>
                  <Box>
                    <Typography variant="body2" color="text.secondary">Duration:</Typography>
                    <Typography variant="body1">{formData.expiryDays} days</Typography>
                  </Box>
                  {formData.description && (
                    <Box>
                      <Typography variant="body2" color="text.secondary">Description:</Typography>
                      <Typography variant="body1">{formData.description}</Typography>
                    </Box>
                  )}
                </Box>
              </CardContent>
            </Card>

            <Alert severity="info">
              This consent request will be sent to the patient for approval. They will receive a notification and can review all details before making a decision.
            </Alert>
          </Box>
        );

      default:
        return null;
    }
  };

  return (
    <Dialog open={open} onClose={onClose} maxWidth="md" fullWidth>
      <DialogTitle>
        <Typography variant="h5" sx={{ fontWeight: 700 }}>
          Create Consent Request
        </Typography>
        <Typography variant="body2" color="text.secondary">
          Request patient consent for data access
        </Typography>
      </DialogTitle>

      <DialogContent>
        <Box sx={{ mt: 2 }}>
          <Stepper activeStep={activeStep} sx={{ mb: 4 }}>
            {steps.map((label) => (
              <Step key={label}>
                <StepLabel>{label}</StepLabel>
              </Step>
            ))}
          </Stepper>

          <motion.div
            key={activeStep}
            initial={{ opacity: 0, x: 20 }}
            animate={{ opacity: 1, x: 0 }}
            transition={{ duration: 0.3 }}
          >
            {renderStepContent(activeStep)}
          </motion.div>
        </Box>
      </DialogContent>

      <DialogActions sx={{ p: 3, gap: 1 }}>
        <Button onClick={onClose} color="inherit">
          Cancel
        </Button>
        {activeStep > 0 && (
          <Button onClick={handleBack}>
            Back
          </Button>
        )}
        {activeStep < steps.length - 1 ? (
          <Button 
            onClick={handleNext} 
            variant="contained"
            disabled={
              (activeStep === 0 && (!formData.patientName || !formData.patientEmail)) ||
              (activeStep === 1 && (!formData.purpose || formData.dataFields.length === 0))
            }
          >
            Next
          </Button>
        ) : (
          <Button 
            onClick={handleSubmit} 
            variant="contained"
            startIcon={<SendIcon />}
            sx={{
              background: 'linear-gradient(135deg, #2a9d8f 0%, #264653 100%)',
              '&:hover': {
                background: 'linear-gradient(135deg, #264653 0%, #1d3557 100%)',
              }
            }}
          >
            Send Request
          </Button>
        )}
      </DialogActions>
    </Dialog>
  );
};

export default ConsentRequestForm;