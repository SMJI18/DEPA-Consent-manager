import React, { createContext, useContext, useState, useEffect } from 'react';

const ConsentRequestContext = createContext();

export const useConsentRequests = () => {
  const context = useContext(ConsentRequestContext);
  if (!context) {
    throw new Error('useConsentRequests must be used within a ConsentRequestProvider');
  }
  return context;
};

export const ConsentRequestProvider = ({ children }) => {
  const [consentRequests, setConsentRequests] = useState([]);
  const [notifications, setNotifications] = useState([]);

  // Initialize with mock data
  useEffect(() => {
    const mockRequests = [
      {
        id: 'req_001',
        patientName: 'Rajesh Kumar Sharma',
        patientEmail: 'rajesh.sharma@email.com',
        requestedBy: 'Apollo Hospitals Delhi',
        requestedByAdmin: 'Dr. Priya Sharma',
        purpose: 'Emergency Treatment',
        urgency: 'high',
        dataFields: ['Full Name', 'Date of Birth', 'Blood Group', 'Medical History', 'Allergies', 'Emergency Contact'],
        description: 'Patient requires immediate medical attention. Access to medical history and current medications is critical for safe treatment.',
        requestedAt: '2024-01-04T14:30:00Z',
        expiresAt: '2025-01-04T14:30:00Z',
        expiryDays: 365,
        status: 'pending'
      },
      {
        id: 'req_002',
        patientName: 'Rajesh Kumar Sharma',
        patientEmail: 'rajesh.sharma@email.com',
        requestedBy: 'IIT Delhi',
        requestedByAdmin: 'Prof. Academic Admin',
        purpose: 'Academic Verification',
        urgency: 'normal',
        dataFields: ['Full Name', 'Student ID', 'Academic Performance', 'Course Details'],
        description: 'Required for academic transcript verification and certification process.',
        requestedAt: '2024-01-03T10:15:00Z',
        expiresAt: '2024-07-03T10:15:00Z',
        expiryDays: 180,
        status: 'pending'
      }
    ];
    
    setConsentRequests(mockRequests);
  }, []);

  const createConsentRequest = (requestData) => {
    const newRequest = {
      ...requestData,
      id: `req_${Date.now()}`,
      status: 'pending',
      requestedAt: new Date().toISOString(),
    };
    
    setConsentRequests(prev => [...prev, newRequest]);
    
    // Create notification for the patient
    const notification = {
      id: `notif_${Date.now()}`,
      type: 'consent_request',
      title: 'New Consent Request',
      message: `${requestData.requestedBy} has requested access to your data for ${requestData.purpose}`,
      timestamp: new Date().toISOString(),
      read: false,
      priority: requestData.urgency === 'emergency' ? 'high' : 'normal',
      actionable: true,
      requestId: newRequest.id,
      targetUser: requestData.patientEmail
    };
    
    setNotifications(prev => [notification, ...prev]);
    
    return newRequest;
  };

  const approveConsentRequest = (requestId, approvedFields = null) => {
    setConsentRequests(prev => 
      prev.map(req => 
        req.id === requestId 
          ? { 
              ...req, 
              status: 'approved', 
              approvedAt: new Date().toISOString(),
              approvedFields: approvedFields || req.dataFields
            }
          : req
      )
    );

    // Create notification for institution admin
    const request = consentRequests.find(r => r.id === requestId);
    if (request) {
      const notification = {
        id: `notif_${Date.now()}`,
        type: 'consent_approved',
        title: 'Consent Approved',
        message: `${request.patientName} has approved your consent request for ${request.purpose}`,
        timestamp: new Date().toISOString(),
        read: false,
        priority: 'normal',
        actionable: false,
        requestId: requestId,
        targetUser: request.requestedByAdmin
      };
      
      setNotifications(prev => [notification, ...prev]);
    }

    // Add audit log entry
    const auditEntry = {
      id: `audit_${Date.now()}`,
      action_type: "approve",
      user_id: request?.patientEmail || "unknown",
      resource_type: "consent_request",
      resource_id: requestId,
      details: `Approved consent request from ${request?.requestedBy} for ${request?.purpose}`,
      timestamp: new Date().toISOString(),
      ip_address: "192.168.1.100"
    };

    const existingLogs = JSON.parse(localStorage.getItem('auditLogs') || '[]');
    existingLogs.unshift(auditEntry);
    localStorage.setItem('auditLogs', JSON.stringify(existingLogs.slice(0, 100)));
  };

  const rejectConsentRequest = (requestId, reason = '') => {
    setConsentRequests(prev => 
      prev.map(req => 
        req.id === requestId 
          ? { 
              ...req, 
              status: 'rejected', 
              rejectedAt: new Date().toISOString(),
              rejectionReason: reason
            }
          : req
      )
    );

    // Create notification for institution admin
    const request = consentRequests.find(r => r.id === requestId);
    if (request) {
      const notification = {
        id: `notif_${Date.now()}`,
        type: 'consent_rejected',
        title: 'Consent Rejected',
        message: `${request.patientName} has rejected your consent request for ${request.purpose}`,
        timestamp: new Date().toISOString(),
        read: false,
        priority: 'normal',
        actionable: false,
        requestId: requestId,
        targetUser: request.requestedByAdmin
      };
      
      setNotifications(prev => [notification, ...prev]);
    }

    // Add audit log entry
    const auditEntry = {
      id: `audit_${Date.now()}`,
      action_type: "reject",
      user_id: request?.patientEmail || "unknown",
      resource_type: "consent_request",
      resource_id: requestId,
      details: `Rejected consent request from ${request?.requestedBy} for ${request?.purpose}. Reason: ${reason}`,
      timestamp: new Date().toISOString(),
      ip_address: "192.168.1.100"
    };

    const existingLogs = JSON.parse(localStorage.getItem('auditLogs') || '[]');
    existingLogs.unshift(auditEntry);
    localStorage.setItem('auditLogs', JSON.stringify(existingLogs.slice(0, 100)));
  };

  const getPendingRequestsForUser = (userEmail) => {
    return consentRequests.filter(req => 
      req.patientEmail === userEmail && req.status === 'pending'
    );
  };

  const getRequestsForInstitution = (institutionName) => {
    return consentRequests.filter(req => req.requestedBy === institutionName);
  };

  const getNotificationsForUser = (userEmail) => {
    return notifications.filter(notif => notif.targetUser === userEmail);
  };

  const markNotificationAsRead = (notificationId) => {
    setNotifications(prev => 
      prev.map(notif => 
        notif.id === notificationId ? { ...notif, read: true } : notif
      )
    );
  };

  const value = {
    consentRequests,
    notifications,
    createConsentRequest,
    approveConsentRequest,
    rejectConsentRequest,
    getPendingRequestsForUser,
    getRequestsForInstitution,
    getNotificationsForUser,
    markNotificationAsRead
  };

  return (
    <ConsentRequestContext.Provider value={value}>
      {children}
    </ConsentRequestContext.Provider>
  );
};