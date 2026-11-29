import React, { useState } from 'react';
import {
  Box,
  Typography,
  Card,
  CardContent,
  Grid,
  Button,
  Chip,
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Paper,
  Avatar,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  TextField,
  FormControl,
  InputLabel,
  Select,
  MenuItem,
} from '@mui/material';
import { useAuth } from '../contexts/AuthContext';
import {
  Business as BusinessIcon,
  People as PeopleIcon,
  Security as SecurityIcon,
  Analytics as AnalyticsIcon,
  Add as AddIcon,
  Send as SendIcon,
} from '@mui/icons-material';
import { motion } from 'framer-motion';
import ConsentRequestForm from '../components/ConsentRequestForm';

// Mock data for institution admin
const institutionData = {
  name: "Apollo Hospitals Delhi",
  type: "Healthcare",
  established: "1983",
  license: "MH-12345-2023",
  compliance: "HIPAA Compliant",
  totalUsers: 1250,
  activeConsents: 3420,
  departments: ["Cardiology", "Neurology", "Oncology", "Emergency", "Pediatrics"]
};

const recentUsers = [
  { id: 1, name: "Priya Sharma", role: "Patient", lastActive: "2024-01-04", consents: 3 },
  { id: 2, name: "Amit Kumar", role: "Patient", lastActive: "2024-01-03", consents: 2 },
  { id: 3, name: "Dr. Rajesh Singh", role: "Doctor", lastActive: "2024-01-04", consents: 5 },
  { id: 4, name: "Sunita Devi", role: "Patient", lastActive: "2024-01-02", consents: 1 },
  { id: 5, name: "Nurse Maya Patel", role: "Staff", lastActive: "2024-01-04", consents: 2 },
];

