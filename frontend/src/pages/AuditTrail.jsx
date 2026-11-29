import React, { useEffect, useState } from "react";
import {
  Box,
  Typography,
  Card,
  CardContent,
  CircularProgress,
  Alert,
  TextField,
  Button,
  Chip,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Paper,
  IconButton,
  Menu,
  MenuItem,
  InputAdornment,
} from "@mui/material";
import {
  History as HistoryIcon,
  Search as SearchIcon,
  Download as DownloadIcon,
  FilterList as FilterIcon,
  MoreVert as MoreVertIcon,
} from "@mui/icons-material";
import { motion } from "framer-motion";
import { format } from "date-fns";
import api from "../api";
import { useAuth } from "../contexts/AuthContext";

// Role-based audit logs
const getRoleBasedAuditLogs = (userType) => {
  const endUserLogs = [
    {
      id: "audit_001",
      action_type: "create",
      user_id: "rajesh.sharma",
      resource_type: "consent",
      resource_id: "consent_001",
      details: "Created consent for medical treatment at Apollo Hospitals",
      timestamp: "2024-01-04T17:00:00Z",
      ip_address: "192.168.1.100"
    },
    {
      id: "audit_002",
      action_type: "revoke",
      user_id: "rajesh.sharma",
      resource_type: "consent",
      resource_id: "consent_003",
      details: "Revoked consent for marketing data",
      timestamp: "2024-01-03T17:00:00Z",
      ip_address: "192.168.1.100"
    },
    {
      id: "audit_003",
      action_type: "login",
      user_id: "rajesh.sharma",
      resource_type: "user",
      resource_id: "user_001",
      details: "User logged into the system",
      timestamp: "2024-01-04T16:30:00Z",
      ip_address: "192.168.1.100"
    },
    {
      id: "audit_004",
      action_type: "verify",
      user_id: "demo-analytics-client",
      resource_type: "consent",
      resource_id: "consent_001",
      details: "Verified consent for data access",
      timestamp: "2024-01-04T16:00:00Z",
      ip_address: "192.168.1.200"
    }
  ];

  const institutionAdminLogs = [
    {
      id: "audit_101",
      action_type: "create",
      user_id: "admin-user",
      resource_type: "asset",
      resource_id: "asset_001",
      details: "Created new data asset definition",
      timestamp: "2024-01-04T15:30:00Z",
      ip_address: "192.168.1.150"
    },
    {
      id: "audit_102",
      action_type: "verify",
      user_id: "priya.sharma",
      resource_type: "consent",
      resource_id: "inst_consent_001",
      details: "Verified patient consent for emergency treatment",
      timestamp: "2024-01-04T14:20:00Z",
      ip_address: "192.168.1.151"
    },
    {
      id: "audit_103",
      action_type: "create",
      user_id: "amit.kumar",
      resource_type: "consent",
      resource_id: "inst_consent_002",
      details: "Patient granted consent for routine checkup",
      timestamp: "2024-01-04T13:45:00Z",
      ip_address: "192.168.1.152"
    },
    {
      id: "audit_104",
      action_type: "revoke",
      user_id: "sunita.devi",
      resource_type: "consent",
      resource_id: "inst_consent_003",
      details: "Patient revoked consent for specialist consultation",
      timestamp: "2024-01-04T12:30:00Z",
      ip_address: "192.168.1.153"
    }
  ];

  const systemAdminLogs = [
    ...endUserLogs,
    ...institutionAdminLogs,
    {
      id: "audit_201",
      action_type: "create",
      user_id: "system-admin",
      resource_type: "institution",
      resource_id: "apollo_hospitals",
      details: "Approved new institution registration",
      timestamp: "2024-01-04T18:00:00Z",
      ip_address: "192.168.1.1"
    },
    {
      id: "audit_202",
      action_type: "verify",
      user_id: "system-admin",
      resource_type: "compliance",
      resource_id: "hipaa_audit",
      details: "Completed HIPAA compliance verification",
      timestamp: "2024-01-04T17:30:00Z",
      ip_address: "192.168.1.1"
    },
    {
      id: "audit_203",
      action_type: "create",
      user_id: "system-admin",
      resource_type: "policy",
      resource_id: "data_retention_policy",
      details: "Updated system-wide data retention policy",
      timestamp: "2024-01-04T16:45:00Z",
      ip_address: "192.168.1.1"
    }
  ];

  switch (userType) {
    case 'end_user':
      return endUserLogs;
    case 'institution_admin':
      return institutionAdminLogs;
    case 'system_admin':
      return systemAdminLogs;
    default:
      return endUserLogs;
  }
};

const exportToCSV = (data, filename) => {
  if (!data || data.length === 0) return;

  const headers = Object.keys(data[0]).join(",");
  const rows = data.map((row) =>
    Object.values(row)
      .map((val) => (typeof val === "string" ? `"${val}"` : val))
      .join(",")
  );

  const csv = [headers, ...rows].join("\n");
  const blob = new Blob([csv], { type: "text/csv" });
  const url = window.URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  a.click();
  window.URL.revokeObjectURL(url);
};

