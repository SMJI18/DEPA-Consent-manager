import React, { useState } from "react";
import {
  Box,
  Container,
  Card,
  CardContent,
  Typography,
  Grid,
  TextField,
  Button,
  Alert,
  IconButton,
} from "@mui/material";
import { ArrowBack } from "@mui/icons-material";
import { motion } from "framer-motion";
import toast from "react-hot-toast";
import { requestOrganizationSignup } from "../api";
import { ToastProvider } from "../components/ToastProvider";
import { useNavigate } from "react-router-dom";

const initialState = {
  organization_name: "",
  contact_email: "",
  contact_phone: "",
  admin_name: "",
  admin_email: "",
  admin_phone: "",
  password: "",
  confirmPassword: "",
  notes: "",
};

export default function Signup() {
  const [form, setForm] = useState(initialState);
  const [submitting, setSubmitting] = useState(false);
  const navigate = useNavigate();

  const handleChange = (field) => (event) => {
    setForm({ ...form, [field]: event.target.value });
  };

  const handleSubmit = async (event) => {
    event.preventDefault();
    if (form.password !== form.confirmPassword) {
      toast.error("Passwords do not match");
      return;
    }
    setSubmitting(true);
    
    const payload = {
      organization_name: form.organization_name,
      contact_email: form.contact_email,
      contact_phone: form.contact_phone,
      admin_name: form.admin_name,
      admin_email: form.admin_email,
      admin_phone: form.admin_phone,
      password: form.password,
      notes: form.notes,
    };
    
    
    try {
      await requestOrganizationSignup(payload);
      toast.success("Signup submitted! We'll be in touch soon.");
      setForm(initialState);
      navigate("/login");
    } catch (error) {
      console.error("Signup error:", error);
      toast.error(error.response?.data?.error || "Could not submit signup");
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <ToastProvider>
      <Box
        sx={{
          minHeight: "100vh",
          display: "flex",
          alignItems: "center",
          padding: 4,
          background: (theme) =>
            theme.palette.mode === "dark"
              ? "linear-gradient(135deg, #0f172a 0%, #1e293b 100%)"
              : "linear-gradient(135deg, #eef2ff 0%, #ffffff 100%)",
        }}
      >
        <Container maxWidth="md">
          <motion.div
            initial={{ opacity: 0, y: 24 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.5 }}
          >
            <Card sx={{ borderRadius: 4, boxShadow: 10 }}>
              <CardContent sx={{ p: { xs: 3, md: 5 } }}>
                <Box sx={{ display: "flex", alignItems: "center", mb: 2 }}>
                  <IconButton
                    onClick={() => navigate("/")}
                    sx={{ mr: 1, color: "primary.main" }}
                  >
                    <ArrowBack />
                  </IconButton>
                  <Typography variant="h4" sx={{ fontWeight: 700 }}>
                    Register Your Institution
                  </Typography>
                </Box>
                <Typography variant="body1" color="text.secondary" sx={{ mb: 3 }}>
                  Provide a few details and our team will review your request right away.
                </Typography>

                <Alert severity="info" sx={{ mb: 3 }}>
                  Once approved, you’ll receive admin credentials to access the full DEPA Consent
                  Manager suite.
                </Alert>

                <Box component="form" onSubmit={handleSubmit}>
                  <Grid container spacing={2}>
                    <Grid item xs={12}>
                      <TextField
                        label="Institution Name"
                        fullWidth
                        required
                        value={form.organization_name}
                        onChange={handleChange("organization_name")}
                      />
                    </Grid>
                    <Grid item xs={12} sm={6}>
                      <TextField
                        label="Institution Email"
                        type="email"
                        fullWidth
                        required
                        value={form.contact_email}
                        onChange={handleChange("contact_email")}
                      />
                    </Grid>
                    <Grid item xs={12} sm={6}>
                      <TextField
                        label="Institution Phone"
                        fullWidth
                        value={form.contact_phone}
                        onChange={handleChange("contact_phone")}
                      />
                    </Grid>
                    <Grid item xs={12} sm={6}>
                      <TextField
                        label="Admin Name"
                        fullWidth
                        required
                        value={form.admin_name}
                        onChange={handleChange("admin_name")}
                      />
                    </Grid>
                    <Grid item xs={12} sm={6}>
                      <TextField
                        label="Admin Email"
                        type="email"
                        fullWidth
                        required
                        value={form.admin_email}
                        onChange={handleChange("admin_email")}
                      />
                    </Grid>
                    <Grid item xs={12} sm={6}>
                      <TextField
                        label="Admin Phone"
                        fullWidth
                        value={form.admin_phone}
                        onChange={handleChange("admin_phone")}
                      />
                    </Grid>
                    <Grid item xs={12} sm={6}>
                      <TextField
                        label="Create Password"
                        type="password"
                        fullWidth
                        required
                        value={form.password}
                        onChange={handleChange("password")}
                      />
                    </Grid>
                    <Grid item xs={12} sm={6}>
                      <TextField
                        label="Confirm Password"
                        type="password"
                        fullWidth
                        required
                        value={form.confirmPassword}
                        onChange={handleChange("confirmPassword")}
                      />
                    </Grid>
                    <Grid item xs={12}>
                      <TextField
                        label="Additional Notes"
                        fullWidth
                        multiline
                        minRows={3}
                        value={form.notes}
                        onChange={handleChange("notes")}
                        placeholder="Share any integration requirements or timelines"
                      />
                    </Grid>
                  </Grid>

                  <Button
                    variant="contained"
                    type="submit"
                    fullWidth
                    disabled={submitting}
                    sx={{
                      mt: 4,
                      py: 1.5,
                      fontWeight: 600,
                      background: "linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%)",
                      "&:hover": {
                        background: "linear-gradient(135deg, #4f46e5 0%, #7c3aed 100%)",
                      },
                    }}
                  >
                    {submitting ? "Submitting..." : "Submit Request"}
                  </Button>
                </Box>
              </CardContent>
            </Card>
          </motion.div>
        </Container>
      </Box>
    </ToastProvider>
  );
}

