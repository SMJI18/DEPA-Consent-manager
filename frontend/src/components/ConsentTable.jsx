import React from 'react';
import { Table, TableBody, TableCell, TableContainer, TableHead, TableRow, Paper, Button, Chip } from '@mui/material';

function ConsentTable({ consents, onRevoke }) {
  return (
    <TableContainer component={Paper} sx={{ mt: 2 }}>
      <Table>
        <TableHead>
          <TableRow>
            <TableCell>ID</TableCell>
            <TableCell>Scope</TableCell>
            <TableCell>Attributes</TableCell>
            <TableCell>Purpose</TableCell>
            <TableCell>Status</TableCell>
            <TableCell>Valid From</TableCell>
            <TableCell>Valid To</TableCell>
            <TableCell>Action</TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {consents.map((c) => (
            <TableRow key={c.id}>
              <TableCell>{c.id}</TableCell>
              <TableCell>{c.scope}</TableCell>
              <TableCell>{c.attributes}</TableCell>
              <TableCell>{c.purpose}</TableCell>
              <TableCell>
                <Chip label={c.status} color={c.status === 'granted' ? 'success' : 'default'} size="small" />
              </TableCell>
              <TableCell>{c.valid_from ? new Date(c.valid_from).toLocaleString() : ''}</TableCell>
              <TableCell>{c.valid_to ? new Date(c.valid_to).toLocaleString() : ''}</TableCell>
              <TableCell>
                {c.status === 'granted' && (
                  <Button variant="outlined" color="error" size="small" onClick={() => onRevoke(c.id)}>
                    Revoke
                  </Button>
                )}
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </TableContainer>
  );
}

export default ConsentTable;
