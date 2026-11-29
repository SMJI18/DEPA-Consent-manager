import React, { useState } from "react";
import {
  Box,
  Card,
  Typography,
  Chip,
  Button,
  Stack,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  Tabs,
  Tab,
} from "@mui/material";
import { approveOrganization, rejectOrganization, fetchOrganizationsByStatus } from "../api";
import toast from "react-hot-toast";

export default function OrganizationApprovals({ organizations, onRefresh }) {
  const [actionOrg, setActionOrg] = useState(null);
  const [actionType, setActionType] = useState(null);
  const [note, setNote] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [statusFilter, setStatusFilter] = useState(0); // 0 = pending, 1 = approved, 2 = rejected
  const [allOrganizations, setAllOrganizations] = useState({
    pending: organizations,
    approved: [],
    rejected: []
  });

  const statusOptions = ["pending", "approved", "rejected"];
  const currentStatus = statusOptions[statusFilter];

  React.useEffect(() => {
    loadOrganizations(currentStatus);
  }, [statusFilter]);

  const loadOrganizations = async (status) => {
    try {
      const response = await fetchOrganizationsByStatus(status);
      setAllOrganizations(prev => ({
        ...prev,
        [status]: response.data || []
      }));
    } catch (error) {
      console.error(`Failed to load ${status} organizations:`, error);
    }
  };

  const openDialog = (org, type) => {
    setActionOrg(org);
    setActionType(type);
    setNote("");
  };

  const handleSubmit = async () => {
    if (!actionOrg || !actionType) return;
    setSubmitting(true);
    try {
      if (actionType === "approve") {
        await approveOrganization(actionOrg.id, note);
        toast.success("Organization approved");
      } else {
        await rejectOrganization(actionOrg.id, note);
        toast.success("Organization rejected");
      }
      
      // Refresh all status lists
      await Promise.all([
        loadOrganizations("pending"),
        loadOrganizations("approved"),
        loadOrganizations("rejected")
      ]);
      
      onRefresh();
      setActionOrg(null);
      setActionType(null);
      setNote("");
    } catch (error) {
      toast.error(error.response?.data?.error || "Action failed");
    } finally {
      setSubmitting(false);
    }
  };

  const currentOrganizations = allOrganizations[currentStatus] || [];

  return (
    <>
      <Card sx={{ mb: 3, borderRadius: 3 }}>
        <Tabs
          value={statusFilter}
          onChange={(e, v) => setStatusFilter(v)}
          sx={{
            "& .MuiTab-root": {
              textTransform: "none",
              fontWeight: 600,
              fontSize: "0.875rem",
              minHeight: 48,
            },
          }}
        >
          <Tab label={`Pending (${allOrganizations.pending.length})`} />
          <Tab label={`Approved (${allOrganizations.approved.length})`} />
          <Tab label={`Rejected (${allOrganizations.rejected.length})`} />
        </Tabs>
      </Card>

      {!currentOrganizations.length ? (
        <Card
          sx={{
            p: 6,
            textAlign: "center",
            borderRadius: 3,
            border: "1px dashed rgba(99, 102, 241, 0.4)",
          }}
        >
          <Typography variant="h6" sx={{ mb: 1 }}>
            No {currentStatus} organizations
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {currentStatus === "pending" 
              ? "New institution signup requests will show up here."
              : `No ${currentStatus} organizations found.`}
          </Typography>
        </Card>
      ) : (
        <Stack spacing={2}>
          {currentOrganizations.map((org) => (
            <Card key={org.id} sx={{ p: 3, borderRadius: 3 }}>
              <Box
                sx={{
                  display: "flex",
                  justifyContent: "space-between",
                  flexWrap: "wrap",
                  gap: 2,
                }}
              >
                <Box>
                  <Typography variant="h6" sx={{ fontWeight: 600 }}>
                    {org.name}
                  </Typography>
                  <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
                    Contact: {org.contact_email || "N/A"} · {org.contact_phone || "N/A"}
                  </Typography>
                  <Box sx={{ mt: 1, display: "flex", gap: 1, flexWrap: "wrap" }}>
                    <Chip
                      label={`Status: ${org.status}`}
                      size="small"
                      color={
                        org.status === "approved" ? "success" :
                        org.status === "rejected" ? "error" : "warning"
                      }
                      variant="outlined"
                    />
                    <Chip
                      label={`Date: ${new Date(org.created_at).toLocaleDateString()}`}
                      size="small"
                      variant="outlined"
                    />
                    {org.review_note && (
                      <Chip
                        label={`Note: ${org.review_note}`}
                        size="small"
                        variant="outlined"
                        color="info"
                      />
                    )}
                  </Box>
                </Box>
                {currentStatus === "pending" && (
                  <Stack direction="row" spacing={1}>
                    <Button
                      variant="outlined"
                      color="warning"
                      onClick={() => openDialog(org, "reject")}
                    >
                      Reject
                    </Button>
                    <Button
                      variant="contained"
                      color="primary"
                      onClick={() => openDialog(org, "approve")}
                    >
                      Approve
                    </Button>
                  </Stack>
                )}
              </Box>
            </Card>
          ))}
        </Stack>
      )}

      <Dialog
        open={Boolean(actionOrg)}
        onClose={() => {
          if (submitting) return;
          setActionOrg(null);
          setActionType(null);
        }}
        maxWidth="sm"
        fullWidth
      >
        <DialogTitle>
          {actionType === "approve" ? "Approve Organization" : "Reject Organization"}
        </DialogTitle>
        <DialogContent dividers>
          <Typography variant="body2" sx={{ mb: 2 }}>
            {actionOrg?.name}
          </Typography>
          <TextField
            label="Optional note"
            fullWidth
            multiline
            minRows={3}
            value={note}
            onChange={(e) => setNote(e.target.value)}
          />
        </DialogContent>
        <DialogActions>
          <Button
            onClick={() => {
              if (submitting) return;
              setActionOrg(null);
              setActionType(null);
            }}
          >
            Cancel
          </Button>
          <Button
            variant="contained"
            color={actionType === "approve" ? "primary" : "warning"}
            onClick={handleSubmit}
            disabled={submitting}
          >
            {submitting ? "Processing..." : actionType === "approve" ? "Approve" : "Reject"}
          </Button>
        </DialogActions>
      </Dialog>
    </>
  );
}

