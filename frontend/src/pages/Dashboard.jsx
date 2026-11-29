import React, { useEffect, useState } from "react";
import {
  Box,
  Typography,
  CircularProgress,
  Alert,
  Grid,
  Card,
  CardContent,
  Chip,
  Tabs,
  Tab,
} from "@mui/material";
import ConsentCard from "../components/ConsentCard";
import DetailedConsentDialog from "../components/DetailedConsentDialog";
import PendingConsentRequests from "../components/PendingConsentRequests";
import { fetchConsents, revokeConsent } from "../api";
import { useAuth } from "../contexts/AuthContext";
import { motion } from "framer-motion";
import {
  Dashboard as DashboardIcon,
  CheckCircle as CheckIcon,
  Cancel as CancelIcon,
  Schedule as ScheduleIcon,
  Notifications as NotificationsIcon,
} from "@mui/icons-material";

// Role-based mock data
const getRoleBasedConsents = (userType, userId) => {
  // End user (Rajesh Sharma) - only his personal consents
  const endUserConsents = [
    {
      id: "consent_001",
      organization: "Apollo Hospitals Delhi",
      purpose: "Medical Treatment",
      status: "granted",
      granted_at: "2024-01-15T10:30:00Z",
      expires_at: "2025-01-15T10:30:00Z",
      last_modified: "2024-01-15T10:30:00Z",
      category: "healthcare",
      data_details: {
        "Full Name": "Rajesh Kumar Sharma",
        "Date of Birth": "1985-03-15",
        "Phone Number": "+91-9876543210",
        "Email Address": "rajesh.sharma@email.com",
        "Aadhar Number": "1234-5678-9012",
        "Medical History": "Diabetes, Hypertension",
        "Blood Group": "B+",
        "Emergency Contact": "+91-9876543211"
      }
    },
    {
      id: "consent_002", 
      organization: "IIT Delhi",
      purpose: "Academic Records",
      status: "granted",
      granted_at: "2024-02-01T14:20:00Z",
      expires_at: "2024-02-15T14:20:00Z", // Expiring soon
      last_modified: "2024-02-01T14:20:00Z",
      category: "education",
      data_details: {
        "Full Name": "Rajesh Kumar Sharma",
        "Student ID": "2021CS10123",
        "Email Address": "rajesh.sharma@email.com",
        "Phone Number": "+91-9876543210",
        "Academic Performance": "CGPA: 8.5/10",
        "Course Details": "B.Tech Computer Science",
        "Semester": "6th Semester",
        "Address": "123 Main Street, Delhi"
      }
    },
    {
      id: "consent_003",
      organization: "AIIMS New Delhi", 
      purpose: "Research Study",
      status: "granted",
      granted_at: "2024-01-10T09:15:00Z",
      expires_at: "2024-01-05T09:15:00Z", // Already expired
      last_modified: "2024-01-10T09:15:00Z",
      category: "healthcare",
      data_details: {
        "Full Name": "Rajesh Kumar Sharma",
        "Age": "39",
        "Medical Condition": "Diabetes Type 2",
        "Treatment Response": "Positive"
      }
    }
  ];

  // Institution admin (Apollo Hospitals) - only their institution's consents
  const apolloHospitalConsents = [
    {
      id: "inst_consent_001",
      organization: "Apollo Hospitals Delhi",
      user: "Priya Sharma",
      purpose: "Emergency Treatment",
      status: "granted",
      granted_at: "2024-01-20T11:30:00Z",
      expires_at: "2025-01-20T11:30:00Z",
      last_modified: "2024-01-20T11:30:00Z",
      category: "healthcare",
      data_details: {
        "Full Name": "Priya Sharma",
        "Date of Birth": "1990-07-22",
        "Phone Number": "+91-9876543220",
        "Blood Group": "A+",
        "Allergies": "Penicillin",
        "Insurance Details": "Star Health Policy"
      }
    },
    {
      id: "inst_consent_002",
      organization: "Apollo Hospitals Delhi", 
      user: "Amit Kumar",
      purpose: "Routine Checkup",
      status: "granted",
      granted_at: "2024-02-05T09:45:00Z",
      expires_at: "2024-02-10T09:45:00Z", // Expiring soon
      last_modified: "2024-02-05T09:45:00Z",
      category: "healthcare",
      data_details: {
        "Full Name": "Amit Kumar",
        "Date of Birth": "1988-12-10",
        "Phone Number": "+91-9876543230",
        "Blood Group": "O+",
        "Medical History": "No significant history"
      }
    },
    {
      id: "inst_consent_003",
      organization: "Apollo Hospitals Delhi",
      user: "Sunita Devi", 
      purpose: "Specialist Consultation",
      status: "revoked",
      granted_at: "2024-01-25T15:20:00Z",
      expires_at: "2025-01-25T15:20:00Z",
      revoked_at: "2024-03-10T10:30:00Z",
      last_modified: "2024-03-10T10:30:00Z",
      category: "healthcare",
      data_details: {
        "Full Name": "Sunita Devi",
        "Age": "45",
        "Condition": "Cardiac consultation"
      }
    }
  ];

  // System admin sees all institutions' data
  const allInstitutionsConsents = [
    ...endUserConsents,
    ...apolloHospitalConsents,
    {
      id: "sys_consent_001",
      organization: "AIIMS New Delhi",
      user: "Dr. Vikram Singh",
      purpose: "Research Collaboration",
      status: "granted", 
      granted_at: "2024-01-01T00:00:00Z",
      expires_at: "2025-01-01T00:00:00Z",
      last_modified: "2024-01-01T00:00:00Z",
      category: "healthcare",
      data_details: {
        "Full Name": "Dr. Vikram Singh",
        "Department": "Cardiology",
        "Research Area": "Heart Disease Prevention",
        "Publications": "25+ Research Papers"
      }
    },
    {
      id: "sys_consent_002",
      organization: "IIT Delhi",
      user: "Prof. Anita Gupta",
      purpose: "Academic Data Sharing",
      status: "granted",
      granted_at: "2024-02-15T10:00:00Z",
      expires_at: "2025-02-15T10:00:00Z",
      last_modified: "2024-02-15T10:00:00Z",
      category: "education",
      data_details: {
        "Full Name": "Prof. Anita Gupta",
        "Department": "Computer Science",
        "Course Load": "Advanced Algorithms, Machine Learning",
        "Student Count": "150+ Students"
      }
    },
    {
      id: "sys_consent_003",
      organization: "Max Healthcare",
      user: "Ravi Patel",
      purpose: "Insurance Claims",
      status: "granted",
      granted_at: "2024-01-30T14:30:00Z",
      expires_at: "2024-01-31T14:30:00Z", // Expired
      last_modified: "2024-01-30T14:30:00Z",
      category: "financial",
      data_details: {
        "Full Name": "Ravi Patel",
        "Policy Number": "MAX-2024-789",
        "Claim Amount": "₹2,50,000"
      }
    }
  ];

  switch (userType) {
    case 'end_user':
      return endUserConsents;
    case 'institution_admin':
      // Institution admin only sees their own institution's consents
      return apolloHospitalConsents;
    case 'system_admin':
      // System admin sees all institutions' data
      return allInstitutionsConsents;
    default:
      return endUserConsents;
  }
};

