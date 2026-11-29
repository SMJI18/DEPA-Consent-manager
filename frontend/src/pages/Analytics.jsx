import React, { useEffect, useState } from "react";
import {
  Box,
  Typography,
  Grid,
  Card,
  CardContent,
  CircularProgress,
  Alert,
} from "@mui/material";
import {
  Analytics as AnalyticsIcon,
  TrendingUp as TrendingUpIcon,
  People as PeopleIcon,
  CheckCircle as CheckIcon,
  Cancel as CancelIcon,
} from "@mui/icons-material";
import {
  LineChart,
  Line,
  BarChart,
  Bar,
  PieChart,
  Pie,
  Cell,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
} from "recharts";
import { motion } from "framer-motion";
import { fetchConsents, fetchClients } from "../api";
import { useAuth } from "../contexts/AuthContext";

const COLORS = ["#2a9d8f", "#e76f51", "#f4a261", "#e63946", "#264653"];

// Role-based analytics data
const getRoleBasedAnalytics = (userType) => {
  switch (userType) {
    case 'end_user':
      return {
        totalConsents: 3,
        activeConsents: 2,
        revokedConsents: 1,
        totalClients: 3,
        consentTrend: [
          { date: "Dec 29", active: 0, revoked: 0 },
          { date: "Dec 30", active: 1, revoked: 0 },
          { date: "Dec 31", active: 1, revoked: 0 },
          { date: "Jan 1", active: 2, revoked: 0 },
          { date: "Jan 2", active: 2, revoked: 1 },
          { date: "Jan 3", active: 2, revoked: 1 },
          { date: "Jan 4", active: 2, revoked: 1 },
        ],
        purposeDistribution: [
          { name: "Medical Treatment", value: 1 },
          { name: "Academic Records", value: 1 },
          { name: "Research Study", value: 1 },
        ],
        clientUsage: [
          { name: "Apollo Hospitals", value: 2 },
          { name: "IIT Delhi", value: 1 },
          { name: "AIIMS", value: 1 },
        ],
      };
    
    case 'institution_admin':
      return {
        totalConsents: 3,
        activeConsents: 2,
        revokedConsents: 1,
        totalClients: 3,
        consentTrend: [
          { date: "Dec 29", active: 0, revoked: 0 },
          { date: "Dec 30", active: 1, revoked: 0 },
          { date: "Dec 31", active: 1, revoked: 0 },
          { date: "Jan 1", active: 2, revoked: 0 },
          { date: "Jan 2", active: 2, revoked: 0 },
          { date: "Jan 3", active: 2, revoked: 1 },
          { date: "Jan 4", active: 2, revoked: 1 },
        ],
        purposeDistribution: [
          { name: "Emergency Treatment", value: 1 },
          { name: "Routine Checkup", value: 1 },
          { name: "Specialist Consultation", value: 1 },
        ],
        clientUsage: [
          { name: "Priya Sharma", value: 1 },
          { name: "Amit Kumar", value: 1 },
          { name: "Sunita Devi", value: 1 },
        ],
      };
    
    case 'system_admin':
      return {
        totalConsents: 9,
        activeConsents: 6,
        revokedConsents: 3,
        totalClients: 45,
        consentTrend: [
          { date: "Dec 29", active: 2, revoked: 0 },
          { date: "Dec 30", active: 3, revoked: 0 },
          { date: "Dec 31", active: 4, revoked: 1 },
          { date: "Jan 1", active: 5, revoked: 1 },
          { date: "Jan 2", active: 6, revoked: 2 },
          { date: "Jan 3", active: 6, revoked: 3 },
          { date: "Jan 4", active: 6, revoked: 3 },
        ],
        purposeDistribution: [
          { name: "Medical Treatment", value: 3 },
          { name: "Academic Records", value: 2 },
          { name: "Research", value: 2 },
          { name: "Insurance", value: 1 },
          { name: "Emergency Care", value: 1 },
        ],
        clientUsage: [
          { name: "Apollo Hospitals", value: 3 },
          { name: "AIIMS", value: 2 },
          { name: "IIT Delhi", value: 2 },
          { name: "Max Healthcare", value: 1 },
          { name: "Others", value: 1 },
        ],
      };
    
    default:
      return {
        totalConsents: 0,
        activeConsents: 0,
        revokedConsents: 0,
        totalClients: 0,
        consentTrend: [],
        purposeDistribution: [],
        clientUsage: [],
      };
  }
};

