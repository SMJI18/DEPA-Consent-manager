import React from 'react';
import { Dialog, DialogTitle, DialogContent, DialogActions, Button, Typography, Chip } from '@mui/material';

function ConsentRequestDialog({ open, onClose, onApprove, onDeny, request }) {
  if (!request) return null;
  return (
    <Dialog open={open} onClose={onClose}>
      <DialogTitle>Consent Request</DialogTitle>
      <DialogContent>
        <Typography>Purpose: <b>{request.purpose}</b></Typography>
        <Typography>Attributes: {request.attributes?.join(', ')}</Typography>
        <Typography>Expires: {request.valid_to ? new Date(request.valid_to).toLocaleString() : 'N/A'}</Typography>
      </DialogContent>
      <DialogActions>
        <Button onClick={onApprove} variant="contained" color="primary">Approve</Button>
        <Button onClick={onDeny} variant="outlined" color="error">Deny</Button>
      </DialogActions>
    </Dialog>
  );
}

export default ConsentRequestDialog;
