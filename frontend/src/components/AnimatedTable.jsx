import React from "react";
import {
  Table,
  TableBody,
  TableCell,
  TableContainer,
  TableHead,
  TableRow,
  Paper,
  Typography,
} from "@mui/material";
import { motion } from "framer-motion";

const MotionTableRow = motion(TableRow);

export default function AnimatedTable({ rows = [] }) {
  if (!Array.isArray(rows) || rows.length === 0) {
    return (
      <Paper
        sx={{
          p: 6,
          textAlign: "center",
          background: "linear-gradient(135deg, #f8fafc 0%, #ffffff 100%)",
          borderRadius: 3,
        }}
      >
        <Typography variant="body1" color="text.secondary">
        No data available.
        </Typography>
      </Paper>
    );
  }

  const columns = Object.keys(rows[0]);

  return (
    <TableContainer
      component={Paper}
      sx={{
        mt: 2,
        borderRadius: 3,
        border: "1px solid rgba(0, 0, 0, 0.08)",
        overflow: "hidden",
        "& .MuiTable-root": {
          minWidth: 650,
        },
      }}
    >
      <Table>
        <TableHead>
          <TableRow
            sx={{
              background: "linear-gradient(135deg, #f8fafc 0%, #ffffff 100%)",
            }}
          >
            {columns.map((col, idx) => (
              <TableCell
                key={idx}
                sx={{
                  fontWeight: 700,
                  textTransform: "capitalize",
                  fontSize: "0.875rem",
                  color: "text.primary",
                  py: 2,
                  borderBottom: "2px solid rgba(0, 0, 0, 0.08)",
                }}
              >
                {col.replace(/_/g, " ")}
              </TableCell>
            ))}
          </TableRow>
        </TableHead>

        <TableBody>
          {rows.map((row, idx) => (
            <MotionTableRow
              key={idx}
              initial={{ opacity: 0, y: 6 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.25, delay: idx * 0.05 }}
              whileHover={{
                backgroundColor: "rgba(99, 102, 241, 0.04)",
                transition: { duration: 0.2 },
              }}
              sx={{
                "&:nth-of-type(even)": {
                  backgroundColor: "rgba(0, 0, 0, 0.02)",
                },
                "&:last-child td": {
                  borderBottom: 0,
                },
              }}
            >
              {columns.map((col, colIdx) => (
                <TableCell
                  key={colIdx}
                  sx={{
                    py: 2,
                    fontSize: "0.875rem",
                    color: "text.primary",
                  }}
                >
                  {typeof row[col] === "object" && row[col] !== null
                    ? JSON.stringify(row[col])
                    : row[col] !== null && row[col] !== undefined
                    ? String(row[col])
                    : "-"}
                </TableCell>
              ))}
            </MotionTableRow>
          ))}
        </TableBody>
      </Table>
    </TableContainer>
  );
}
