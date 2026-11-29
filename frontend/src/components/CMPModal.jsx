import React, { useEffect, useState } from "react";
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Button,
  FormGroup,
  FormControlLabel,
  Checkbox,
  Typography,
  Box,
  CircularProgress,
} from "@mui/material";
import toast from "react-hot-toast";
import { fetchCMPConfig, createConsent } from "../api";

export default function CMPModal({ open, onClose }) {
  const [loading, setLoading] = useState(false);
  const [config, setConfig] = useState(null);
  const [selectedPurposes, setSelectedPurposes] = useState({});

  useEffect(() => {
    if (!open) return;
    setLoading(true);
    fetchCMPConfig()
      .then((res) => {
        setConfig(res);
        const sel = {};
        (res?.purposes || []).forEach((p) => (sel[p.name] = false));
        setSelectedPurposes(sel);
      })
      .catch((err) => {
        toast.error("Failed to load CMP config");
        console.error(err);
      })
      .finally(() => setLoading(false));
  }, [open]);

  const togglePurpose = (name) => {
    setSelectedPurposes((s) => ({ ...s, [name]: !s[name] }));
  };

  const handleSave = async () => {
    const purposes = Object.keys(selectedPurposes).filter((k) => selectedPurposes[k]);
    const vendors = (config?.vendors || []).map((v) => v.name);
    const payload = {
      user_id: localStorage.getItem("userId") || "",
      purposes,
      vendors,
      policy_version: "1.0",
      tc_string: "",
    };
    try {
      setLoading(true);
      await createConsent(payload);
      toast.success("Consent saved");
      onClose();
    } catch (e) {
      console.error(e);
      toast.error("Failed to save consent");
    } finally {
      setLoading(false);
    }
  };

  return (
    <Dialog open={open} onClose={onClose} fullWidth maxWidth="sm">
      <DialogTitle>Manage your consent</DialogTitle>
      <DialogContent>
        {loading && (
          <Box display="flex" justifyContent="center" my={4}>
            <CircularProgress />
          </Box>
        )}
        {!loading && config && (
          <Box>
            <Typography variant="subtitle1" gutterBottom>
              Purposes
            </Typography>
            <FormGroup>
              {(config.purposes || []).map((p) => (
                <FormControlLabel
                  key={p.id}
                  control={
                    <Checkbox
                      checked={!!selectedPurposes[p.name]}
                      onChange={() => togglePurpose(p.name)}
                    />
                  }
                  label={
                    <Box>
                      <strong>{p.name}</strong>
                      <Typography variant="caption" display="block">
                        {p.description}
                      </Typography>
                    </Box>
                  }
                />
              ))}
            </FormGroup>

            <Box mt={3}>
              <Typography variant="subtitle1" gutterBottom>
                Vendors
              </Typography>
              {(config.vendors || []).slice(0, 10).map((v) => (
                <Typography key={v.id} variant="body2">
                  {v.name}
                </Typography>
              ))}
              {config.vendors && config.vendors.length > 10 && (
                <Typography variant="caption">And more...</Typography>
              )}
            </Box>
          </Box>
        )}
        {!loading && !config && (
          <Typography color="text.secondary">No CMP configuration available.</Typography>
        )}
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose}>Cancel</Button>
        <Button variant="contained" onClick={handleSave} disabled={loading}>
          Save
        </Button>
      </DialogActions>
    </Dialog>
  );
}
