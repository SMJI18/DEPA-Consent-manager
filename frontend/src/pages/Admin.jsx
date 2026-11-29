import React, { useEffect, useState, useCallback } from "react";
import {
  Box,
  Button,
  Tabs,
  Tab,
  Typography,
  Card,
  CardContent,
  CircularProgress,
} from "@mui/material";
import AnimatedTable from "../components/AnimatedTable";
import CreateAttributeDrawer from "../components/CreateAttributeDrawer";
import ClientManagement from "../components/ClientManagement";
import OrganizationApprovals from "../components/OrganizationApprovals";
import { fetchAssets, fetchClients, fetchOrganizationsByStatus } from "../api";
import { motion } from "framer-motion";
import {
  AdminPanelSettings as AdminIcon,
  Add as AddIcon,
  Storage as StorageIcon,
  Groups as OrganizationsIcon,
  Business as ClientIcon,
} from "@mui/icons-material";

const tabConfig = [
  { label: "Attributes", icon: StorageIcon, key: "attributes" },
  { label: "Organizations", icon: OrganizationsIcon, key: "organizations" },
  { label: "Clients", icon: ClientIcon, key: "clients" },
];

export default function Admin() {
  const [tab, setTab] = useState(0);
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [data, setData] = useState([]);
  const [loading, setLoading] = useState(false);
  const currentTab = tabConfig[tab] ?? tabConfig[0];

  const loadData = useCallback(async (type) => {
    setLoading(true);
    try {
      let response = null;
      switch (type) {
        case "attributes":
          response = await fetchAssets();
          break;
        case "organizations":
          response = await fetchOrganizationsByStatus("pending");
          break;
        case "clients":
          response = await fetchClients();
          break;
        default:
          response = { data: [] };
      }
      setData(response?.data || []);
    } catch (error) {
      console.error("Failed to load data:", error);
      setData([]);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    loadData(currentTab.key);
  }, [currentTab.key, loadData]);

  return (
    <Box>
      <Box sx={{ display: "flex", alignItems: "center", gap: 2, mb: 4 }}>
        <Box
          sx={{
            width: 56,
            height: 56,
            borderRadius: 2,
            background: "linear-gradient(135deg, #2a9d8f 0%, #264653 100%)",
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
          }}
        >
          <AdminIcon sx={{ color: "white", fontSize: 28 }} />
        </Box>
        <Box>
          <Typography variant="h4" sx={{ fontWeight: 700, mb: 0.5 }}>
            Admin Panel
          </Typography>
          <Typography variant="body2" color="text.secondary">
            Manage data attributes, organizations, and client applications
          </Typography>
        </Box>
      </Box>

      <Card
        sx={{
          mb: 3,
          borderRadius: 3,
          border: "1px solid rgba(0, 0, 0, 0.08)",
        }}
      >
        <Tabs
          value={tab}
          onChange={(e, v) => setTab(v)}
          sx={{
            "& .MuiTab-root": {
              textTransform: "none",
              fontWeight: 600,
              fontSize: "0.9375rem",
              minHeight: 64,
              "&.Mui-selected": {
                color: "primary.main",
              },
            },
            "& .MuiTabs-indicator": {
              height: 3,
              borderRadius: "3px 3px 0 0",
            },
          }}
        >
          {tabConfig.map((config, index) => {
            const Icon = config.icon;
            return (
              <Tab
                key={index}
                icon={<Icon sx={{ fontSize: 20, mb: 0.5 }} />}
                iconPosition="start"
                label={config.label}
                sx={{ gap: 1 }}
              />
            );
          })}
        </Tabs>
      </Card>

      <motion.div
        initial={{ opacity: 0, y: -10 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.3 }}
      >
        {currentTab.key === "attributes" && (
          <Button
            variant="contained"
            startIcon={<AddIcon />}
            onClick={() => setDrawerOpen(true)}
            sx={{
              mb: 3,
              background: "linear-gradient(135deg, #2a9d8f 0%, #264653 100%)",
              "&:hover": {
                background: "linear-gradient(135deg, #238b82 0%, #1d4e4a 100%)",
              },
            }}
          >
            Create Attribute
          </Button>
        )}
      </motion.div>

      {loading ? (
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
      ) : currentTab.key === "clients" ? (
        <ClientManagement
          clients={data}
          onRefresh={() => loadData("clients")}
        />
      ) : currentTab.key === "organizations" ? (
        <OrganizationApprovals
          organizations={data}
          onRefresh={() => loadData("organizations")}
        />
      ) : data.length > 0 ? (
        <Card
          sx={{
            borderRadius: 3,
            border: "1px solid rgba(0, 0, 0, 0.08)",
            overflow: "hidden",
          }}
        >
          <AnimatedTable rows={data} />
        </Card>
      ) : (
        <Card
          sx={{
            p: 6,
            textAlign: "center",
            background: (theme) =>
              theme.palette.mode === "dark"
                ? "rgba(255, 255, 255, 0.02)"
                : "linear-gradient(135deg, #f8fafc 0%, #ffffff 100%)",
            borderRadius: 3,
          }}
        >
          <Typography variant="h6" color="text.secondary" sx={{ mb: 1 }}>
            No data available
          </Typography>
          <Typography variant="body2" color="text.secondary">
            {currentTab.key === "attributes"
              ? "Create your first data attribute to get started."
              : currentTab.key === "organizations"
              ? "No pending organization approvals."
              : "No client applications found."}
          </Typography>
        </Card>
      )}

      <CreateAttributeDrawer
        open={drawerOpen}
        onClose={() => setDrawerOpen(false)}
      />
    </Box>
  );
}
