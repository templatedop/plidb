# PLI Database and API Analysis Report

**Project:** Postal Life Insurance (PLI) New Business Fulfillment System
**Organization:** India Post, Department of Posts
**Date:** 2025-11-17
**Analyst:** Claude

---

## Executive Summary

This comprehensive analysis examines the database schemas (NBF.sql and VPAS.sql) and API specifications (Data Entry, Quote, QC, Approval) for the PLI system. The analysis covers:

1. **API to Database Table Mappings** - How APIs interact with database tables
2. **Database Normalization** - Compliance with 1NF, 2NF, 3NF, and BCNF
3. **Database Standardization** - Naming conventions, data types, and constraints

### Key Findings

#### Strengths
- **VPAS.sql** demonstrates excellent standardization practices with consistent audit trails, versioning, and naming conventions
- Comprehensive API coverage across the entire proposal lifecycle
- Well-defined separation between configuration (NBF) and core business (VPAS) schemas
- Total of **857 tables** providing extensive business functionality

#### Critical Issues
- **NBF.sql** has significant normalization and standardization problems
- **POLICY** and **ALPHANAME** tables violate multiple normal forms (Critical)
- Dates stored as VARCHAR2 in NBF.sql (Critical)
- Missing primary keys and foreign keys in several NBF tables
- Inconsistent naming conventions within NBF.sql

#### Overall Assessment
- **VPAS Schema Grade:** A- (Good normalization, excellent standardization)
- **NBF Schema Grade:** D+ (Poor normalization, inconsistent standardization)
- **API Design Grade:** B+ (Well-structured RESTful APIs with clear separation)

---

## Table of Contents

