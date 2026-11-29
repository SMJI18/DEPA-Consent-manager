import React, { useState } from 'react';
import { Drawer, Box, Typography, TextField, Button } from '@mui/material';

const CreateAttributeDrawer = ({ open, onClose, onCreate }) => {
  const [formData, setFormData] = useState({
    name: '',
    key: '',
    description: '',
    sensitivity: '',
    category: '',
  });

  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData((prev) => ({ ...prev, [name]: value }));
  };

  const handleSubmit = () => {
    onCreate(formData);
    setFormData({ name: '', key: '', description: '', sensitivity: '', category: '' });
    onClose();
  };

  return (
    <Drawer anchor="right" open={open} onClose={onClose}>
      <Box sx={{ width: 300, p: 2 }}>
        <Typography variant="h6" gutterBottom>
          Create Attribute
        </Typography>
        <TextField
          label="Name"
          name="name"
          value={formData.name}
          onChange={handleChange}
          fullWidth
          margin="normal"
        />
        <TextField
          label="Key"
          name="key"
          value={formData.key}
          onChange={handleChange}
          fullWidth
          margin="normal"
        />
        <TextField
          label="Description"
          name="description"
          value={formData.description}
          onChange={handleChange}
          fullWidth
          margin="normal"
        />
        <TextField
          label="Sensitivity"
          name="sensitivity"
          value={formData.sensitivity}
          onChange={handleChange}
          fullWidth
          margin="normal"
        />
        <TextField
          label="Category"
          name="category"
          value={formData.category}
          onChange={handleChange}
          fullWidth
          margin="normal"
        />
        <Button
          variant="contained"
          color="primary"
          onClick={handleSubmit}
          sx={{ mt: 2 }}
        >
          Create
        </Button>
      </Box>
    </Drawer>
  );
};

export default CreateAttributeDrawer;