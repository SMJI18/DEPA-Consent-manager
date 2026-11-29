import React, { useState, useEffect } from "react";
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Button,
  TextField,
  Box,
} from "@mui/material";
import { createVendor } from "../api";
import toast from "react-hot-toast";

export default function VendorDialog({ open, onClose, onSaved }) {
  const [name, setName] = useState("");
  const [domains, setDomains] = useState("");

  useEffect(() => {
    if (!open) {
      setName("");
      setDomains("");
    }
  }, [open]);

  const handleSave = async () => {
    try {
      const payload = { name, domains: domains.split(",").map(s => s.trim()).filter(Boolean), purposes: [] };
      await createVendor(payload);
      toast.success("Vendor created");
      onSaved && onSaved();
      onClose();
    } catch (e) {
      console.error(e);
      toast.error("Failed to create vendor");
    }
  };

  return (
    <Dialog open={open} onClose={onClose} fullWidth>
      <DialogTitle>Create Vendor</DialogTitle>
      <DialogContent>
        <Box display="flex" flexDirection="column" gap={2} mt={1}>
          <TextField label="Name" value={name} onChange={(e) => setName(e.target.value)} fullWidth />
          <TextField label="Domains (comma separated)" value={domains} onChange={(e) => setDomains(e.target.value)} fullWidth />
        </Box>
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose}>Cancel</Button>
        <Button variant="contained" onClick={handleSave}>Create</Button>
      </DialogActions>
    </Dialog>
  );
}