1. [Project Overview](#1-project-overview)
2. [API to Database Mappings](#2-api-to-database-mappings)
3. [Database Normalization Analysis](#3-database-normalization-analysis)
4. [Database Standardization Analysis](#4-database-standardization-analysis)
5. [Recommendations](#5-recommendations)
6. [Appendices](#6-appendices)

---

## 1. Project Overview

### 1.1 Architecture

The system follows a microservices-style architecture with two main schemas:

**QACONFIGADMIN (NBF.sql)** - 32 tables
- Configuration and administration
- User management and security
- Office hierarchy
- Queue and workflow management

**QAVPASADMIN (VPAS.sql)** - 825 tables
- Core policy administration
- Customer master data
- Premium and billing
- Agent and commission management
- Financial accounting

### 1.2 API Modules

Four RESTful API modules handle the complete proposal lifecycle:

1. **Data Entry API** - 50+ endpoints for proposal data entry
2. **Quote API** - Premium calculation and indexing
3. **Quality Check API** - Document verification and NIGO management
4. **Approval API** - Multi-level approval workflow

### 1.3 Workflow

```
Indexing → Data Entry → Quality Check → Approval → Policy Issuance
  (PO)      (CPC)         (CPC)          (CPC)         (System)
```

---

## 2. API to Database Mappings

### 2.1 Data Entry API Mappings

#### Endpoint: POST /dataEntry/saveProposalDetails

**Purpose:** Create new proposal/application

**Database Operations:**
- **ALPHA_SERVICE_REQUEST** (INSERT) - Main service request
- **ALPHA_SERVICE_REQ_STAGE** (INSERT) - Workflow stage
- **ALPHANAME** (INSERT) - Person/customer data
- **ALPHAADDRESS** (INSERT) - Address details
- **ALPHAPHONE** (INSERT) - Contact information
- **ALPHAEMP** (INSERT) - Employment details
- **AGENT** (READ) - Validate agent
- **OFFICE_HIERARCHY** (READ) - Validate office

**Transaction Type:** Multi-table INSERT with validation reads

#### Endpoint: PUT /dataEntry/updateProposalDetails

**Purpose:** Update existing proposal

**Database Operations:**
- **ALPHA_SERVICE_REQUEST** (UPDATE)
- **ALPHA_SERVICE_REQ_STAGE** (INSERT) - New stage entry
- **ALPHANAME, ALPHAADDRESS, ALPHAPHONE, ALPHAEMP** (UPDATE)

**Transaction Type:** Multi-table UPDATE with stage tracking

#### Endpoint: GET /dataEntry/getProposalDetails/{proposalNumber}

**Purpose:** Retrieve proposal for editing

**Database Operations:**
```sql
SELECT sr.*, asrs.*, an.*, aa.*, ap.*, ae.*
FROM ALPHA_SERVICE_REQUEST sr
JOIN ALPHA_SERVICE_REQ_STAGE asrs ON sr.SERVICE_REQUEST_ID = asrs.SERVICE_REQUEST_ID
JOIN ALPHANAME an ON sr.NAMEID = an.NAMEID
JOIN ALPHAADDRESS aa ON an.NAMEID = aa.NAMEID
JOIN ALPHAPHONE ap ON an.NAMEID = ap.NAMEID
JOIN ALPHAEMP ae ON an.NAMEID = ae.NAMEID
WHERE sr.PROPOSAL_NUMBER = ?
```

**Transaction Type:** Complex JOIN query

### 2.2 Quote API Mappings

#### Endpoint: POST /quote/calculatePremium

**Purpose:** Calculate premium rates

**Database Operations:**
- **PRDCOVERAGE** (READ) - Product coverage configuration
- **CARRCOVERAGE** (READ) - Carrier coverage details
- **CONSTANTSVALUE** (READ) - System constants (rates, GST)

**Business Logic:** Calculation performed in application layer using rate tables

#### Endpoint: POST /quote/indexProposal

**Purpose:** Create application index

**Database Operations:**
- **ALPHA_SERVICE_REQUEST** (INSERT/UPDATE)
- **OFFICE_HIERARCHY** (READ) - Office validation

### 2.3 Quality Check API Mappings

#### Endpoint: GET /qc/getInbox

**Purpose:** Get quality check work items

**Database Operations:**
```sql
SELECT sr.*, asrs.*
FROM ALPHA_SERVICE_REQ_STAGE asrs
JOIN ALPHA_SERVICE_REQUEST sr ON asrs.SERVICE_REQUEST_ID = sr.SERVICE_REQUEST_ID
JOIN QUEUE_USERS qu ON qu.USER_ID = ?
WHERE asrs.STAGE_NAME = 'QualityCheck'
  AND asrs.STAGE_STATUS = 'Pending'
  AND asrs.ASSIGNED_TO = ? OR qu.QUEUE_NAME = asrs.QUEUE_NAME
```

**Transaction Type:** Queue-based work distribution

#### Endpoint: POST /qc/submitQCDecision

**Purpose:** Submit quality check decision

**Database Operations:**
- **ALPHA_SERVICE_REQ_STAGE** (INSERT) - New stage with decision
- **ALPHA_SERVICE_REQUEST** (UPDATE) - Update status
- **ALPHA_SERVICE_REQ_COMMENTS** (INSERT) - Add comments
- **USER_HISTORY** (INSERT) - Audit log

**Transaction Type:** Multi-table transactional update

### 2.4 Approval API Mappings

#### Endpoint: GET /approval/getPendingApprovals

**Purpose:** Get items pending approval

**Database Operations:**
```sql
SELECT sr.*, asrs.*, u.*, ur.*
FROM ALPHA_SERVICE_REQ_STAGE asrs
JOIN ALPHA_SERVICE_REQUEST sr ON asrs.SERVICE_REQUEST_ID = sr.SERVICE_REQUEST_ID
JOIN QUEUE_USERS qu ON qu.USER_ID = ?
JOIN SECURITYUSER u ON u.ID = ?
JOIN USER_ROLE ur ON u.USER_ROLE_ID = ur.USER_ROLE_ID
WHERE asrs.STAGE_NAME = 'Approval'
  AND asrs.STAGE_STATUS = 'Pending'
```

**Transaction Type:** Role-based filtered query

#### Endpoint: POST /approval/submitApprovalDecision

**Purpose:** Approve or reject proposal

**Database Operations:**
- **ALPHA_SERVICE_REQ_STAGE** (INSERT) - Approval decision
- **ALPHA_SERVICE_REQUEST** (UPDATE) - Update status
- **POLICY** (INSERT) - Create policy if approved
- **POLICYNAME** (INSERT) - Link persons to policy
- **ALPHA_SERVICE_REQ_COMMENTS** (INSERT) - Comments
- **USER_HISTORY** (INSERT) - Audit trail

**Transaction Type:** Complex multi-table transaction

### 2.5 Core Entity Relationships

#### Person/Customer Management
```
ALPHANAME (Master - Customer/Person)
  ├── ALPHAADDRESS (1:N - Multiple addresses)
  ├── ALPHAPHONE (1:N - Multiple contacts)
  ├── ALPHAEMP (1:N - Employment history)
  └── ALPHANAMEREL (M:N - Person relationships)
```

#### Service Request Workflow
```
ALPHA_SERVICE_REQUEST (Master - Proposal/Application)
  ├── ALPHA_SERVICE_REQ_STAGE (1:N - Workflow stages)
  ├── ALPHA_SERVICE_REQ_COMMENTS (1:N - Comments)
  └── Links to: ALPHANAME, POLICY, AGENT, OFFICE_HIERARCHY
```

#### Policy Structure
```
POLICY (Master - Insurance Policy)
  ├── POLICYNAME (M:N - Persons linked to policy)
  │     └── ALPHANAME (Person details)
  ├── CHILDPOLICY (1:N - Riders)
  ├── PAYMENT_MASTER (1:N - Payments)
  └── AGENTCASEREL (M:N - Agents)
        └── AGENT
```

### 2.6 API Operations Summary Table

| Database Table | Data Entry | Quote | QC | Approval | Primary Operations |
|----------------|------------|-------|-------|----------|-------------------|
| ALPHA_SERVICE_REQUEST | R/W | R/W | R | R/W | All CRUD operations |
| ALPHA_SERVICE_REQ_STAGE | W | - | R/W | R/W | Workflow tracking |
| ALPHANAME | R/W | R | R | R | Person master CRUD |
| ALPHAADDRESS | R/W | - | R | R | Address management |
| ALPHAPHONE | R/W | - | R | R | Contact management |
| ALPHAEMP | R/W | - | R | R | Employment tracking |
| POLICY | - | R/W | R | R/W | Policy lifecycle |
| POLICYNAME | - | R | - | W | Policy-person linking |
| AGENT | R | R | - | R | Agent validation |
| PAYMENT_MASTER | - | R | - | - | Payment history |
| CEMEDICALEXAMINER | R/W | - | - | R | Medical exams |
| QUEUE_USERS | - | - | R | R | Work distribution |
| SECURITYUSER | - | - | R | R | Authentication |
| OFFICE_HIERARCHY | R | R | - | - | Office validation |

**Legend:** R=Read, W=Write (Insert/Update)

---

## 3. Database Normalization Analysis

### 3.1 Normalization Overview

**Normal Forms Assessed:**
- **1NF (First Normal Form):** No repeating groups, atomic values
- **2NF (Second Normal Form):** In 1NF + no partial dependencies
- **3NF (Third Normal Form):** In 2NF + no transitive dependencies
- **BCNF (Boyce-Codd):** In 3NF + every determinant is a candidate key

### 3.2 QACONFIGADMIN Schema (NBF.sql) - Normalization Assessment

#### 3.2.1 SECURITYUSER Table ✓

**Normalization Level:** 3NF (BCNF compliant)

**Structure:**
- Primary Key: ID
- Foreign Keys: USER_ROLE_ID, DEFAULT_OFFICE_CODE

**Assessment:**
- ✓ 1NF: All atomic values
- ✓ 2NF: No partial dependencies (single column PK)
- ✓ 3NF: Role and office referenced via FKs, no transitive dependencies
- ✓ BCNF: Every determinant (ID, USER_NAME) is a candidate key

**Verdict:** Well-normalized, follows best practices

#### 3.2.2 USER_ROLE Table ⚠️

**Normalization Level:** 2NF (VIOLATES 3NF)

**Structure:**
```sql
CREATE TABLE USER_ROLE (
  USER_ROLE_ID VARCHAR2(20) PRIMARY KEY,
  SYSTEM_CODE VARCHAR2(30),
  SYSTEM_NAME VARCHAR2(60),    -- ⚠️ Transitive dependency
  USER_CODE VARCHAR2(30),
  USER_NAME VARCHAR2(60),      -- ⚠️ Transitive dependency
  ...
);
```

**3NF Violations:**
- `SYSTEM_CODE → SYSTEM_NAME` (transitive dependency)
- `USER_CODE → USER_NAME` (transitive dependency)

**Example Problem:**
```sql
-- Multiple roles with same system
USER_ROLE_ID: 'ROLE001', SYSTEM_CODE: 'PLI001', SYSTEM_NAME: 'Policy System'
USER_ROLE_ID: 'ROLE002', SYSTEM_CODE: 'PLI001', SYSTEM_NAME: 'Policy System'

-- Changing system name requires updating multiple roles
```

**Anomalies:**
- **Update Anomaly:** Changing system name updates multiple rows
- **Insert Anomaly:** Cannot add system without creating role
- **Delete Anomaly:** Deleting all roles loses system information

**Recommended Fix:**
```sql
-- Extract system information
CREATE TABLE SYSTEM (
  SYSTEM_CODE VARCHAR2(30) PRIMARY KEY,
  SYSTEM_NAME VARCHAR2(60)
);

-- Extract user catalog
CREATE TABLE USER_CATALOG (
  USER_CODE VARCHAR2(30) PRIMARY KEY,
  USER_NAME VARCHAR2(60)
);

-- Simplified USER_ROLE
CREATE TABLE USER_ROLE (
  USER_ROLE_ID VARCHAR2(20) PRIMARY KEY,
  SYSTEM_CODE VARCHAR2(30) REFERENCES SYSTEM,
  USER_CODE VARCHAR2(30) REFERENCES USER_CATALOG,
  ...
);
```

### 3.3 QAVPASADMIN Schema (VPAS.sql) - Normalization Assessment

#### 3.3.1 ALPHANAME Table ❌

**Normalization Level:** 1NF (VIOLATES 2NF, 3NF, BCNF)

**Critical Issue:** Multiple entity types in single table

**Structure:**
```sql
CREATE TABLE ALPHANAME (
  NAMEID NUMBER PRIMARY KEY,
  RECORDTYPE VARCHAR2(32),     -- 'Person' or 'Company'

  -- Person-specific columns (wasted for companies)
  FIRSTNAME VARCHAR2(90),
  LASTNAME VARCHAR2(90),
  BIRTHDATE DATE,
  SSN VARCHAR2(22),
  GENDER VARCHAR2(32),
  FATHERNAME VARCHAR2(40),
  MOTHERNAME VARCHAR2(40),
  MARTIALSTATUS VARCHAR2(24),

  -- Company-specific columns (wasted for persons)
  COMPANYNAME VARCHAR2(400),
  LEGALNAME VARCHAR2(400),
  ACRONYM VARCHAR2(16),
  COMPANYTYPE VARCHAR2(16),
  TAXNUMBER VARCHAR2(20),
  ...
);
```

**Problems:**

**Example 1: Person Record**
```sql
NAMEID: 12345
RECORDTYPE: 'Person'
FIRSTNAME: 'John'
LASTNAME: 'Smith'
COMPANYNAME: NULL           -- Wasted space
TAXNUMBER: '00-0000000'     -- Meaningless default
```

**Example 2: Company Record**
```sql
NAMEID: 67890
RECORDTYPE: 'Company'
COMPANYNAME: 'ABC Corp'
FIRSTNAME: NULL             -- Wasted space
BIRTHDATE: NULL             -- Wasted space
SSN: '000-00-0000'          -- Meaningless default
```

**Anomalies:**
- **Storage Waste:** ~50% of columns NULL or contain defaults
- **Update Anomaly:** Mixed business rules in application logic
- **Insert Anomaly:** Must provide meaningless defaults
- **Constraint Issues:** Cannot enforce different rules for person vs company

**Recommended Fix:**
```sql
-- Base entity table
CREATE TABLE ALPHA_ENTITY (
  NAMEID NUMBER PRIMARY KEY,
  RECORDTYPE VARCHAR2(32),
  KEYNAME VARCHAR2(300),
  CITIZENSHIP VARCHAR2(32),
  ...common fields...
);

-- Person-specific attributes
CREATE TABLE ALPHA_PERSON (
  NAMEID NUMBER PRIMARY KEY REFERENCES ALPHA_ENTITY,
  FIRSTNAME VARCHAR2(90),
  LASTNAME VARCHAR2(90),
  BIRTHDATE DATE,
  GENDER VARCHAR2(32),
  SSN VARCHAR2(22),
  FATHERNAME VARCHAR2(40),
  MOTHERNAME VARCHAR2(40)
);

-- Company-specific attributes
CREATE TABLE ALPHA_COMPANY (
  NAMEID NUMBER PRIMARY KEY REFERENCES ALPHA_ENTITY,
  COMPANYNAME VARCHAR2(400),
  LEGALNAME VARCHAR2(400),
  ACRONYM VARCHAR2(16),
  COMPANYTYPE VARCHAR2(16),
  TAXNUMBER VARCHAR2(20)
);
```

#### 3.3.2 POLICY Table ❌❌❌

**Normalization Level:** 1NF (VIOLATES 2NF, 3NF, BCNF)

**Severity:** CRITICAL - Worst offender in entire schema

**Structure:** Contains 5 different entities in one table:
1. Policy core data
2. Claim information
3. Terminated person details (TRM prefix)
4. Death certificate person (DC prefix)
5. Rescission person (RS prefix)

**Repeating Groups Pattern:**
```sql
CREATE TABLE POLICY (
  CELLID VARCHAR2(64) PRIMARY KEY,
  POLICYNUMBER VARCHAR2(24),

  -- Claim data (should be separate table)
  CLAIMSOURCE VARCHAR2(32),
  CLMRCVD DATE,
  DEFRULE VARCHAR2(32),

  -- Terminated person (should reference ALPHANAME)
  TRMNAMELAST VARCHAR2(100),
  TRMNAMEFIRST VARCHAR2(100),
  TRMNAMEMIDDL VARCHAR2(100),
  TRMBIRTHDATE DATE,
  TRMSEX VARCHAR2(32),
  TRMSSNUMBER VARCHAR2(50),

  -- Death certificate person (duplicate of above!)
  DC_NAMELAST VARCHAR2(100),
  DC_NAMEFIRST VARCHAR2(100),
  DC_NAMEMIDDL VARCHAR2(100),
  DC_BIRTHDATE DATE,
  DC_SEX VARCHAR2(32),
  DC_SSNUMBER VARCHAR2(50),

  -- Rescission person (more duplication!)
  RS_NAMELAST VARCHAR2(100),
  RS_NAMEFIRST VARCHAR2(100),
  RS_BIRTHDATE VARCHAR2(32),    -- Wrong data type!
  RS_SEX VARCHAR2(32),
  ...
);
```

**Critical Problems:**

**Data Duplication:**
```sql
POLICYNUMBER: 'POL12345'

-- Same person appears 3 times
TRMNAMELAST: 'Smith'
DC_NAMELAST: 'Smith'
RS_NAMELAST: 'Smith'

-- Which SSN is correct?
TRMSSNUMBER: '123-45-6789'
DC_SSNUMBER: '123-45-6789'
```

**Update Anomaly:**
```sql
-- Name misspelled, must update 3 places
UPDATE POLICY SET
  TRMNAMELAST = 'Smyth',
  DC_NAMELAST = 'Smyth',
  RS_NAMELAST = 'Smyth'
WHERE POLICYNUMBER = 'POL12345';

-- Plus update ALPHANAME if person exists there
```

**Data Type Inconsistency:**
```sql
RS_BIRTHDATE VARCHAR2(32) DEFAULT 'U'  -- Should be DATE!
RS_TERMDATE VARCHAR2(32) DEFAULT 'U'   -- Should be DATE!
```

**Recommended Fix:**
```sql
-- Core policy table
CREATE TABLE POLICY (
  CELLID VARCHAR2(64) PRIMARY KEY,
  POLICYNUMBER VARCHAR2(24),
  SUSPENDCODE VARCHAR2(32),
  PROCESSSTATUS VARCHAR2(32),
  POLTERMDATE DATE,
  ...policy fields only...
);

-- Separate claims table
CREATE TABLE POLICY_CLAIM (
  CLAIM_ID NUMBER PRIMARY KEY,
  CELLID VARCHAR2(64) REFERENCES POLICY,
  CLAIMSOURCE VARCHAR2(32),
  CLMRCVD DATE,
  DEFRULE VARCHAR2(32),
  ...claim fields...
);

-- Policy person relationships (eliminates all duplication)
CREATE TABLE POLICY_PERSON_ROLE (
  CELLID VARCHAR2(64) REFERENCES POLICY,
  NAMEID NUMBER REFERENCES ALPHANAME,
  ROLE_TYPE VARCHAR2(32), -- 'TERMINATED', 'DEATH_CERT', 'RESCISSION'
  TERMINATION_DATE DATE,
  PRIMARY KEY (CELLID, NAMEID, ROLE_TYPE)
);

-- Death certificate details
CREATE TABLE DEATH_CERTIFICATE (
  CERT_ID NUMBER PRIMARY KEY,
  CELLID VARCHAR2(64) REFERENCES POLICY,
  DECEASED_NAMEID NUMBER REFERENCES ALPHANAME,
  DTHCERTRCVD DATE,
  DTHCERTSIGNED DATE,
  CODCATEGORY VARCHAR2(150),
  CODCAUSES VARCHAR2(150)
);
```

#### 3.3.3 PAYMENT_MASTER Table ❌

**Normalization Level:** 1NF (VIOLATES 3NF)

**Issue:** Repeating groups for tax calculations

**Structure:**
```sql
CREATE TABLE PAYMENT_MASTER (
  RECEIPT_NUMBER NUMBER PRIMARY KEY,
  PREMIUM_AMOUNT NUMBER(17,2),

  -- Repeating tax structure (4 tax types)
  INIT_TAX1 NUMBER(17,3),      -- What is TAX1?
  INIT_TAX2 NUMBER(17,3),      -- What is TAX2?
  INIT_TAX3 NUMBER(17,3),      -- What is TAX3?
  INIT_TAX4 NUMBER(17,3),      -- What is TAX4?

  RENEWAL_TAX1 NUMBER(17,3),
  RENEWAL_TAX2 NUMBER(17,3),
  RENEWAL_TAX3 NUMBER(17,3),
  RENEWAL_TAX4 NUMBER(17,3),

  -- GST percentages (more repetition)
  INIT_CGSTPER NUMBER(5,2),
  INIT_SGSTPER NUMBER(5,2),
  INIT_UGSTPER NUMBER(5,2),
  RENEWAL_CGSTPER NUMBER(5,2),
  RENEWAL_SGSTPER NUMBER(5,2),
  RENEWAL_UGSTPER NUMBER(5,2),

  -- Derived totals
  TOTAL_TAX NUMBER(17,3),      -- Derived from above
  TOTAL_AMOUNT NUMBER(17,2),   -- Derived from above
  ...
);
```

**Problems:**
- Semantic ambiguity: What do TAX1-4 represent?
- Inflexible: Adding TAX5 requires schema change
- Derived values violate 3NF
- Tax rules hardcoded, not in database

**Recommended Fix:**
```sql
-- Main payment table
CREATE TABLE PAYMENT_MASTER (
  RECEIPT_NUMBER NUMBER PRIMARY KEY,
  POLICY_NUMBER VARCHAR2(64),
  PREMIUM_AMOUNT NUMBER(17,2),
  RECEIPT_DATE DATE,
  ...
);

-- Tax details (normalized)
CREATE TABLE PAYMENT_TAX_DETAIL (
  RECEIPT_NUMBER NUMBER REFERENCES PAYMENT_MASTER,
  TAX_TYPE VARCHAR2(32),        -- 'SERVICE_TAX', 'CESS', 'CGST', 'SGST'
  TAX_CATEGORY VARCHAR2(20),    -- 'INITIAL', 'RENEWAL'
  TAX_RATE NUMBER(5,2),
  TAX_AMOUNT NUMBER(17,3),
  PRIMARY KEY (RECEIPT_NUMBER, TAX_TYPE, TAX_CATEGORY)
);

-- Computed totals via VIEW
CREATE VIEW PAYMENT_TOTALS AS
SELECT
  pm.RECEIPT_NUMBER,
  pm.PREMIUM_AMOUNT,
  SUM(ptd.TAX_AMOUNT) as TOTAL_TAX,
  pm.PREMIUM_AMOUNT + SUM(ptd.TAX_AMOUNT) as TOTAL_AMOUNT
FROM PAYMENT_MASTER pm
LEFT JOIN PAYMENT_TAX_DETAIL ptd
  ON pm.RECEIPT_NUMBER = ptd.RECEIPT_NUMBER
GROUP BY pm.RECEIPT_NUMBER, pm.PREMIUM_AMOUNT;
```

### 3.4 Normalization Scorecard

#### QACONFIGADMIN (NBF.sql)

| Table | 1NF | 2NF | 3NF | BCNF | Issues | Severity |
|-------|-----|-----|-----|------|--------|----------|
| SECURITYUSER | ✓ | ✓ | ✓ | ✓ | None | - |
| OFFICE_HIERARCHY | ✓ | ✓ | ✓ | ✓ | None | - |
| QUEUE_DETAILS | ✓ | ✓ | ✓ | ✓ | None | - |
| USER_ROLE | ✓ | ✓ | ❌ | ❌ | Transitive dependencies | Medium |

**Overall Grade: B+** (Good normalization, minor 3NF violation)

#### QAVPASADMIN (VPAS.sql)

| Table | 1NF | 2NF | 3NF | BCNF | Issues | Severity |
|-------|-----|-----|-----|------|--------|----------|
| ALPHANAME | ⚠️ | ❌ | ❌ | ❌ | Multi-entity table | **CRITICAL** |
| ALPHAADDRESS | ✓ | ✓ | ❌ | ❌ | Derived USECOUNT | Minor |
| POLICY | ❌ | ❌ | ❌ | ❌ | Multiple entities, repeating groups | **CRITICAL** |
| AGENT | ✓ | ✓ | ✓ | ✓ | None | - |
| ALPHA_SERVICE_REQUEST | ✓ | ✓ | ✓ | ⚠️ | Virtual column (acceptable) | Low |
| PAYMENT_MASTER | ✓ | ✓ | ❌ | ❌ | Repeating tax groups | **HIGH** |

**Overall Grade: D** (Poor normalization, requires refactoring)

---

## 4. Database Standardization Analysis

### 4.1 Naming Conventions

#### 4.1.1 Table Naming

**NBF.sql Issues:**
- Mixed patterns: `GDS_MASTER_USER`, `SESSION_DATA`, `OFFICE_GST`, `POLRENEWALSMS`
- Inconsistent separators: `POLRENEWALSMS` (none) vs `USER_HISTORY` (underscore)

**VPAS.sql:**
- More consistent abbreviated naming
- Examples: `ACACCTCLOS`, `ACHBATCH`, `ACHREQHST`
- Uses consistent abbreviations (HST=History, DTL=Detail)

**Recommendation:** Establish and enforce table naming standard

#### 4.1.2 Column Naming - Audit Columns

**Critical Inconsistency in NBF.sql** - THREE different patterns:

**Pattern 1:**
```sql
CREATED_BY VARCHAR2(40 BYTE)
CREATED_DATE DATE
LAST_MODIFIED_BY VARCHAR2(20 CHAR)
LAST_MODIFIED_DATE DATE
```

**Pattern 2:**
```sql
CREATED_BY VARCHAR2(20 CHAR)
CREATED_DATE DATE
MODIFIED_BY VARCHAR2(20 CHAR)        -- Different!
MODIFIED_DATE DATE
```

**Pattern 3:**
```sql
CREATEDDATE DATE                     -- No underscores
```

**VPAS.sql - Consistent throughout:**
```sql
CREATEDBY VARCHAR2(128 CHAR)
CREATEDDATE DATE
CREATEDTIME NUMBER DEFAULT 0
REVISEDBY VARCHAR2(128 CHAR)
REVISEDDATE DATE
REVISEDTIME NUMBER DEFAULT 0
```

**Verdict:** VPAS pattern is superior - consistent, includes time component, proper sizing

#### 4.1.3 Primary Key Naming

**NBF.sql - FIVE different patterns:**

**Pattern 1:** Table-based naming
```sql
CONSTRAINT SESSION_DATA_PK PRIMARY KEY
CONSTRAINT USER_ROLE_PK PRIMARY KEY
```

**Pattern 2:** Descriptive naming
```sql
CONSTRAINT PKEY_QUEUENAME PRIMARY KEY
CONSTRAINT PKEY_USERID PRIMARY KEY
```

**Pattern 3:** Column name as constraint (POOR!)
```sql
CONSTRAINT ID PRIMARY KEY
```

**Pattern 4:** System-generated (POOR!)
```sql
CONSTRAINT SYS_C0013283 PRIMARY KEY
CONSTRAINT SYS_C0013265 PRIMARY KEY
```

**Pattern 5:** Non-standard
```sql
CONSTRAINT "Parameter_Name_pk" PRIMARY KEY  -- Mixed case in quotes!
```

**VPAS.sql:**
- All primary keys via UNIQUE INDEXES
- Consistent naming: `TABLENAME##MAIN_IDX`

**Verdict:** NBF inconsistent (5 patterns); VPAS standardized

#### 4.1.4 Index Naming

**NBF.sql - Multiple patterns:**
```sql
OFFICE_GST##MAIN_IDX              -- Pattern 1
QUEUE_USERS##_INDX                -- Extra underscore!
CONSTANTSNAME_IDX#_IDX            -- Confusing!
POLRENEWALSMS_SEQNUM_IND          -- IND not IDX
OFFHIERARCHY_OFFICE_TYPE_INDX    -- INDX not IDX
```

**VPAS.sql - Consistent:**
```sql
TABLENAME##MAIN_IDX               -- Primary key
TABLENAME##PROGRESS_RECID         -- Version index
TABLENAME##AGENT_IDX              -- Business index
```

**Verdict:** NBF has 5+ patterns; VPAS is standardized

### 4.2 Data Types

#### 4.2.1 VARCHAR2 Character Semantics

**NBF.sql - HIGHLY INCONSISTENT:**

Mixed BYTE and CHAR **within same table:**
```sql
-- GDS_MASTER_USER table
GDSEMPLOYEEID VARCHAR2(100 BYTE)
GENDER VARCHAR2(20 BYTE)          -- Why BYTE for gender?

-- SESSION_DATA table
USER_NAME VARCHAR2(40 CHAR)       -- Different semantics

-- OFFICE_GST table
OFFICE_CODE VARCHAR2(20 BYTE)    -- Back to BYTE
```

**VPAS.sql - CONSISTENT:**
```sql
-- Always uses CHAR semantics
VARCHAR2(32 CHAR)
VARCHAR2(128 CHAR)
VARCHAR2(20 CHAR)
```

**Critical Issue in NBF.sql:**
- CREATED_BY has THREE different sizes: 20 CHAR, 40 BYTE, 40 CHAR
- USER_NAME varies: 40 CHAR, 48 CHAR, 40 BYTE, 100 BYTE
- OFFICE_CODE varies: 16 CHAR, 20 BYTE, 40 CHAR, 40 BYTE

**Verdict:** VPAS consistent with CHAR; NBF inconsistent and problematic

#### 4.2.2 Date Storage

**NBF.sql - CRITICAL ISSUE:**
```sql
-- Dates stored as VARCHAR2! (VERY POOR DESIGN)
DATEOFBIRTH VARCHAR2(100 BYTE)              -- Should be DATE!
CURRENTOFFICEJOINDATE VARCHAR2(100 BYTE)    -- Should be DATE!
DOJDOP VARCHAR2(100 BYTE)                   -- Should be DATE!
```

**Problems:**
- Cannot validate date values
- Cannot perform date calculations (age, tenure)
- Allows invalid dates: '99/99/9999'
- No timezone support
- Wastes storage space

**VPAS.sql - Correct:**
```sql
-- Always uses proper DATE type
FIRSTACCTDAY DATE
LASTACCTDAY DATE
CREATEDDATE DATE
REVISEDDATE DATE

-- Separate time component
CREATEDTIME NUMBER DEFAULT 0
REVISEDTIME NUMBER DEFAULT 0
```

**Verdict:** NBF has critical date storage issues; VPAS follows best practices

#### 4.2.3 NUMBER Data Types

**NBF.sql:**
```sql
NUMBER                    -- No precision
NUMBER(38, 0)             -- Too large
NUMBER(*, 0)              -- Asterisk notation
```

**VPAS.sql:**
```sql
NUMBER DEFAULT 0                  -- With default
NUMBER(17, 2) DEFAULT 0           -- Currency
NUMBER(21, 6) DEFAULT 0           -- Rates
```

**Verdict:** VPAS uses defaults consistently; NBF does not

### 4.3 Constraints

#### 4.3.1 NOT NULL Constraints

**Statistics:**
- NBF.sql: 76 NOT NULL constraints
- VPAS.sql: 575 NOT NULL constraints

**NBF.sql Issue:**
```sql
-- Audit columns NOT marked NOT NULL
CREATED_BY VARCHAR2(40 BYTE)        -- No NOT NULL
CREATED_DATE DATE                   -- No NOT NULL
```

**VPAS.sql:**
```sql
-- Consistent NOT NULL on key fields
CASENUMBER VARCHAR2(20 CHAR) NOT NULL
CARRID VARCHAR2(32 CHAR) NOT NULL
```

**Verdict:** VPAS enforces data integrity better

#### 4.3.2 CHECK Constraints

**NBF.sql - Wrong approach:**
```sql
-- Using CHECK instead of NOT NULL (INCORRECT!)
ALTER TABLE SECURITYUSER
ADD CONSTRAINT CHK_FNM_NNULL CHECK (FIRST_NAME IS NOT NULL);

-- Should be:
FIRST_NAME VARCHAR2(40 CHAR) NOT NULL
```

**Issue:** CHECK constraints have performance overhead; use NOT NULL directly

#### 4.3.3 Foreign Keys

**NBF.sql:** 11 foreign keys (minimal referential integrity)

**Missing Foreign Keys:**
```sql
-- Office codes not validated
USER_LOGIN_DETAILS.OFFICE_CODE     -- Should FK to OFFICE_HIERARCHY
USERADDITIONAL_OFFICES.OFFICE_CODE -- Should FK to OFFICE_HIERARCHY

-- User names not validated
USER_HISTORY.USER_NAME             -- Should FK to SECURITYUSER
```

**VPAS.sql:** 27 foreign keys (better but still incomplete)

**Verdict:** Both schemas need more foreign key constraints

#### 4.3.4 Default Values

**Statistics:**
- NBF.sql: 119 DEFAULT clauses
- VPAS.sql: 14,913 DEFAULT clauses

**NBF.sql Issues:**
```sql
EVENTDATE DATE DEFAULT to_date(sysdate)    -- Wrong syntax!
LOCK_COUNT NUMBER DEFAULT (0)              -- Unnecessary parentheses
```

**VPAS.sql:**
```sql
NUMBER DEFAULT 0                            -- Correct
DATE DEFAULT sysdate                        -- Correct
```

**Verdict:** VPAS uses defaults extensively and correctly

### 4.4 Patterns & Standards

#### 4.4.1 Audit Trail Pattern

**NBF.sql - Inconsistent:**
- Different table have 0-4 audit columns
- Three different naming patterns
- Many tables have NO audit columns:
  - GDS_MASTER_USER
  - SESSION_DATA
  - SECURITY_QUESTION
  - BCP_USER

**VPAS.sql - Consistent:**
- EVERY table has 6 audit columns
- Same pattern across all 825 tables
- Includes time component

**Verdict:** VPAS provides complete audit trail; NBF does not

#### 4.4.2 Versioning Pattern

**NBF.sql:**
- NO versioning pattern
- No PROGRESS_RECID
- No historical tracking

**VPAS.sql:**
- `PROGRESS_RECID NUMBER` on EVERY table (3,371 occurrences)
- Unique index on PROGRESS_RECID for each table
- Comprehensive version tracking

**Verdict:** Critical gap in NBF - no versioning support

#### 4.4.3 Soft Delete Pattern

**NBF.sql - Multiple patterns:**
```sql
ARCHIVE VARCHAR2(1 CHAR)           -- Some tables
ARCHIVE VARCHAR2(1 BYTE)           -- Different type
ARCHIVED_ON TIMESTAMP(6)           -- Different approach
DEACTIVATED_DATE DATE              -- Different field name
```

**VPAS.sql:**
```sql
ARCHIVEIND NUMBER DEFAULT 0        -- More consistent
```

**Verdict:** No standard soft delete pattern in either schema

### 4.5 Critical Issues Summary

#### Severity 1 (Critical - Data Integrity)

1. **Dates stored as VARCHAR2** (NBF.sql)
   - Cannot validate or calculate
   - Allows invalid data

2. **Missing Primary Keys**
   - GDS_MASTER_USER has no PK
   - Allows duplicate records

3. **Wrong constraint types**
   - CHECK constraints instead of NOT NULL
   - Performance impact

4. **Missing Foreign Keys**
   - Office codes unvalidated
   - Potential orphaned records

#### Severity 2 (High - Maintainability)

1. **Inconsistent audit columns**
   - Cannot track changes reliably
   - Different patterns across tables

2. **No versioning in NBF**
   - No historical tracking
   - No audit trail

3. **Mixed character semantics**
   - BYTE vs CHAR problems
   - Multi-byte character issues

#### Severity 3 (Medium - Performance)

1. **Missing indexes** on lookup columns
2. **Inconsistent naming** hampers maintenance
3. **Poor default value usage**

### 4.6 Standardization Scorecard

| Aspect | NBF.sql | VPAS.sql | Winner |
|--------|---------|----------|--------|
| Audit column names | Mixed (3 patterns) | Consistent | **VPAS** |
| Audit column count | 0-4 per table | 6 per table | **VPAS** |
| Audit column sizes | 20-40 mixed | 128 CHAR | **VPAS** |
| VARCHAR2 semantics | Mixed BYTE/CHAR | CHAR only | **VPAS** |
| Default values | Rare (119) | Extensive (14,913) | **VPAS** |
| NOT NULL usage | Minimal (76) | Extensive (575) | **VPAS** |
| PK naming | 5 patterns | Index-based | **VPAS** |
| Index naming | 5+ patterns | ## pattern | **VPAS** |
| Foreign keys | 11 (minimal) | 27 (better) | **VPAS** |
| Versioning | None | PROGRESS_RECID | **VPAS** |
| Date storage | VARCHAR2! | DATE | **VPAS** |

**Overall Standardization:**
- **VPAS:** A- (Excellent standardization)
- **NBF:** D+ (Poor standardization, needs remediation)

---

## 5. Recommendations

### 5.1 Immediate Actions (Critical Priority)

#### 5.1.1 Fix GDS_MASTER_USER Table

**Problem:** Missing PK, dates as VARCHAR2, no audit columns

**Solution:**
```sql
-- Convert date columns
ALTER TABLE QACONFIGADMIN.GDS_MASTER_USER
  ADD DATEOFBIRTH_NEW DATE;

UPDATE QACONFIGADMIN.GDS_MASTER_USER
  SET DATEOFBIRTH_NEW = TO_DATE(DATEOFBIRTH, 'DD/MM/YYYY')
  WHERE DATEOFBIRTH IS NOT NULL;

ALTER TABLE QACONFIGADMIN.GDS_MASTER_USER
  DROP COLUMN DATEOFBIRTH;

ALTER TABLE QACONFIGADMIN.GDS_MASTER_USER
  RENAME COLUMN DATEOFBIRTH_NEW TO DATEOFBIRTH;

-- Repeat for CURRENTOFFICEJOINDATE, DOJDOP

-- Add primary key
ALTER TABLE QACONFIGADMIN.GDS_MASTER_USER
  ADD CONSTRAINT GDS_MASTER_USER_PK PRIMARY KEY (IDKEY);

-- Add audit columns
ALTER TABLE QACONFIGADMIN.GDS_MASTER_USER ADD (
  CREATED_BY VARCHAR2(128 CHAR),
  CREATED_DATE DATE,
  LAST_MODIFIED_BY VARCHAR2(128 CHAR),
  LAST_MODIFIED_DATE DATE
);
```

#### 5.1.2 Fix CHECK Constraints

**Problem:** Using CHECK for NOT NULL validation

**Solution:**
```sql
-- Remove CHECK constraints
ALTER TABLE QACONFIGADMIN.SECURITYUSER
  DROP CONSTRAINT CHK_FNM_NNULL;
ALTER TABLE QACONFIGADMIN.SECURITYUSER
  DROP CONSTRAINT CHK_PSSWRD_NNULL;
ALTER TABLE QACONFIGADMIN.SECURITYUSER
  DROP CONSTRAINT CHK_ROLE_NNULL;

-- Add NOT NULL constraints
ALTER TABLE QACONFIGADMIN.SECURITYUSER
  MODIFY FIRST_NAME NOT NULL;
ALTER TABLE QACONFIGADMIN.SECURITYUSER
  MODIFY PASSWORD NOT NULL;
ALTER TABLE QACONFIGADMIN.SECURITYUSER
  MODIFY USER_ROLE_ID NOT NULL;
```

#### 5.1.3 Add Missing Foreign Keys

**Solution:**
```sql
-- Office code references
ALTER TABLE QACONFIGADMIN.USER_LOGIN_DETAILS
  ADD CONSTRAINT ULD_OFFICE_FK
  FOREIGN KEY (OFFICE_CODE)
  REFERENCES QACONFIGADMIN.OFFICE_HIERARCHY(OFFICE_CODE);

ALTER TABLE QACONFIGADMIN.USERADDITIONAL_OFFICES
  ADD CONSTRAINT UAO_OFFICE_FK
  FOREIGN KEY (OFFICE_CODE)
  REFERENCES QACONFIGADMIN.OFFICE_HIERARCHY(OFFICE_CODE);

-- User references
ALTER TABLE QACONFIGADMIN.USER_HISTORY
  ADD CONSTRAINT UH_USER_FK
  FOREIGN KEY (USER_NAME)
  REFERENCES QACONFIGADMIN.SECURITYUSER(USER_NAME);
```

### 5.2 Short-term Actions (High Priority)

#### 5.2.1 Standardize Audit Columns

**Adopt VPAS pattern across all NBF tables:**

```sql
-- Template for adding audit columns
ALTER TABLE <table_name> ADD (
  CREATED_BY VARCHAR2(128 CHAR),
  CREATED_DATE DATE DEFAULT SYSDATE,
  LAST_MODIFIED_BY VARCHAR2(128 CHAR),
  LAST_MODIFIED_DATE DATE DEFAULT SYSDATE
);

-- Apply to all tables missing audit columns
-- GDS_MASTER_USER, SESSION_DATA, SECURITY_QUESTION, etc.
```

#### 5.2.2 Standardize VARCHAR2 to CHAR Semantics

**Convert all BYTE to CHAR:**

```sql
-- Identify all VARCHAR2 BYTE columns
SELECT table_name, column_name, data_type, char_used
FROM user_tab_columns
WHERE data_type = 'VARCHAR2'
  AND char_used = 'B'
ORDER BY table_name, column_name;

-- Convert systematically
ALTER TABLE <table_name>
  MODIFY <column_name> VARCHAR2(<size> CHAR);
```

#### 5.2.3 Standardize Column Sizes

**Create standard sizes for common concepts:**

```sql
-- Standard sizes
USER_NAME: VARCHAR2(128 CHAR)
OFFICE_CODE: VARCHAR2(20 CHAR)
CREATED_BY: VARCHAR2(128 CHAR)
STATUS: VARCHAR2(20 CHAR)
DESCRIPTION: VARCHAR2(500 CHAR)

-- Apply consistently across all tables
```

#### 5.2.4 Normalize USER_ROLE Table

**Extract transitive dependencies:**

```sql
-- Create SYSTEM table
CREATE TABLE QACONFIGADMIN.SYSTEM (
  SYSTEM_CODE VARCHAR2(30) PRIMARY KEY,
  SYSTEM_NAME VARCHAR2(60) NOT NULL,
  CREATED_BY VARCHAR2(128 CHAR),
  CREATED_DATE DATE DEFAULT SYSDATE
);

-- Create USER_CATALOG table
CREATE TABLE QACONFIGADMIN.USER_CATALOG (
  USER_CODE VARCHAR2(30) PRIMARY KEY,
  USER_NAME VARCHAR2(60) NOT NULL,
  CREATED_BY VARCHAR2(128 CHAR),
  CREATED_DATE DATE DEFAULT SYSDATE
);

-- Migrate data
INSERT INTO QACONFIGADMIN.SYSTEM
SELECT DISTINCT SYSTEM_CODE, SYSTEM_NAME,
       CREATED_BY, CREATED_DATE
FROM QACONFIGADMIN.USER_ROLE;

INSERT INTO QACONFIGADMIN.USER_CATALOG
SELECT DISTINCT USER_CODE, USER_NAME,
       CREATED_BY, CREATED_DATE
FROM QACONFIGADMIN.USER_ROLE;

-- Drop columns from USER_ROLE
ALTER TABLE QACONFIGADMIN.USER_ROLE
  DROP (SYSTEM_NAME, USER_NAME);

-- Add foreign keys
ALTER TABLE QACONFIGADMIN.USER_ROLE
  ADD CONSTRAINT UR_SYSTEM_FK
  FOREIGN KEY (SYSTEM_CODE)
  REFERENCES QACONFIGADMIN.SYSTEM(SYSTEM_CODE);

ALTER TABLE QACONFIGADMIN.USER_ROLE
  ADD CONSTRAINT UR_CATALOG_FK
  FOREIGN KEY (USER_CODE)
  REFERENCES QACONFIGADMIN.USER_CATALOG(USER_CODE);
```

### 5.3 Long-term Actions (Medium Priority)

#### 5.3.1 Refactor ALPHANAME Table

**Separate person and company entities:**

```sql
-- Phase 1: Create new structure
CREATE TABLE QAVPASADMIN.ALPHA_ENTITY (
  NAMEID NUMBER PRIMARY KEY,
  RECORDTYPE VARCHAR2(32) NOT NULL,
  KEYNAME VARCHAR2(300),
  CITIZENSHIP VARCHAR2(32),
  CREATEDBY VARCHAR2(128 CHAR),
  CREATEDDATE DATE,
  REVISEDBY VARCHAR2(128 CHAR),
  REVISEDDATE DATE,
  PROGRESS_RECID NUMBER
);

CREATE TABLE QAVPASADMIN.ALPHA_PERSON (
  NAMEID NUMBER PRIMARY KEY,
  FIRSTNAME VARCHAR2(90),
  LASTNAME VARCHAR2(90),
  BIRTHDATE DATE,
  GENDER VARCHAR2(32),
  SSN VARCHAR2(22),
  FATHERNAME VARCHAR2(40),
  MOTHERNAME VARCHAR2(40),
  MARTIALSTATUS VARCHAR2(24),
  CONSTRAINT AP_ENTITY_FK FOREIGN KEY (NAMEID)
    REFERENCES QAVPASADMIN.ALPHA_ENTITY(NAMEID)
);

CREATE TABLE QAVPASADMIN.ALPHA_COMPANY (
  NAMEID NUMBER PRIMARY KEY,
  COMPANYNAME VARCHAR2(400),
  LEGALNAME VARCHAR2(400),
  ACRONYM VARCHAR2(16),
  COMPANYTYPE VARCHAR2(16),
  TAXNUMBER VARCHAR2(20),
  CONSTRAINT AC_ENTITY_FK FOREIGN KEY (NAMEID)
    REFERENCES QAVPASADMIN.ALPHA_ENTITY(NAMEID)
);

-- Phase 2: Migrate data
INSERT INTO ALPHA_ENTITY
SELECT NAMEID, RECORDTYPE, KEYNAME, CITIZENSHIP,
       CREATEDBY, CREATEDDATE, REVISEDBY, REVISEDDATE, PROGRESS_RECID
FROM ALPHANAME;

INSERT INTO ALPHA_PERSON
SELECT NAMEID, FIRSTNAME, LASTNAME, BIRTHDATE, GENDER,
       SSN, FATHERNAME, MOTHERNAME, MARTIALSTATUS
FROM ALPHANAME
WHERE RECORDTYPE = 'Person';

INSERT INTO ALPHA_COMPANY
SELECT NAMEID, COMPANYNAME, LEGALNAME, ACRONYM,
       COMPANYTYPE, TAXNUMBER
FROM ALPHANAME
WHERE RECORDTYPE = 'Company';

-- Phase 3: Update application code

-- Phase 4: Drop old table (after thorough testing)
-- DROP TABLE ALPHANAME;
```

#### 5.3.2 Refactor POLICY Table

**Separate policy, claims, and person relationships:**

```sql
-- Phase 1: Create normalized structure
CREATE TABLE QAVPASADMIN.POLICY_NEW (
  CELLID VARCHAR2(64) PRIMARY KEY,
  POLICYNUMBER VARCHAR2(24) NOT NULL,
  SUSPENDCODE VARCHAR2(32),
  PROCESSSTATUS VARCHAR2(32),
  POLTERMDATE DATE,
  -- Include only policy-specific fields
  CREATEDBY VARCHAR2(128 CHAR),
  CREATEDDATE DATE,
  REVISEDBY VARCHAR2(128 CHAR),
  REVISEDDATE DATE,
  PROGRESS_RECID NUMBER
);

CREATE TABLE QAVPASADMIN.POLICY_CLAIM (
  CLAIM_ID NUMBER PRIMARY KEY,
  CELLID VARCHAR2(64) NOT NULL,
  CLAIMSOURCE VARCHAR2(32),
  CLMRCVD DATE,
  CLMFRMRCVD DATE,
  DEFRULE VARCHAR2(32),
  CLEARINGDATE DATE,
  CREATEDBY VARCHAR2(128 CHAR),
  CREATEDDATE DATE,
  REVISEDBY VARCHAR2(128 CHAR),
  REVISEDDATE DATE,
  PROGRESS_RECID NUMBER,
  CONSTRAINT PC_POLICY_FK FOREIGN KEY (CELLID)
    REFERENCES QAVPASADMIN.POLICY_NEW(CELLID)
);

CREATE TABLE QAVPASADMIN.POLICY_PERSON_ROLE (
  CELLID VARCHAR2(64) NOT NULL,
  NAMEID NUMBER NOT NULL,
  ROLE_TYPE VARCHAR2(32) NOT NULL,
  TERMINATION_DATE DATE,
  CREATEDBY VARCHAR2(128 CHAR),
  CREATEDDATE DATE,
  PRIMARY KEY (CELLID, NAMEID, ROLE_TYPE),
  CONSTRAINT PPR_POLICY_FK FOREIGN KEY (CELLID)
    REFERENCES QAVPASADMIN.POLICY_NEW(CELLID),
  CONSTRAINT PPR_NAME_FK FOREIGN KEY (NAMEID)
    REFERENCES QAVPASADMIN.ALPHANAME(NAMEID)
);

CREATE TABLE QAVPASADMIN.DEATH_CERTIFICATE (
  CERT_ID NUMBER PRIMARY KEY,
  CELLID VARCHAR2(64) NOT NULL,
  DECEASED_NAMEID NUMBER NOT NULL,
  DTHCERTRCVD DATE,
  DTHCERTSIGNED DATE,
  CODCATEGORY VARCHAR2(150),
  CODCAUSES VARCHAR2(150),
  CREATEDBY VARCHAR2(128 CHAR),
  CREATEDDATE DATE,
  REVISEDBY VARCHAR2(128 CHAR),
  REVISEDDATE DATE,
  PROGRESS_RECID NUMBER,
  CONSTRAINT DC_POLICY_FK FOREIGN KEY (CELLID)
    REFERENCES QAVPASADMIN.POLICY_NEW(CELLID),
  CONSTRAINT DC_NAME_FK FOREIGN KEY (DECEASED_NAMEID)
    REFERENCES QAVPASADMIN.ALPHANAME(NAMEID)
);

-- Phase 2: Migrate data (complex - requires careful mapping)

-- Phase 3: Update application code

-- Phase 4: Drop old table (after testing)
```

#### 5.3.3 Refactor PAYMENT_MASTER Table

**Normalize tax structure:**

```sql
-- Phase 1: Create normalized structure
CREATE TABLE QAVPASADMIN.PAYMENT_MASTER_NEW (
  RECEIPT_NUMBER NUMBER PRIMARY KEY,
  PAYEE_TYPE VARCHAR2(15),
  POLICY_NUMBER VARCHAR2(64),
  PREMIUM_AMOUNT NUMBER(17,2),
  AMOUNT_PAID NUMBER(17,2),
  RECEIPT_DATE DATE,
  CREATEDBY VARCHAR2(128 CHAR),
  CREATEDDATE DATE,
  REVISEDBY VARCHAR2(128 CHAR),
  REVISEDDATE DATE,
  PROGRESS_RECID NUMBER
);

CREATE TABLE QAVPASADMIN.PAYMENT_TAX_DETAIL (
  RECEIPT_NUMBER NUMBER NOT NULL,
  TAX_TYPE VARCHAR2(32) NOT NULL,
  TAX_CATEGORY VARCHAR2(20) NOT NULL,
  TAX_RATE NUMBER(5,2),
  TAX_AMOUNT NUMBER(17,3),
  CREATEDBY VARCHAR2(128 CHAR),
  CREATEDDATE DATE,
  PRIMARY KEY (RECEIPT_NUMBER, TAX_TYPE, TAX_CATEGORY),
  CONSTRAINT PTD_PAYMENT_FK FOREIGN KEY (RECEIPT_NUMBER)
    REFERENCES QAVPASADMIN.PAYMENT_MASTER_NEW(RECEIPT_NUMBER)
);

-- Create view for backward compatibility
CREATE VIEW QAVPASADMIN.PAYMENT_TOTALS AS
SELECT
  pm.RECEIPT_NUMBER,
  pm.PREMIUM_AMOUNT,
  SUM(CASE WHEN ptd.TAX_CATEGORY = 'INITIAL'
      THEN ptd.TAX_AMOUNT ELSE 0 END) as TOTAL_INIT_TAX,
  SUM(CASE WHEN ptd.TAX_CATEGORY = 'RENEWAL'
      THEN ptd.TAX_AMOUNT ELSE 0 END) as TOTAL_RENEWAL_TAX,
  SUM(ptd.TAX_AMOUNT) as TOTAL_TAX,
  pm.PREMIUM_AMOUNT + SUM(ptd.TAX_AMOUNT) as TOTAL_AMOUNT
FROM PAYMENT_MASTER_NEW pm
LEFT JOIN PAYMENT_TAX_DETAIL ptd
  ON pm.RECEIPT_NUMBER = ptd.RECEIPT_NUMBER
GROUP BY pm.RECEIPT_NUMBER, pm.PREMIUM_AMOUNT;

-- Phase 2: Migrate data

-- Phase 3: Update application code

-- Phase 4: Drop old table
```

#### 5.3.4 Add Versioning to NBF Schema

**Implement PROGRESS_RECID pattern:**

```sql
-- Add to all tables
ALTER TABLE <table_name> ADD PROGRESS_RECID NUMBER;

-- Create sequence
CREATE SEQUENCE QACONFIGADMIN.PROGRESS_SEQ
  START WITH 1
  INCREMENT BY 1
  NOCACHE;

-- Create unique index
CREATE UNIQUE INDEX QACONFIGADMIN.<table_name>##PROGRESS_RECID
  ON QACONFIGADMIN.<table_name> (PROGRESS_RECID ASC);

-- Create trigger to auto-populate
CREATE OR REPLACE TRIGGER QACONFIGADMIN.<table_name>_PROGRESS_TRG
BEFORE INSERT ON QACONFIGADMIN.<table_name>
FOR EACH ROW
BEGIN
  IF :NEW.PROGRESS_RECID IS NULL THEN
    SELECT PROGRESS_SEQ.NEXTVAL INTO :NEW.PROGRESS_RECID FROM DUAL;
  END IF;
END;
/

-- Apply to all NBF tables
```

### 5.4 Standardization Checklist

**For any new table or modification:**

- [ ] Table name follows standard pattern
- [ ] Primary key named consistently (`TABLENAME_PK` or index approach)
- [ ] All VARCHAR2 uses CHAR semantics
- [ ] Consistent column sizes for similar data types
- [ ] Dates are DATE type, never VARCHAR2
- [ ] Numbers have appropriate precision with defaults
- [ ] Audit columns present and consistent:
  - [ ] CREATED_BY VARCHAR2(128 CHAR)
  - [ ] CREATED_DATE DATE DEFAULT SYSDATE
  - [ ] LAST_MODIFIED_BY VARCHAR2(128 CHAR)
  - [ ] LAST_MODIFIED_DATE DATE DEFAULT SYSDATE
- [ ] PROGRESS_RECID NUMBER (for versioning)
- [ ] Appropriate NOT NULL constraints
- [ ] Foreign keys defined with consistent naming
- [ ] Indexes named consistently (`TABLENAME_COLUMNS_IDX`)
- [ ] Default values on appropriate columns
- [ ] Soft delete pattern if needed (ARCHIVE VARCHAR2(1))
- [ ] No repeating groups (normalized to 3NF minimum)
- [ ] No transitive dependencies

### 5.5 Naming Standards Document

**Create and enforce these standards:**

#### Table Names
- Use uppercase with underscores: `USER_ROLE`, `OFFICE_HIERARCHY`
- Avoid abbreviations unless clear: `QUEUE_DETAILS` not `Q_DTLS`
- Singular nouns: `USER` not `USERS`

#### Column Names
- Use uppercase with underscores
- Standard prefixes/suffixes:
  - Dates: `_DATE` suffix (CREATED_DATE, MODIFIED_DATE)
  - Flags: `_IND` or `_FLAG` suffix (ARCHIVE_IND)
  - Codes: `_CODE` suffix (OFFICE_CODE, SYSTEM_CODE)
  - IDs: `_ID` suffix (USER_ID, POLICY_ID)

#### Constraint Names
- Primary keys: `TABLENAME_PK`
- Foreign keys: `TABLENAME_REFTABLE_FK` or `TBL_REFTBL_FK`
- Unique constraints: `TABLENAME_COLUMNS_UK`
- Check constraints: `TABLENAME_COLUMN_CHK`

#### Index Names
- Primary key indexes: `TABLENAME##MAIN_IDX`
- Business indexes: `TABLENAME##COLUMN_IDX`
- Composite indexes: `TABLENAME##COL1_COL2_IDX`

---

## 6. Appendices

### 6.1 Complete Table Inventory

#### QACONFIGADMIN Schema (32 tables)

**User & Security (9 tables)**
- SECURITYUSER
- USER_ROLE
- ROLE_MENU_XREF
- GDS_MASTER_USER
- SESSION_DATA
- SECURITY_QUESTION
- QNS_ANS_USER
- USER_HISTORY
- USER_LOGIN_DETAILS

**Office Management (5 tables)**
- OFFICE_HIERARCHY
- OFFICE_HIERARCHY_CHA
- OPERATION_CENTER_DETAILS
- OFFICE_GST
- MCCAMISH_CSI_MAPPING

**Queue & Workflow (4 tables)**
- QUEUE_DETAILS
- QUEUE_USERS
- OFFICE_QUEUE_MAPPING
- DESIGNATION_QUEUE_MAPPING

**Configuration (7 tables)**
- CONSTANTSNAME
- CONSTANTSVALUE
- BRMS_PARAMS
- MENU
- DOP_DESIGNATION
- PRINTER_MAINTENANCE
- PRINTER_FUNCTIONALITIES

**Other (7 tables)**
- WF_BATCH_FILE_MASTER
- WF_BATCH_FILE_IN_DETAILS
- WF_BATCH_FILE_PROCESSED_DET
- POLRENEWALSMS
- HRMS_USER
- HRMS_LEAVEDETAILS
- BCP_USER

#### QAVPASADMIN Schema (825 tables)

**Major Categories:**
1. Core Policy (102 tables) - CE* prefix
2. Alpha Master Data (43 tables) - ALPHA* prefix
3. Product & Carrier (62 tables)
4. Rate Tables (134 tables) - RT* prefix
5. Agent & Commission (29 tables)
6. Billing (67 tables)
7. Payment (25 tables)
8. Accounting (13 tables)
9. Disbursement (13 tables)
10. Suspense (4 tables)
11. Pending Events (9 tables)
12. Batch (16 tables)
13. Policy/Case (9 tables)
14. External Systems (10 tables)
15. Security (17 tables)
16. Materialized Views (84 tables)
17. Supporting tables (200+ tables)

### 6.2 API Endpoint Summary

#### Data Entry API (50+ endpoints)
- POST /dataEntry/saveProposalDetails
- PUT /dataEntry/updateProposalDetails
- GET /dataEntry/getProposalDetails/{proposalNumber}
- POST /dataEntry/saveNomineeDetails
- POST /dataEntry/assignMedicalExaminer
- GET /inbox
- PUT /inbox/status_update
- PUT /inbox/allocate_to_cpc
- [Additional endpoints for all proposal sections]

#### Quote API (15+ endpoints)
- POST /quote/calculatePremium
- POST /quote/saveQuote
- GET /quote/getQuoteDetails/{quoteNumber}
- GET /quote/searchPolicy/{policyNumber}
- POST /quote/indexProposal
- GET /quote/products/{product_region}
- GET /indexing/offices/circles
- [Additional product and office endpoints]

#### Quality Check API (20+ endpoints)
- GET /qc/getInbox
- GET /qc/getProposalForQC/{serviceRequestId}
- POST /qc/submitQCDecision
- GET /qc/getQCHistory/{serviceRequestId}
- [Additional view endpoints for all sections]

#### Approval API (15+ endpoints)
- GET /approval/getPendingApprovals
- GET /approval/getApprovalDetails/{serviceRequestId}
- POST /approval/submitApprovalDecision
- GET /approval/getApprovalHistory
- POST /approval/reassignApproval
- [Additional endpoints]

### 6.3 References

**Database Design Best Practices:**
- Oracle Database Design Guide
- Database Normalization (Codd, 1970-1974)
- Oracle Naming Conventions
- RESTful API Design Principles

**Related Documents:**
- NBF Workflow with DB.docx
- POLI RULES - 2011
- McCamish System Documentation

---

## Document Control

**Version:** 1.0
**Date:** 2025-11-17
**Status:** Final
**Author:** Claude (AI Analysis)
**Classification:** Internal

**Revision History:**
- 2025-11-17: Initial comprehensive analysis

**Distribution:**
- Development Team
- Database Administrators
- System Architects
- Project Management

---

**End of Report**
