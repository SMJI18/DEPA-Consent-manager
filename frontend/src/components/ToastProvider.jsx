import React from "react";
import { Toaster } from "react-hot-toast";

export const ToastProvider = ({ children }) => {
  return (
    <>
      <Toaster position="top-right" />
      {children}
    </>
  );
};