export default function Analytics() {
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [stats, setStats] = useState({
    totalConsents: 0,
    activeConsents: 0,
    revokedConsents: 0,
    totalClients: 0,
    consentTrend: [],
    purposeDistribution: [],
    clientUsage: [],
  });
  const { user } = useAuth();

  useEffect(() => {
    const loadData = async () => {
      try {
        // Use role-based analytics data instead of API
        const roleBasedStats = getRoleBasedAnalytics(user?.type || 'end_user');
        setStats(roleBasedStats);
      } catch (err) {
        setError("Failed to load analytics data");
        console.error(err);
      } finally {
        setLoading(false);
      }
    };

    loadData();
  }, [user?.type]);

  // Get role-specific title and description
  const getAnalyticsInfo = () => {
    switch (user?.type) {
      case 'end_user':
        return {
          title: 'My Analytics',
          description: 'Personal insights into your consent usage and data sharing patterns'
        };
      case 'institution_admin':
        return {
          title: 'Institution Analytics',
          description: 'Analytics for your institution\'s consent management and user patterns'
        };
      case 'system_admin':
        return {
          title: 'System Analytics',
          description: 'Platform-wide insights into consent management and usage patterns'
        };
      default:
        return {
          title: 'Analytics Dashboard',
          description: 'Insights into consent management and usage patterns'
        };
    }
  };

  const analyticsInfo = getAnalyticsInfo();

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
      <Box sx={{ p: 3 }}>
        <Alert severity="error" sx={{ borderRadius: 2 }}>
          {error}
        </Alert>
      </Box>
    );
  }

  // Empty state when no data
  if (stats.totalConsents === 0) {
    return (
      <Box>
        <Box sx={{ display: "flex", alignItems: "center", gap: 2, mb: 4 }}>
          <Box
            sx={{
              width: 56,
              height: 56,
              borderRadius: 2,
              background: user?.type === 'system_admin' 
                ? "linear-gradient(135deg, #8b1538 0%, #dc2626 100%)"
                : user?.type === 'institution_admin'
                ? "linear-gradient(135deg, #d4af37 0%, #f4a261 100%)"
                : "linear-gradient(135deg, #2a9d8f 0%, #264653 100%)",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <AnalyticsIcon sx={{ color: "white", fontSize: 28 }} />
          </Box>
          <Box>
            <Typography variant="h4" sx={{ fontWeight: 700, mb: 0.5 }}>
              {analyticsInfo.title}
            </Typography>
            <Typography variant="body2" color="text.secondary">
              {analyticsInfo.description}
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
          <AnalyticsIcon sx={{ fontSize: 64, color: 'text.secondary', mb: 2 }} />
          <Typography variant="h6" color="text.secondary" sx={{ mb: 1 }}>
            No Analytics Data Available
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {user?.type === 'end_user' ? "Start using the platform to see your analytics data." :
             user?.type === 'institution_admin' ? "No consent data available for your institution yet." :
             "No system-wide data available for analytics."}
          </Typography>
        </Card>
      </Box>
    );
  }

  return (
    <Box>
      <Box sx={{ display: "flex", alignItems: "center", gap: 2, mb: 4 }}>
        <Box
          sx={{
            width: 56,
            height: 56,
            borderRadius: 2,
            background: user?.type === 'system_admin' 
              ? "linear-gradient(135deg, #8b1538 0%, #dc2626 100%)"
              : user?.type === 'institution_admin'
              ? "linear-gradient(135deg, #d4af37 0%, #f4a261 100%)"
              : "linear-gradient(135deg, #2a9d8f 0%, #264653 100%)",
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
          }}
        >
          <AnalyticsIcon sx={{ color: "white", fontSize: 28 }} />
        </Box>
        <Box>
          <Typography variant="h4" sx={{ fontWeight: 700, mb: 0.5 }}>
            {analyticsInfo.title}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {analyticsInfo.description}
          </Typography>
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
                background: "linear-gradient(135deg, #f4a261 0%, #e76f51 100%)",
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
                    <TrendingUpIcon sx={{ fontSize: 32 }} />
                  </Box>
                  <Box>
                    <Typography variant="h3" sx={{ fontWeight: 700 }}>
                      {stats.totalConsents}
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

        <Grid item xs={12} sm={6} md={3}>
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.5, delay: 0.1 }}
          >
            <Card
              sx={{
                background: "linear-gradient(135deg, #10b981 0%, #059669 100%)",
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
                      {stats.activeConsents}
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
            transition={{ duration: 0.5, delay: 0.2 }}
          >
            <Card
              sx={{
                background: "linear-gradient(135deg, #e63946 0%, #f77f00 100%)",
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
                      {stats.revokedConsents}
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
            transition={{ duration: 0.5, delay: 0.3 }}
          >
            <Card
              sx={{
                background: "linear-gradient(135deg, #2a9d8f 0%, #264653 100%)",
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
                    <PeopleIcon sx={{ fontSize: 32 }} />
                  </Box>
                  <Box>
                    <Typography variant="h3" sx={{ fontWeight: 700 }}>
                      {stats.totalClients}
                    </Typography>
                    <Typography variant="body2" sx={{ opacity: 0.9 }}>
                      Registered Clients
                    </Typography>
                  </Box>
                </Box>
              </CardContent>
            </Card>
          </motion.div>
        </Grid>
      </Grid>

      
      <Grid container spacing={3}>
        
        <Grid item xs={12} md={8}>
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.5, delay: 0.4 }}
          >
            <Card sx={{ borderRadius: 3, p: 3 }}>
              <Typography variant="h6" sx={{ fontWeight: 600, mb: 3 }}>
                Consent Trend (Last 7 Days)
              </Typography>
              <ResponsiveContainer width="100%" height={300}>
                <LineChart data={stats.consentTrend}>
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis dataKey="date" />
                  <YAxis />
                  <Tooltip />
                  <Legend />
                  <Line
                    type="monotone"
                    dataKey="active"
                    stroke="#10b981"
                    strokeWidth={2}
                    name="Active"
                  />
                  <Line
                    type="monotone"
                    dataKey="revoked"
                    stroke="#ef4444"
                    strokeWidth={2}
                    name="Revoked"
                  />
                </LineChart>
              </ResponsiveContainer>
            </Card>
          </motion.div>
        </Grid>

        
        <Grid item xs={12} md={4}>
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.5, delay: 0.5 }}
          >
            <Card sx={{ borderRadius: 3, p: 3 }}>
              <Typography variant="h6" sx={{ fontWeight: 600, mb: 3 }}>
                Purpose Distribution
              </Typography>
              <ResponsiveContainer width="100%" height={300}>
                <PieChart>
                  <Pie
                    data={stats.purposeDistribution}
                    cx="50%"
                    cy="50%"
                    labelLine={false}
                    label={({ name, percent }) =>
                      `${name} ${(percent * 100).toFixed(0)}%`
                    }
                    outerRadius={80}
                    fill="#8884d8"
                    dataKey="value"
                  >
                    {stats.purposeDistribution.map((entry, index) => (
                      <Cell
                        key={`cell-${index}`}
                        fill={COLORS[index % COLORS.length]}
                      />
                    ))}
                  </Pie>
                  <Tooltip />
                </PieChart>
              </ResponsiveContainer>
            </Card>
          </motion.div>
        </Grid>

        
        <Grid item xs={12}>
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.5, delay: 0.6 }}
          >
            <Card sx={{ borderRadius: 3, p: 3 }}>
              <Typography variant="h6" sx={{ fontWeight: 600, mb: 3 }}>
                {user?.type === 'institution_admin' ? 'Top Users by Usage' : 'Top Clients by Usage'}
              </Typography>
              <ResponsiveContainer width="100%" height={300}>
                <BarChart data={stats.clientUsage}>
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis dataKey="name" />
                  <YAxis />
                  <Tooltip />
                  <Legend />
                  <Bar dataKey="value" fill="#2a9d8f" radius={[8, 8, 0, 0]} />
                </BarChart>
              </ResponsiveContainer>
            </Card>
          </motion.div>
        </Grid>
      </Grid>
    </Box>
  );
}





