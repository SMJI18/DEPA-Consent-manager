import React from 'react';
import { Box, Typography, Paper, Tabs, Tab } from '@mui/material';

function AdminPanel({ tab, setTab, children }) {
  return (
    <Paper sx={{ p: 3, mt: 3 }}>
      <Typography variant="h5" gutterBottom>Admin Panel</Typography>
      <Tabs value={tab} onChange={(_, v) => setTab(v)} sx={{ mb: 2 }}>
        <Tab label="Attributes" />
        <Tab label="Templates" />
        <Tab label="Clients" />
        <Tab label="Analytics" />
      </Tabs>
      <Box>{children}</Box>
    </Paper>
  );
}

export default AdminPanel;