export default function Dashboard() {
  const [consents, setConsents] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [detailDialogOpen, setDetailDialogOpen] = useState(false);
  const [selectedConsent, setSelectedConsent] = useState(null);
  const [activeTab, setActiveTab] = useState(0);
  const { user } = useAuth();
  const userId = user?.id || "demo-user";

  useEffect(() => {
    const load = async () => {
      try {
        // Always use role-based mock data for proper filtering
        console.log("Dashboard: Loading data for user type:", user?.type);
        const roleBasedConsents = getRoleBasedConsents(user?.type || 'end_user', userId);
        console.log("Dashboard: Role-based consents:", roleBasedConsents.length, "items");
        setConsents(roleBasedConsents);
      } catch {
        setError("Failed to load consents");
      }
      setLoading(false);
    };
    load();
  }, [userId, user?.type]);

  const handleRevoke = async (id, action = 'revoke') => {
    if (action === 'details') {
      // Open detailed consent management dialog
      const consent = consents.find(c => c.id === id);
      setSelectedConsent(consent);
      setDetailDialogOpen(true);
      return;
    }

    // Check if user has permission to revoke consents
    const canRevoke = user?.type === 'end_user' || user?.type === 'system_admin';
    
    if (!canRevoke) {
      // Institution admins cannot revoke consents - they can only view
      console.log('Institution admins cannot revoke consents');
      return;
    }

    try {
      await revokeConsent(id);
      setConsents((p) =>
        p.map((c) => (c.id === id ? { ...c, status: "revoked", revoked_at: new Date().toISOString() } : c))
      );
    } catch {
      // For demo purposes, update locally even if API fails
      setConsents((p) =>
        p.map((c) => (c.id === id ? { ...c, status: "revoked", revoked_at: new Date().toISOString() } : c))
      );
    }
  };

  const handleUpdateConsent = async (id, status, revokedFields = []) => {
    try {
      if (status === 'revoked') {
        await revokeConsent(id);
        setConsents((p) =>
          p.map((c) => (c.id === id ? { ...c, status: "revoked", revoked_at: new Date().toISOString() } : c))
        );
      } else if (status === 'partial') {
        // Handle partial revocation - in a real app, this would update specific fields
        console.log(`Partially revoking fields for ${id}:`, revokedFields);
        // For demo purposes, we'll just show which fields were revoked
        setConsents((p) =>
          p.map((c) => {
            if (c.id === id) {
              const updatedDataDetails = { ...c.data_details };
              revokedFields.forEach(field => {
                delete updatedDataDetails[field];
              });
              return { 
                ...c, 
                data_details: updatedDataDetails,
                status: Object.keys(updatedDataDetails).length === 0 ? "revoked" : "active"
              };
            }
            return c;
          })
        );
      }
    } catch {
      // For demo purposes, update locally even if API fails
      if (status === 'revoked') {
        setConsents((p) =>
          p.map((c) => (c.id === id ? { ...c, status: "revoked", revoked_at: new Date().toISOString() } : c))
        );
      }
    }
  };

  // Calculate statistics with expiry handling
  const now = new Date();
  const activeConsents = consents.filter((c) => {
    const isGranted = c.status === "granted" || c.status === "active";
    const isNotExpired = !c.expires_at || new Date(c.expires_at) > now;
    return isGranted && isNotExpired;
  }).length;
  
  const expiredConsents = consents.filter((c) => {
    const isGranted = c.status === "granted" || c.status === "active";
    const isExpired = c.expires_at && new Date(c.expires_at) <= now;
    return isGranted && isExpired;
  }).length;
  
  const revokedConsents = consents.filter((c) => c.status === "revoked").length;

  // Role-based dashboard title and description
  const getDashboardInfo = () => {
    switch (user?.type) {
      case 'end_user':
        return {
          title: 'My Dashboard',
          description: 'Manage your personal consent preferences and data sharing'
        };
      case 'institution_admin':
        return {
          title: 'Institution Dashboard', 
          description: 'Manage consents for your institution and monitor user permissions'
        };
      case 'system_admin':
        return {
          title: 'System Dashboard',
          description: 'Monitor platform-wide consent management and system analytics'
        };
      default:
        return {
          title: 'Dashboard',
          description: 'Manage your consents and data sharing preferences'
        };
    }
  };

  const dashboardInfo = getDashboardInfo();

  if (loading) {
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
      </Box>
    );
  }

  if (error) {
    return (
      <Alert severity="error" sx={{ borderRadius: 2 }}>
        {error}
      </Alert>
    );
  }

  return (
    <Box>
      <Box sx={{ mb: 4 }}>
        <Box sx={{ display: "flex", alignItems: "center", gap: 2, mb: 3 }}>
          <Box
            sx={{
              width: 48,
              height: 48,
              borderRadius: 2,
              background: user?.type === 'system_admin' 
                ? "linear-gradient(135deg, #8b1538 0%, #dc2626 100%)"
                : user?.type === 'institution_admin'
                ? "linear-gradient(135deg, #d4af37 0%, #f4a261 100%)"
                : "linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%)",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <DashboardIcon sx={{ color: "white", fontSize: 28 }} />
          </Box>
          <Box>
            <Typography variant="h4" sx={{ fontWeight: 700, mb: 0.5 }}>
              {dashboardInfo.title}
            </Typography>
            <Typography variant="body2" color="text.secondary">
              {dashboardInfo.description}
            </Typography>
            <Chip 
              label={user?.type?.replace('_', ' ').replace(/\b\w/g, l => l.toUpperCase()) || 'User'}
              size="small"
              sx={{ mt: 1 }}
              color={
                user?.type === 'system_admin' ? 'error' :
                user?.type === 'institution_admin' ? 'warning' : 'primary'
              }
            />
          </Box>
        </Box>

        <Grid container spacing={3} sx={{ mb: 4 }}>
          <Grid item xs={12} sm={6} md={3}>
            <motion.div
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.5 }}
            >
              <Card
                sx={{
                  background: "linear-gradient(135deg, #667eea 0%, #764ba2 100%)",
                  color: "white",
                  borderRadius: 3,
                }}
              >
                <CardContent>
                  <Box sx={{ display: "flex", alignItems: "center", gap: 2 }}>
                    <Box
                      sx={{
                        width: 56,
                        height: 56,
                        borderRadius: 2,
                        background: "rgba(255, 255, 255, 0.2)",
                        display: "flex",
                        alignItems: "center",
                        justifyContent: "center",
                      }}
                    >
                      <CheckIcon sx={{ fontSize: 32 }} />
                    </Box>
                    <Box>
                      <Typography variant="h3" sx={{ fontWeight: 700 }}>
                        {activeConsents}
                      </Typography>
                      <Typography variant="body2" sx={{ opacity: 0.9 }}>
                        Active Consents
                      </Typography>
                    </Box>
                  </Box>
                </CardContent>
              </Card>
            </motion.div>
          </Grid>
          <Grid item xs={12} sm={6} md={3}>
            <motion.div
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.5, delay: 0.1 }}
            >
              <Card
                sx={{
                  background: "linear-gradient(135deg, #f093fb 0%, #f5576c 100%)",
                  color: "white",
                  borderRadius: 3,
                }}
              >
                <CardContent>
                  <Box sx={{ display: "flex", alignItems: "center", gap: 2 }}>
                    <Box
                      sx={{
                        width: 56,
                        height: 56,
                        borderRadius: 2,
                        background: "rgba(255, 255, 255, 0.2)",
                        display: "flex",
                        alignItems: "center",
                        justifyContent: "center",
                      }}
                    >
                      <CancelIcon sx={{ fontSize: 32 }} />
                    </Box>
                    <Box>
                      <Typography variant="h3" sx={{ fontWeight: 700 }}>
                        {revokedConsents}
                      </Typography>
                      <Typography variant="body2" sx={{ opacity: 0.9 }}>
                        Revoked Consents
                      </Typography>
                    </Box>
                  </Box>
                </CardContent>
              </Card>
            </motion.div>
          </Grid>
          <Grid item xs={12} sm={6} md={3}>
            <motion.div
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.5, delay: 0.2 }}
            >
              <Card
                sx={{
                  background: "linear-gradient(135deg, #f59e0b 0%, #d97706 100%)",
                  color: "white",
                  borderRadius: 3,
                }}
              >
                <CardContent>
                  <Box sx={{ display: "flex", alignItems: "center", gap: 2 }}>
                    <Box
                      sx={{
                        width: 56,
                        height: 56,
                        borderRadius: 2,
                        background: "rgba(255, 255, 255, 0.2)",
                        display: "flex",
                        alignItems: "center",
                        justifyContent: "center",
                      }}
                    >
                      <ScheduleIcon sx={{ fontSize: 32 }} />
                    </Box>
                    <Box>
                      <Typography variant="h3" sx={{ fontWeight: 700 }}>
                        {expiredConsents}
                      </Typography>
                      <Typography variant="body2" sx={{ opacity: 0.9 }}>
                        Expired Consents
                      </Typography>
                    </Box>
                  </Box>
                </CardContent>
              </Card>
            </motion.div>
          </Grid>
          <Grid item xs={12} sm={6} md={3}>
            <motion.div
              initial={{ opacity: 0, y: 20 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.5, delay: 0.3 }}
            >
              <Card
                sx={{
                  background: "linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)",
                  color: "white",
                  borderRadius: 3,
                }}
              >
                <CardContent>
                  <Box sx={{ display: "flex", alignItems: "center", gap: 2 }}>
                    <Box
                      sx={{
                        width: 56,
                        height: 56,
                        borderRadius: 2,
                        background: "rgba(255, 255, 255, 0.2)",
                        display: "flex",
                        alignItems: "center",
                        justifyContent: "center",
                      }}
                    >
                      <DashboardIcon sx={{ fontSize: 32 }} />
                    </Box>
                    <Box>
                      <Typography variant="h3" sx={{ fontWeight: 700 }}>
                        {consents.length}
                      </Typography>
                      <Typography variant="body2" sx={{ opacity: 0.9 }}>
                        Total Consents
                      </Typography>
                    </Box>
                  </Box>
                </CardContent>
              </Card>
            </motion.div>
          </Grid>
        </Grid>
      </Box>

      <Box>
        {/* Tabs for End Users to show Pending Requests */}
        {user?.type === 'end_user' && (
          <Box sx={{ mb: 3 }}>
            <Tabs 
              value={activeTab} 
              onChange={(e, newValue) => setActiveTab(newValue)}
              sx={{ borderBottom: 1, borderColor: 'divider' }}
            >
              <Tab 
                label="My Consents" 
                icon={<DashboardIcon />} 
                iconPosition="start"
              />
              <Tab 
                label="Pending Requests" 
                icon={<NotificationsIcon />} 
                iconPosition="start"
              />
            </Tabs>
          </Box>
        )}

        {/* Content based on active tab */}
        {user?.type === 'end_user' && activeTab === 1 ? (
          <PendingConsentRequests />
        ) : (
          <>
            <Typography variant="h5" sx={{ fontWeight: 600, mb: 3 }}>
              {user?.type === 'end_user' ? 'Your Consents' : 
               user?.type === 'institution_admin' ? 'Institution Consents' :
               'System Consents'}
            </Typography>
            {consents.length === 0 ? (
              <Card
                sx={{
                  p: 6,
                  textAlign: "center",
                  background: "linear-gradient(135deg, #f8fafc 0%, #ffffff 100%)",
                  borderRadius: 3,
                }}
              >
                <DashboardIcon sx={{ fontSize: 64, color: 'text.secondary', mb: 2 }} />
                <Typography variant="h6" color="text.secondary" sx={{ mb: 1 }}>
                  No consents found
                </Typography>
                <Typography variant="body2" color="text.secondary">
                  {user?.type === 'end_user' ? "You haven't granted any consents yet." :
                   user?.type === 'institution_admin' ? "No consents found for your institution." :
                   "No system consents available."}
                </Typography>
              </Card>
            ) : (
              <Grid container spacing={3}>
                {consents.map((c, index) => (
                  <Grid item xs={12} md={6} key={c.id}>
                    <motion.div
                      initial={{ opacity: 0, y: 20 }}
                      animate={{ opacity: 1, y: 0 }}
                      transition={{ duration: 0.5, delay: index * 0.1 }}
                    >
                      <ConsentCard 
                        consent={c} 
                        onRevoke={user?.type === 'institution_admin' ? null : handleRevoke}
                        userType={user?.type}
                      />
                    </motion.div>
                  </Grid>
                ))}
              </Grid>
            )}
          </>
        )}
      </Box>

      <DetailedConsentDialog
        open={detailDialogOpen}
        onClose={() => setDetailDialogOpen(false)}
        consent={selectedConsent}
        onUpdateConsent={handleUpdateConsent}
      />
    </Box>
  );
}
