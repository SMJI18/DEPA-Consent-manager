# DEPA Consent Manager - Project Documentation

> Historical prototype documentation. See [README.md](README.md) for the current setup and workflow.

## Table of Contents
1. [Project Overview](#project-overview)
2. [System Architecture](#system-architecture)
3. [User Roles and Access](#user-roles-and-access)
4. [Implementation Summary](#implementation-summary)
5. [Consent Lifecycle Features](#consent-lifecycle-features)
6. [Recent Fixes and Improvements](#recent-fixes-and-improvements)
7. [Deployment Guide](#deployment-guide)
8. [Development Setup](#development-setup)

---

## Project Overview

The DEPA Consent Manager is a comprehensive legal compliance platform designed for secure, granular, and purpose-based data sharing consent management. It serves three distinct user types with role-based access control and ensures compliance with HIPAA, FERPA, and DEPA regulations.

### Key Features
- **Granular Consent Management**: Field-level consent control
- **Multi-Institution Support**: Healthcare, education, and other sectors
- **Real-Time Analytics**: Consent usage patterns and compliance metrics
- **Comprehensive Audit Trail**: Complete activity logging for compliance
- **Role-Based Access Control**: Secure data isolation by user type
- **Indian Context Integration**: Aadhar integration and local compliance
- **Complete Consent Lifecycle**: Request creation to approval/rejection workflow

---

## System Architecture

### Frontend Architecture
- **Technology Stack**: React 18, Material-UI, React Router, Framer Motion
- **State Management**: React Context API with global consent request management
- **Component Structure**: Modular, reusable components with role-based rendering
- **Responsive Design**: Mobile-friendly interfaces optimized for all devices

### Backend Architecture
- **Technology Stack**: Go (Golang), Gin Framework, PostgreSQL
- **Service Structure**: Controllers, Services, Models, Middlewares
- **API Design**: RESTful endpoints with comprehensive OpenAPI documentation
- **Security**: JWT authentication, CORS handling, audit logging

### Database Schema
- **Core Tables**: users, institutions, consents, audit_logs, notifications, webhooks
- **Relationships**: Proper foreign key constraints and data integrity
- **Compliance**: Audit trail requirements and data retention policies

---

## User Roles and Access

### 1. End User (Students/Parents/Patients)
**Example**: Rajesh Kumar Sharma
- **Primary Role**: Data owner who grants/revokes consent
- **Access Level**: Personal data only
- **Key Features**:
  - View and manage personal consents
  - Review and approve/reject consent requests
  - Access personal analytics and audit trail
  - Receive real-time notifications
  - Full control over consent lifecycle

### 2. Institution Admin (Hospital/School Administrators)
**Example**: Dr. Priya Sharma (Apollo Hospitals Delhi)
- **Primary Role**: Manage institution's consent processes
- **Access Level**: Institution-specific data only
- **Key Features**:
  - Create consent requests for patients/students
  - View institution's consent portfolio (read-only)
  - Manage institution users and departments
  - Monitor institutional compliance metrics
  - Receive notifications for consent changes

### 3. System Admin (Platform Administrators)
**Example**: DEPA System Administrator
- **Primary Role**: Platform-wide management and compliance
- **Access Level**: All institutions and users
- **Key Features**:
  - Monitor platform-wide consent activity
  - Force-revoke consents for compliance reasons
  - Approve new institution registrations
  - Access comprehensive audit trails
  - Manage system-wide settings and policies

---

## Implementation Summary

### Core Features Implemented

#### 1. DEPA Compliance Implementation
- **Consent Verification Logic**: Granular field-level consent validation
- **Tamper-Evident Audit Logging**: Immutable activity records
- **Attribute-Level Consent System**: Fine-grained permission control
- **Consent Request Workflow**: Complete request-to-approval process

#### 2. Real-Time Features
- **Event Streaming Infrastructure**: Real-time activity updates
- **Webhook System**: HMAC-secured external integrations
- **WebSocket Support**: Live notifications and updates
- **Comprehensive Event Tracking**: All user actions monitored

#### 3. Healthcare/Education Integration
- **HIPAA/FERPA Compliance**: Sector-specific regulatory compliance
- **FHIR-Compatible Healthcare Module**: Medical data standards
- **LTI-Compatible Education Module**: Educational technology integration
- **Indian Healthcare Context**: Aadhar integration and local standards

#### 4. API Documentation and SDKs
- **OpenAPI 3.0 Specification**: 50+ documented endpoints
- **Interactive Swagger UI**: Live API testing interface
- **Comprehensive Documentation**: Complete API reference

#### 5. Enhanced Admin Workflows
- **Workflow Engine**: Business process management
- **Bulk Operations**: Efficient mass consent operations
- **Institution Management**: Complete administrative tools

#### 6. Multi-Channel Notification System
- **Email, SMS, Push Notifications**: Multiple delivery channels
- **In-App Notifications**: Real-time UI notifications
- **Webhook Notifications**: External system integration

---

## Consent Lifecycle Features

### Complete Consent Request Flow
1. **Institution Admin** creates detailed consent request
2. **End User** receives real-time notification
3. **User** reviews request with full context and data field details
4. **User** approves or rejects with optional feedback
5. **Institution Admin** receives notification of decision
6. **All actions** logged in comprehensive audit trail

### Enhanced Dashboard Features
- **Tabbed Interface**: "My Consents" and "Pending Requests" for End Users
- **Request Management**: Approve/reject with detailed confirmation dialogs
- **Expiry Handling**: Automatic detection and warnings for expiring consents
- **Statistics Integration**: Real-time consent metrics and analytics

### Notification System
- **Role-Based Notifications**: Different notification types per user role
- **Actionable Notifications**: Click-to-navigate functionality
- **Priority Handling**: Urgent notifications highlighted prominently
- **Real-Time Updates**: Immediate notification delivery

### Institution Management
- **User Management**: Add users with role assignment
- **Department Management**: Dynamic department creation and management
- **Consent Request Creation**: Multi-step wizard for detailed requests
- **Compliance Monitoring**: Real-time compliance metrics

---

## Recent Fixes and Improvements

### Consent Lifecycle Audit Fixes
- **End-to-End Workflow**: Complete request-to-response flow
- **Global State Management**: Centralized state with ConsentRequestContext
- **Enhanced User Interface**: Improved forms and confirmation dialogs
- **Real-Time Synchronization**: Cross-component data consistency

### Role-Based Data Filtering
- **Proper Data Isolation**: Each user type sees appropriate data scope
- **Enhanced Security**: Strict access controls and permissions
- **Improved User Experience**: Context-appropriate interfaces

### UI/UX Improvements
- **Design System Overhaul**: Consistent forest green/gold theme
- **Dark Mode Support**: Complete dark/light mode implementation
- **Responsive Design**: Mobile-optimized interfaces
- **Accessibility Compliance**: WCAG-compliant components

### Production Readiness
- **Error Handling**: Comprehensive error states and recovery
- **Performance Optimization**: Efficient rendering and state management
- **Security Enhancements**: Proper authentication and authorization
- **Compliance Features**: Built-in regulatory compliance tools

---

## Deployment Guide

### Frontend Deployment (Vercel)
```bash
cd frontend
npm install
npm run build
# Deploy to Vercel or similar platform
```

### Backend Deployment (Railway/Heroku)
```bash
cd Backend
go mod download
go build -o depa-consent
# Deploy to Railway, Heroku, or similar platform
```

### Environment Configuration
```bash
# Frontend (.env.production)
VITE_API_URL=https://api.example.com
VITE_ENVIRONMENT=production

# Backend (.env.production)
DATABASE_URL=postgres://USER:YOUR_URL_ENCODED_PASSWORD@HOST:5432/DATABASE
JWT_SECRET=YOUR_GENERATED_SIGNING_SECRET
CORS_ORIGIN=https://depa-consent.com
```

### Database Setup
```bash
# PostgreSQL setup
createdb depa_consent_manager
psql -d depa_consent_manager -f database/schema.sql
psql -d depa_consent_manager -f database/seed.sql
```

---

## Development Setup

### Prerequisites
- Node.js 18+ for frontend
- Go 1.21+ for backend
- PostgreSQL 15+ for database

### Frontend Setup
```bash
cd frontend
npm install
npm run dev          # Development server on http://localhost:5173
```

### Backend Setup
```bash
cd Backend
go mod download
go run main.go       # Development server on http://localhost:8080
```

### Key Development Features
- **Hot Reload**: Automatic reloading for both frontend and backend
- **Mock Data**: Comprehensive demo data for all user types
- **Development Tools**: Built-in debugging and logging
- **Testing Support**: Unit and integration test frameworks

### Project Structure
```
depa-consent-manager/
├── frontend/                 # React frontend application
│   ├── src/
│   │   ├── components/      # Reusable UI components
│   │   ├── pages/          # Main application pages
│   │   ├── contexts/       # React context providers
│   │   └── api/           # API integration layer
├── Backend/                 # Go backend application
│   ├── controllers/        # HTTP request handlers
│   ├── services/          # Business logic layer
│   ├── models/           # Data models and database
│   └── middlewares/      # HTTP middlewares
├── database/               # Database schema and seeds
└── PROJECT_DOCUMENTATION.md # This documentation file
```

---

## Security and Compliance

### Data Security
- **Encryption**: AES-256 for data at rest, TLS 1.3 for data in transit
- **Access Control**: Role-based access with JWT authentication
- **Audit Trail**: Complete activity logging with tamper-evident records
- **Privacy Protection**: Data minimization and purpose limitation

### Regulatory Compliance
- **HIPAA**: Healthcare data protection with administrative, physical, and technical safeguards
- **FERPA**: Educational record protection with student rights management
- **DEPA**: Indian data protection with consent manager certification requirements

### Monitoring and Logging
- **Real-Time Monitoring**: Activity tracking and security monitoring
- **Audit Trail**: Immutable logging with complete coverage
- **Compliance Reporting**: Ready for regulatory audit requirements
- **Performance Monitoring**: System health and usage tracking

---

## Conclusion

The DEPA Consent Manager provides a comprehensive, secure, and compliant platform for managing data sharing consent across healthcare, education, and other sectors. With complete consent lifecycle management, role-based access control, real-time notifications, and comprehensive audit trails, it ensures both user privacy and regulatory compliance while providing institutions with effective data governance tools.

The platform's architecture supports scalability, security, and compliance requirements while maintaining an intuitive user experience for all stakeholder types. Through careful implementation of HIPAA, FERPA, and DEPA requirements, it provides a robust foundation for modern data consent management in the Indian context and beyond.