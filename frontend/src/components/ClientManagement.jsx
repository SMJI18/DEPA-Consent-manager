import React, { useState } from "react";
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Button,
  TextField,
  Box,
  Typography,
  IconButton,
  Tooltip,
  Alert,
  Chip,
  Card,
} from "@mui/material";
import {
  Add as AddIcon,
  Refresh as RefreshIcon,
  ContentCopy as CopyIcon,
  Visibility as VisibilityIcon,
  VisibilityOff as VisibilityOffIcon,
} from "@mui/icons-material";
import { createClient, rotateClientSecret } from "../api";
import toast from "react-hot-toast";

export default function ClientManagement({ clients, onRefresh }) {
  const [open, setOpen] = useState(false);
  const [rotateOpen, setRotateOpen] = useState(false);
  const [selectedClient, setSelectedClient] = useState(null);
  const [newSecret, setNewSecret] = useState("");
  const [showSecret, setShowSecret] = useState(false);
  const [formData, setFormData] = useState({
    name: "",
    description: "",
    redirect_uri: "",
  });
  const [loading, setLoading] = useState(false);

  const handleCreate = async () => {
    setLoading(true);
    try {
      const res = await createClient(formData);
      toast.success("Client created successfully!");
      setOpen(false);
      setFormData({ name: "", description: "", redirect_uri: "" });
      onRefresh();
    } catch (error) {
      toast.error(error.response?.data?.error || "Failed to create client");
    } finally {
      setLoading(false);
    }
  };

  const handleRotate = async () => {
    if (!selectedClient) return;
    setLoading(true);
    try {
      const res = await rotateClientSecret(selectedClient.id || selectedClient.client_id);
      setNewSecret(res.data?.secret || res.data?.new_secret || "Secret rotated");
      toast.success("Client secret rotated successfully!");
      onRefresh();
    } catch (error) {
      toast.error(error.response?.data?.error || "Failed to rotate secret");
    } finally {
      setLoading(false);
    }
  };

  const copyToClipboard = (text) => {
    navigator.clipboard.writeText(text);
    toast.success("Copied to clipboard!");
  };

  return (
    <Box>
      <Box sx={{ display: "flex", justifyContent: "space-between", mb: 3 }}>
        <Typography variant="h6" sx={{ fontWeight: 600 }}>
          Registered Clients ({clients.length})
        </Typography>
        <Button
          variant="contained"
          startIcon={<AddIcon />}
          onClick={() => setOpen(true)}
          sx={{
            background: "linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%)",
            "&:hover": {
              background: "linear-gradient(135deg, #4f46e5 0%, #7c3aed 100%)",
            },
          }}
        >
          Register Client
        </Button>
      </Box>

      <Dialog open={open} onClose={() => setOpen(false)} maxWidth="sm" fullWidth>
        <DialogTitle>Register New Client</DialogTitle>
        <DialogContent>
          <Box sx={{ display: "flex", flexDirection: "column", gap: 2, mt: 1 }}>
            <TextField
              label="Client Name"
              fullWidth
              value={formData.name}
              onChange={(e) =>
                setFormData({ ...formData, name: e.target.value })
              }
              required
            />
            <TextField
              label="Description"
              fullWidth
              multiline
              rows={3}
              value={formData.description}
              onChange={(e) =>
                setFormData({ ...formData, description: e.target.value })
              }
            />
            <TextField
              label="Redirect URI"
              fullWidth
              value={formData.redirect_uri}
              onChange={(e) =>
                setFormData({ ...formData, redirect_uri: e.target.value })
              }
              placeholder="https://example.com/callback"
            />
          </Box>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setOpen(false)}>Cancel</Button>
          <Button
            variant="contained"
            onClick={handleCreate}
            disabled={loading || !formData.name}
          >
            {loading ? "Creating..." : "Create Client"}
          </Button>
        </DialogActions>
      </Dialog>

      <Dialog
        open={rotateOpen}
        onClose={() => {
          setRotateOpen(false);
          setNewSecret("");
        }}
        maxWidth="sm"
        fullWidth
      >
        <DialogTitle>Rotate Client Secret</DialogTitle>
        <DialogContent>
          {selectedClient && (
            <Box sx={{ mt: 2 }}>
              <Typography variant="body2" color="text.secondary" gutterBottom>
                Client: <strong>{selectedClient.name || selectedClient.client_id}</strong>
              </Typography>
              {newSecret ? (
                <Alert severity="success" sx={{ mt: 2 }}>
                  <Typography variant="body2" sx={{ fontWeight: 600, mb: 1 }}>
                    New Secret Generated:
                  </Typography>
                  <Box
                    sx={{
                      display: "flex",
                      alignItems: "center",
                      gap: 1,
                      p: 1,
                      bgcolor: "rgba(0, 0, 0, 0.05)",
                      borderRadius: 1,
                    }}
                  >
                    <Typography
                      variant="body2"
                      sx={{
                        fontFamily: "monospace",
                        flexGrow: 1,
                        wordBreak: "break-all",
                      }}
                    >
                      {showSecret ? newSecret : "•".repeat(20)}
                    </Typography>
                    <IconButton
                      size="small"
                      onClick={() => setShowSecret(!showSecret)}
                    >
                      {showSecret ? <VisibilityOffIcon /> : <VisibilityIcon />}
                    </IconButton>
                    <IconButton
                      size="small"
                      onClick={() => copyToClipboard(newSecret)}
                    >
                      <CopyIcon />
                    </IconButton>
                  </Box>
                  <Typography
                    variant="caption"
                    color="error"
                    sx={{ display: "block", mt: 1 }}
                  >
                    ⚠️ Save this secret now! It won't be shown again.
                  </Typography>
                </Alert>
              ) : (
                <Alert severity="warning" sx={{ mt: 2 }}>
                  This will generate a new secret. The old secret will be invalidated.
                </Alert>
              )}
            </Box>
          )}
        </DialogContent>
        <DialogActions>
          <Button
            onClick={() => {
              setRotateOpen(false);
              setNewSecret("");
            }}
          >
            {newSecret ? "Close" : "Cancel"}
          </Button>
          {!newSecret && (
            <Button
              variant="contained"
              color="warning"
              onClick={handleRotate}
              disabled={loading}
            >
              {loading ? "Rotating..." : "Rotate Secret"}
            </Button>
          )}
        </DialogActions>
      </Dialog>

      {clients.length === 0 ? (
        <Card
          sx={{
            p: 6,
            textAlign: "center",
            background: (theme) =>
              theme.palette.mode === "dark"
                ? "rgba(255, 255, 255, 0.02)"
                : "rgba(0, 0, 0, 0.02)",
            borderRadius: 3,
          }}
        >
          <Typography variant="h6" color="text.secondary" sx={{ mb: 1 }}>
            No clients registered
          </Typography>
          <Typography variant="body2" color="text.secondary">
            Register your first client to get started.
          </Typography>
        </Card>
      ) : (
        <Box sx={{ display: "flex", flexDirection: "column", gap: 2 }}>
          {clients.map((client) => (
            <Card
              key={client.id || client.client_id}
              sx={{
                p: 3,
                borderRadius: 3,
                "&:hover": {
                  boxShadow: 4,
                },
              }}
            >
              <Box
                sx={{
                  display: "flex",
                  justifyContent: "space-between",
                  alignItems: "flex-start",
                }}
              >
                <Box sx={{ flexGrow: 1 }}>
                  <Typography variant="h6" sx={{ fontWeight: 600, mb: 1 }}>
                    {client.name || client.client_id}
                  </Typography>
                  {client.description && (
                    <Typography
                      variant="body2"
                      color="text.secondary"
                      sx={{ mb: 1 }}
                    >
                      {client.description}
                    </Typography>
                  )}
                  <Box sx={{ display: "flex", gap: 1, flexWrap: "wrap", mt: 2 }}>
                    <Chip
                      label={`ID: ${client.client_id || client.id}`}
                      size="small"
                      variant="outlined"
                    />
                    {client.redirect_uri && (
                      <Chip
                        label={`URI: ${client.redirect_uri}`}
                        size="small"
                        variant="outlined"
                      />
                    )}
                    <Chip
                      label={`Created: ${new Date(
                        client.created_at || Date.now()
                      ).toLocaleDateString()}`}
                      size="small"
                      variant="outlined"
                    />
                  </Box>
                </Box>
                <Tooltip title="Rotate Secret">
                  <IconButton
                    onClick={() => {
                      setSelectedClient(client);
                      setRotateOpen(true);
                    }}
                    color="warning"
                  >
                    <RefreshIcon />
                  </IconButton>
                </Tooltip>
              </Box>
            </Card>
          ))}
        </Box>
      )}
    </Box>
  );
}