export default function InstitutionManagement() {
  const { user } = useAuth();
  const [requestFormOpen, setRequestFormOpen] = useState(false);
  const [addUserDialogOpen, setAddUserDialogOpen] = useState(false);
  const [addDepartmentDialogOpen, setAddDepartmentDialogOpen] = useState(false);
  const [departments, setDepartments] = useState(institutionData.departments);
  const [users, setUsers] = useState(recentUsers);
  
  // Add User form state
  const [newUser, setNewUser] = useState({
    name: '',
    email: '',
    role: 'Patient'
  });
  
  // Add Department form state
  const [newDepartment, setNewDepartment] = useState('');

  const handleAddUser = () => {
    if (newUser.name && newUser.email) {
      const user = {
        id: users.length + 1,
        name: newUser.name,
        role: newUser.role,
        lastActive: new Date().toISOString().split('T')[0],
        consents: 0
      };
      setUsers(prev => [...prev, user]);
      setNewUser({ name: '', email: '', role: 'Patient' });
      setAddUserDialogOpen(false);
    }
  };

  const handleAddDepartment = () => {
    if (newDepartment && !departments.includes(newDepartment)) {
      setDepartments(prev => [...prev, newDepartment]);
      setNewDepartment('');
      setAddDepartmentDialogOpen(false);
    }
  };

  return (
    <Box>
      <Box sx={{ mb: 4 }}>
        <Box sx={{ display: "flex", alignItems: "center", gap: 2, mb: 3 }}>
          <Box
            sx={{
              width: 48,
              height: 48,
              borderRadius: 2,
              background: "linear-gradient(135deg, #d4af37 0%, #f4a261 100%)",
              display: "flex",
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <BusinessIcon sx={{ color: "white", fontSize: 28 }} />
          </Box>
          <Box>
            <Typography variant="h4" sx={{ fontWeight: 700, mb: 0.5 }}>
              Institution Management
            </Typography>
            <Typography variant="body2" color="text.secondary">
              Manage your institution's users, consents, and compliance
            </Typography>
            <Chip 
              label="Institution Admin"
              size="small"
              sx={{ mt: 1 }}
              color="warning"
            />
          </Box>
        </Box>

        {/* Institution Overview Cards */}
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
                    <PeopleIcon sx={{ fontSize: 32 }} />
                    <Box>
                      <Typography variant="h4" sx={{ fontWeight: 700 }}>
                        {users.length}
                      </Typography>
                      <Typography variant="body2" sx={{ opacity: 0.9 }}>
                        Total Users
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
                    <SecurityIcon sx={{ fontSize: 32 }} />
                    <Box>
                      <Typography variant="h4" sx={{ fontWeight: 700 }}>
                        {institutionData.activeConsents}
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
                  background: "linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)",
                  color: "white",
                  borderRadius: 3,
                }}
              >
                <CardContent>
                  <Box sx={{ display: "flex", alignItems: "center", gap: 2 }}>
                    <BusinessIcon sx={{ fontSize: 32 }} />
                    <Box>
                      <Typography variant="h4" sx={{ fontWeight: 700 }}>
                        {departments.length}
                      </Typography>
                      <Typography variant="body2" sx={{ opacity: 0.9 }}>
                        Departments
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
                  background: "linear-gradient(135deg, #a8edea 0%, #fed6e3 100%)",
                  color: "#2d3748",
                  borderRadius: 3,
                }}
              >
                <CardContent>
                  <Box sx={{ display: "flex", alignItems: "center", gap: 2 }}>
                    <AnalyticsIcon sx={{ fontSize: 32 }} />
                    <Box>
                      <Typography variant="h4" sx={{ fontWeight: 700 }}>
                        98.5%
                      </Typography>
                      <Typography variant="body2" sx={{ opacity: 0.8 }}>
                        Compliance Score
                      </Typography>
                    </Box>
                  </Box>
                </CardContent>
              </Card>
            </motion.div>
          </Grid>
        </Grid>
      </Box>

      {/* Institution Details */}
      <Grid container spacing={3} sx={{ mb: 4 }}>
        <Grid item xs={12} md={6}>
          <Card sx={{ borderRadius: 3, height: '100%' }}>
            <CardContent>
              <Typography variant="h6" sx={{ fontWeight: 600, mb: 2 }}>
                Institution Details
              </Typography>
              <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
                <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
                  <Typography variant="body2" color="text.secondary">Name:</Typography>
                  <Typography variant="body2" sx={{ fontWeight: 600 }}>{institutionData.name}</Typography>
                </Box>
                <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
                  <Typography variant="body2" color="text.secondary">Type:</Typography>
                  <Chip label={institutionData.type} size="small" color="primary" />
                </Box>
                <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
                  <Typography variant="body2" color="text.secondary">Established:</Typography>
                  <Typography variant="body2" sx={{ fontWeight: 600 }}>{institutionData.established}</Typography>
                </Box>
                <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
                  <Typography variant="body2" color="text.secondary">License:</Typography>
                  <Typography variant="body2" sx={{ fontWeight: 600 }}>{institutionData.license}</Typography>
                </Box>
                <Box sx={{ display: 'flex', justifyContent: 'space-between' }}>
                  <Typography variant="body2" color="text.secondary">Compliance:</Typography>
                  <Chip label={institutionData.compliance} size="small" color="success" />
                </Box>
              </Box>
            </CardContent>
          </Card>
        </Grid>

        <Grid item xs={12} md={6}>
          <Card sx={{ borderRadius: 3, height: '100%' }}>
            <CardContent>
              <Typography variant="h6" sx={{ fontWeight: 600, mb: 2 }}>
                Departments
              </Typography>
              <Box sx={{ display: 'flex', flexWrap: 'wrap', gap: 1 }}>
                {departments.map((dept, index) => (
                  <Chip 
                    key={index}
                    label={dept}
                    variant="outlined"
                    size="small"
                    sx={{ mb: 1 }}
                  />
                ))}
              </Box>
              <Button
                variant="outlined"
                startIcon={<AddIcon />}
                onClick={() => setAddDepartmentDialogOpen(true)}
                sx={{ mt: 2 }}
                size="small"
              >
                Add Department
              </Button>
            </CardContent>
          </Card>
        </Grid>
      </Grid>

      {/* Recent Users */}
      <Card sx={{ borderRadius: 3 }}>
        <CardContent>
          <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 2 }}>
            <Typography variant="h6" sx={{ fontWeight: 600 }}>
              Recent Users
            </Typography>
            <Box sx={{ display: 'flex', gap: 1 }}>
              <Button 
                variant="contained" 
                startIcon={<SendIcon />} 
                onClick={() => setRequestFormOpen(true)}
                sx={{
                  background: 'linear-gradient(135deg, #2a9d8f 0%, #264653 100%)',
                  '&:hover': {
                    background: 'linear-gradient(135deg, #264653 0%, #1d3557 100%)',
                  }
                }}
              >
                Request Consent
              </Button>
              <Button 
                variant="outlined" 
                startIcon={<AddIcon />} 
                onClick={() => setAddUserDialogOpen(true)}
                size="small"
              >
                Add User
              </Button>
            </Box>
          </Box>
          
          <TableContainer component={Paper} sx={{ borderRadius: 2 }}>
            <Table>
              <TableHead>
                <TableRow>
                  <TableCell>User</TableCell>
                  <TableCell>Role</TableCell>
                  <TableCell>Last Active</TableCell>
                  <TableCell>Consents</TableCell>
                  <TableCell>Actions</TableCell>
                </TableRow>
              </TableHead>
              <TableBody>
                {users.map((user) => (
                  <TableRow key={user.id}>
                    <TableCell>
                      <Box sx={{ display: 'flex', alignItems: 'center', gap: 2 }}>
                        <Avatar sx={{ width: 32, height: 32 }}>
                          {user.name.charAt(0)}
                        </Avatar>
                        <Typography variant="body2" sx={{ fontWeight: 600 }}>
                          {user.name}
                        </Typography>
                      </Box>
                    </TableCell>
                    <TableCell>
                      <Chip 
                        label={user.role} 
                        size="small" 
                        color={user.role === 'Doctor' ? 'primary' : user.role === 'Staff' ? 'secondary' : 'default'}
                      />
                    </TableCell>
                    <TableCell>{user.lastActive}</TableCell>
                    <TableCell>{user.consents}</TableCell>
                    <TableCell>
                      <Button size="small" variant="outlined">
                        View
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </TableContainer>
        </CardContent>
      </Card>

      {/* Consent Request Form Dialog */}
      <ConsentRequestForm
        open={requestFormOpen}
        onClose={() => setRequestFormOpen(false)}
      />

      {/* Add User Dialog */}
      <Dialog open={addUserDialogOpen} onClose={() => setAddUserDialogOpen(false)} maxWidth="sm" fullWidth>
        <DialogTitle>Add New User</DialogTitle>
        <DialogContent>
          <Box sx={{ display: 'flex', flexDirection: 'column', gap: 2, mt: 1 }}>
            <TextField
              fullWidth
              label="Full Name"
              value={newUser.name}
              onChange={(e) => setNewUser(prev => ({ ...prev, name: e.target.value }))}
              required
            />
            <TextField
              fullWidth
              label="Email Address"
              type="email"
              value={newUser.email}
              onChange={(e) => setNewUser(prev => ({ ...prev, email: e.target.value }))}
              required
            />
            <FormControl fullWidth>
              <InputLabel>Role</InputLabel>
              <Select
                value={newUser.role}
                onChange={(e) => setNewUser(prev => ({ ...prev, role: e.target.value }))}
              >
                <MenuItem value="Patient">Patient</MenuItem>
                <MenuItem value="Doctor">Doctor</MenuItem>
                <MenuItem value="Staff">Staff</MenuItem>
                <MenuItem value="Admin">Admin</MenuItem>
              </Select>
            </FormControl>
          </Box>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setAddUserDialogOpen(false)}>Cancel</Button>
          <Button onClick={handleAddUser} variant="contained">Add User</Button>
        </DialogActions>
      </Dialog>

      {/* Add Department Dialog */}
      <Dialog open={addDepartmentDialogOpen} onClose={() => setAddDepartmentDialogOpen(false)} maxWidth="sm" fullWidth>
        <DialogTitle>Add New Department</DialogTitle>
        <DialogContent>
          <TextField
            fullWidth
            label="Department Name"
            value={newDepartment}
            onChange={(e) => setNewDepartment(e.target.value)}
            sx={{ mt: 1 }}
            required
          />
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setAddDepartmentDialogOpen(false)}>Cancel</Button>
          <Button onClick={handleAddDepartment} variant="contained">Add Department</Button>
        </DialogActions>
      </Dialog>
    </Box>
  );
}