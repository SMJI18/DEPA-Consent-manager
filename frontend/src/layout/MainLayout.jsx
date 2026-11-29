import React from "react";
import { Box, Container } from "@mui/material";
import Sidebar from "../components/Sidebar";
import Topbar from "../components/Topbar";
import { ToastProvider } from "../components/ToastProvider";
import { Outlet } from "react-router-dom";

const MainLayout = () => {
  return (
    <ToastProvider>
      <Topbar />
      <Box
        display="flex"
        sx={{
          minHeight: "100vh",
          background: (theme) =>
            theme.palette.mode === 'dark'
              ? 'linear-gradient(180deg, #0f172a 0%, #1e293b 100%)'
              : 'linear-gradient(180deg, #faf8f3 0%, #ffffff 100%)',
        }}
      >
        <Sidebar />
        <Box
          flexGrow={1}
          sx={{
            mt: 8,
            p: { xs: 2, sm: 3, md: 4 },
            maxWidth: "100%",
            overflowX: "hidden",
          }}
        >
          <Container maxWidth="xl" sx={{ px: { xs: 0, sm: 2 } }}>
            <Outlet />
          </Container>
        </Box>
      </Box>
    </ToastProvider>
  );
};

export default MainLayout;