export default function AuditTrail() {
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [logs, setLogs] = useState([]);
  const [filteredLogs, setFilteredLogs] = useState([]);
  const [searchTerm, setSearchTerm] = useState("");
  const [filterAnchor, setFilterAnchor] = useState(null);
  const [selectedFilter, setSelectedFilter] = useState("all");
  const { user } = useAuth();

  console.log("AuditTrail component rendered", { loading, error, logs: logs.length });

  useEffect(() => {
    const loadAuditLogs = async () => {
      try {
        console.log("Loading audit logs for user type:", user?.type);
        // Use role-based audit logs instead of API
        const roleBasedLogs = getRoleBasedAuditLogs(user?.type || 'end_user');
        
        // Add logout events from localStorage
        const storedLogs = JSON.parse(localStorage.getItem('auditLogs') || '[]');
        const combinedLogs = [...storedLogs, ...roleBasedLogs].sort((a, b) => 
          new Date(b.timestamp) - new Date(a.timestamp)
        );
        
        console.log("Combined audit logs:", combinedLogs);
        setLogs(combinedLogs);
        setFilteredLogs(combinedLogs);
      } catch (err) {
        console.error("Audit logs error:", err);
        setError("Failed to load audit logs");
      } finally {
        setLoading(false);
      }
    };

    loadAuditLogs();
  }, [user?.type]);

  useEffect(() => {
    let filtered = logs;

    if (searchTerm) {
      filtered = filtered.filter(
        (log) =>
          JSON.stringify(log).toLowerCase().includes(searchTerm.toLowerCase())
      );
    }

    if (selectedFilter !== "all") {
      filtered = filtered.filter((log) => log.action_type === selectedFilter);
    }

    setFilteredLogs(filtered);
  }, [searchTerm, selectedFilter, logs]);

  const handleExport = () => {
    exportToCSV(filteredLogs, `audit-trail-${Date.now()}.csv`);
  };

  const handleFilterClick = (event) => {
    setFilterAnchor(event.currentTarget);
  };

  const handleFilterClose = () => {
    setFilterAnchor(null);
  };

  const getAuditInfo = () => {
    switch (user?.type) {
      case 'end_user':
        return {
          title: 'My Activity',
          description: 'Your personal activity log and consent history'
        };
      case 'institution_admin':
        return {
          title: 'Institution Audit Trail',
          description: 'Activity log for your institution\'s consent management'
        };
      case 'system_admin':
        return {
          title: 'System Audit Trail',
          description: 'Complete history of all system actions and events'
        };
      default:
        return {
          title: 'Audit Trail',
          description: 'Activity log and event history'
        };
    }
  };

  const auditInfo = getAuditInfo();

  if (loading) {
    console.log("AuditTrail: Showing loading state");
    return (
      <Box
        sx={{
          display: "flex",
          justifyContent: "center",
          alignItems: "center",
          minHeight: "400px",
        }}
      >
        <CircularProgress size={48} />
        <Typography sx={{ ml: 2 }}>Loading audit logs...</Typography>
      </Box>
    );
  }

  if (error) {
    console.log("AuditTrail: Showing error state", error);
    return (
      <Box sx={{ p: 3 }}>
        <Alert severity="error" sx={{ borderRadius: 2 }}>
          {error}
        </Alert>
      </Box>
    );
  }

  // Empty state when no logs
  if (logs.length === 0) {
    return (
      <Box>
        <Box sx={{ display: "flex", alignItems: "center", gap: 2, mb: 4 }}>
          <Box
            sx={{
              width: 56,
              height: 56,
              borderRadius: 2,
              background: user?.type === 'system_admin' 
                ? "linear-gradient(135deg, #dc2626 0%, #b91c1c 100%)"
                : user?.type === 'institution_admin'
                ? "linear-gradient(135deg, #d4af37 0%, #f4a261 100%)"
                : "linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%)",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <HistoryIcon sx={{ color: "white", fontSize: 28 }} />
          </Box>
          <Box>
            <Typography variant="h4" sx={{ fontWeight: 700, mb: 0.5 }}>
              {auditInfo.title}
            </Typography>
            <Typography variant="body2" color="text.secondary">
              {auditInfo.description}
            </Typography>
          </Box>
        </Box>
        
        <Card
          sx={{
            p: 6,
            textAlign: "center",
            background: "linear-gradient(135deg, #f8fafc 0%, #ffffff 100%)",
            borderRadius: 3,
          }}
        >
          <HistoryIcon sx={{ fontSize: 64, color: 'text.secondary', mb: 2 }} />
          <Typography variant="h6" color="text.secondary" sx={{ mb: 1 }}>
            No Activity Records
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {user?.type === 'end_user' ? "Your activity history will appear here as you use the platform." :
             user?.type === 'institution_admin' ? "Institution activity logs will appear here." :
             "System audit logs will appear here as activities occur."}
          </Typography>
        </Card>
      </Box>
    );
  }

  console.log("AuditTrail: Rendering main content", { logs: logs.length, filteredLogs: filteredLogs.length });

  const uniqueActionTypes = [
    ...new Set(logs.map((log) => log.action_type)),
  ].filter(Boolean);

  return (
    <Box>
      <Box
        sx={{
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          mb: 4,
        }}
      >
        <Box sx={{ display: "flex", alignItems: "center", gap: 2 }}>
          <Box
            sx={{
              width: 56,
              height: 56,
              borderRadius: 2,
              background: user?.type === 'system_admin' 
                ? "linear-gradient(135deg, #dc2626 0%, #b91c1c 100%)"
                : user?.type === 'institution_admin'
                ? "linear-gradient(135deg, #d4af37 0%, #f4a261 100%)"
                : "linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%)",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <HistoryIcon sx={{ color: "white", fontSize: 28 }} />
          </Box>
          <Box>
            <Typography variant="h4" sx={{ fontWeight: 700, mb: 0.5 }}>
              {auditInfo.title}
            </Typography>
            <Typography variant="body2" color="text.secondary">
              {auditInfo.description}
            </Typography>
          </Box>
        </Box>
        <Button
          variant="contained"
          startIcon={<DownloadIcon />}
          onClick={handleExport}
          sx={{
            background: "linear-gradient(135deg, #dc2626 0%, #b91c1c 100%)",
            "&:hover": {
              background: "linear-gradient(135deg, #b91c1c 0%, #991b1b 100%)",
            },
          }}
        >
          Export CSV
        </Button>
      </Box>

      <Card sx={{ mb: 3, borderRadius: 3, p: 2 }}>
        <Box sx={{ display: "flex", gap: 2, flexWrap: "wrap" }}>
          <TextField
            placeholder="Search audit logs..."
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
            InputProps={{
              startAdornment: (
                <InputAdornment position="start">
                  <SearchIcon />
                </InputAdornment>
              ),
            }}
            sx={{ flexGrow: 1, minWidth: 250 }}
          />
          <Button
            variant="outlined"
            startIcon={<FilterIcon />}
            onClick={handleFilterClick}
          >
            Filter: {selectedFilter === "all" ? "All" : selectedFilter}
          </Button>
          <Menu
            anchorEl={filterAnchor}
            open={Boolean(filterAnchor)}
            onClose={handleFilterClose}
          >
            <MenuItem
              onClick={() => {
                setSelectedFilter("all");
                handleFilterClose();
              }}
            >
              All Actions
            </MenuItem>
            {uniqueActionTypes.map((type) => (
              <MenuItem
                key={type}
                onClick={() => {
                  setSelectedFilter(type);
                  handleFilterClose();
                }}
              >
                {type.charAt(0).toUpperCase() + type.slice(1)}
              </MenuItem>
            ))}
          </Menu>
        </Box>
      </Card>

      {/* Simple list view instead of complex table */}
      <Card sx={{ borderRadius: 3, overflow: "hidden" }}>
        {filteredLogs.length === 0 ? (
          <Box sx={{ p: 4, textAlign: "center" }}>
            <Typography color="text.secondary">
              No audit logs found
            </Typography>
          </Box>
        ) : (
          <Box sx={{ p: 2 }}>
            {filteredLogs.map((log, index) => (
              <Card
                key={log.id || index}
                sx={{
                  mb: 2,
                  p: 2,
                  borderLeft: `4px solid ${
                    log.action_type === "create" ? "#10b981" :
                    log.action_type === "revoke" ? "#ef4444" :
                    log.action_type === "login" ? "#3b82f6" :
                    log.action_type === "verify" ? "#8b5cf6" :
                    "#6b7280"
                  }`,
                }}
              >
                <Box sx={{ display: "flex", justifyContent: "space-between", alignItems: "flex-start", mb: 1 }}>
                  <Box>
                    <Typography variant="h6" sx={{ fontWeight: 600 }}>
                      {log.action_type?.toUpperCase() || "UNKNOWN"}
                    </Typography>
                    <Typography variant="body2" color="text.secondary">
                      {log.user_id || log.client_id || "System"} • {log.resource_type || "N/A"}
                    </Typography>
                  </Box>
                  <Typography variant="caption" color="text.secondary">
                    {log.timestamp ? new Date(log.timestamp).toLocaleString() : "N/A"}
                  </Typography>
                </Box>
                <Typography variant="body2" sx={{ mb: 1 }}>
                  {log.details || "No details available"}
                </Typography>
                <Typography variant="caption" color="text.secondary">
                  IP: {log.ip_address || "N/A"} • Resource: {log.resource_id || "N/A"}
                </Typography>
              </Card>
            ))}
          </Box>
        )}
      </Card>

      <Box sx={{ mt: 3, display: "flex", gap: 2, flexWrap: "wrap" }}>
        <Chip
          label={`Total: ${logs.length} logs`}
          color="primary"
          variant="outlined"
        />
        <Chip
          label={`Filtered: ${filteredLogs.length} logs`}
          color="secondary"
          variant="outlined"
        />
      </Box>
    </Box>
  );
}

