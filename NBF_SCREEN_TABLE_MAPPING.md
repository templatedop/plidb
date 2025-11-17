# NBF Screen to Database Table Mapping Analysis

**Source:** NBF Workflow with DB.docx
**Date:** 2025-11-17

## Critical Discovery

The actual NBF implementation uses a **third schema: QANBFADMIN** which was NOT present in the SQL files analyzed (NBF.sql and VPAS.sql).

---

## Complete Screen to Table Mapping

| Sl.No | Page | Screen Name | Schema | Table Names |
|-------|------|-------------|--------|-------------|
| 1 | 25 | Premium Calculation | qavpasadmin | rtpremsel, prdmktinfoext |
| 2 | 30 | Printing Premium Receipt | qavpasadmin | payment_master, payment_details |
| 3 | 34 | Application Search | qavpasadmin | alpha_service_request, alpha_service_req_stage |
| 4 | 49 | Navigation of Update Information | **qanbfadmin** | **application** |
| 5 | 53 | Details for Insured | **qanbfadmin** | **person, party, phone** |
| 6 | 62 | Insured Address | **qanbfadmin** | **address** |
| 7 | 65 | Insured Phone Details | **qanbfadmin** | **phone** |
| 8 | 67 | Proposer Details | **qanbfadmin** | **application, address, organization, employment_details** |
| 9 | 74 | Policy Information | **qanbfadmin** | **application** |
| 10 | 77 | Nominations | **qanbfadmin** | **person, relation** |
| 11 | 81 | Base Coverage | **qanbfadmin** | **coverage** |
| 12 | 87 | Premium Information | qavpasadmin | payment_master |
| 13 | 92 | Agent Details | **qanbfadmin** | **application** |
| 14 | 95 | Medical Information | **qanbfadmin** | **medicaldetails** |
| 15 | 101 | Good Order Status | **qanbfadmin** | **application_nigo** |
| 16 | 121 | Approving a Proposal | **qanbfadmin** | **verified_by** |

---

## Schema Distribution

### QANBFADMIN Schema (New Discovery!) - 12 unique tables
**Purpose:** NBF-specific transactional data

1. **application** - Main application/proposal entity
2. **person** - Person/customer master
3. **party** - Party roles
4. **phone** - Phone/contact details
5. **address** - Address information
6. **organization** - Organization details
7. **employment_details** - Employment information
8. **coverage** - Coverage/policy details
9. **medicaldetails** - Medical examination data
10. **application_nigo** - NIGO (Not In Good Order) tracking
11. **relation** - Person relationships (nominations)
12. **verified_by** - Approval/verification tracking

### QAVPASADMIN Schema - 4 tables used
**Purpose:** Product catalog, rating, and payment processing

1. **rtpremsel** - Rate table for premium selection
2. **prdmktinfoext** - Product marketing information
3. **payment_master** - Payment header
4. **payment_details** - Payment line items
5. **alpha_service_request** - Service request master
6. **alpha_service_req_stage** - Service request stages

### QACONFIGADMIN Schema - Not used in screens
**Purpose:** Configuration only (user management, queues, office hierarchy)

---

## Analysis: API Specs vs. Actual Implementation

### MAJOR DISCREPANCY FOUND

**API Specifications Reference:**
- QAVPASADMIN.ALPHANAME (for person data)
- QAVPASADMIN.ALPHAADDRESS (for address)
- QAVPASADMIN.ALPHAPHONE (for phone)
- QAVPASADMIN.ALPHAEMP (for employment)

**Actual Screen Implementation Uses:**
- **QANBFADMIN.PERSON** (for person data)
- **QANBFADMIN.ADDRESS** (for address)
- **QANBFADMIN.PHONE** (for phone)
- **QANBFADMIN.EMPLOYMENT_DETAILS** (for employment)

### Implications

This suggests one of three scenarios:

#### Scenario 1: QANBFADMIN is a Staging/Working Schema
- NBF uses QANBFADMIN for data entry and workflow
- Data is migrated to QAVPASADMIN.ALPHA* tables after approval
- QANBFADMIN acts as a temporary workspace

#### Scenario 2: Missing Schema Definition
- QANBFADMIN schema exists but SQL file not provided
- This is the actual NBF implementation schema
- Integration/ETL process moves data between schemas

#### Scenario 3: API Specifications Don't Match Implementation
- API specs are outdated or theoretical
- Actual implementation uses different tables
- Documentation-code mismatch

---

## Comparison: QANBFADMIN vs. QAVPASADMIN Tables

### Person/Customer Data

| QANBFADMIN | QAVPASADMIN | Purpose |
|------------|-------------|---------|
| **person** | ALPHANAME | Person/customer master |
| **party** | (not present) | Party role management |
| **phone** | ALPHAPHONE | Contact information |
| **address** | ALPHAADDRESS | Address details |
| **employment_details** | ALPHAEMP | Employment information |

**Observation:** QANBFADMIN has simplified, clearer table names

### Application/Proposal Data

| QANBFADMIN | QAVPASADMIN | Purpose |
|------------|-------------|---------|
| **application** | ALPHA_SERVICE_REQUEST | Main application entity |
| **application_nigo** | (not present) | NIGO error tracking |
| **coverage** | (multiple tables) | Coverage details |
| **medicaldetails** | CEMEDICALEXAMINER | Medical examination |
| **relation** | ALPHANAMEREL | Person relationships |
| **verified_by** | (not present) | Approval tracking |

**Observation:** QANBFADMIN appears more normalized and NBF-specific

---

## Screen-by-Screen Analysis

### Screen 1: Premium Calculation (Page 25)
**Tables:** qavpasadmin.rtpremsel, qavpasadmin.prdmktinfoext

**Purpose:** Calculate premium based on product, age, sum assured

**Operations:**
- READ from rtpremsel - Rate table lookup
- READ from prdmktinfoext - Product rebate/discount information

**API Mapping:** Quote API - POST /quote/calculatePremium

---

### Screen 2: Printing Premium Receipt (Page 30)
**Tables:** qavpasadmin.payment_master, qavpasadmin.payment_details

**Purpose:** Generate premium payment receipt

**Operations:**
- INSERT into payment_master - Header record
- INSERT into payment_details - Line item details

**API Mapping:** Data Entry API - POST /premium/printing

---

### Screen 3: Application Search (Page 34)
**Tables:** qavpasadmin.alpha_service_request, alpha_service_req_stage

**Purpose:** Search for existing applications

**Operations:**
- READ from alpha_service_request - Search applications
- READ from alpha_service_req_stage - Get current stage

**API Mapping:** Data Entry API - POST /applications/search

---

### Screen 4: Navigation of Update Information (Page 49)
**Tables:** **qanbfadmin.application**

**Purpose:** Main application/proposal navigation

**Operations:**
- READ application - Get proposal details
- UPDATE application - Save changes

**API Mapping:** ??? (Not clear from API specs)

**CRITICAL:** This is the first use of QANBFADMIN schema

---

### Screen 5: Details for Insured (Page 53)
**Tables:** **qanbfadmin.person, party, phone**

**Purpose:** Enter insured person details

**Operations:**
- INSERT/UPDATE person - Person master data
- INSERT/UPDATE party - Party role (as insured)
- INSERT/UPDATE phone - Contact details

**API Mapping:** Data Entry API - PUT /proposals/{proposalNumber}/insured

**Discrepancy:** API spec mentions ALPHANAME, but screen uses PERSON

---

### Screen 6: Insured Address (Page 62)
**Tables:** **qanbfadmin.address**

**Purpose:** Enter insured address

**Operations:**
- INSERT/UPDATE address - Address details

**API Mapping:** Data Entry API - PUT /proposals/{proposalNumber}/address

**Discrepancy:** API spec mentions ALPHAADDRESS, but screen uses ADDRESS

---

### Screen 7: Insured Phone Details (Page 65)
**Tables:** **qanbfadmin.phone**

**Purpose:** Enter contact information

**Operations:**
- INSERT/UPDATE phone - Phone/email/contact

**API Mapping:** Data Entry API - PUT /proposals/{proposalNumber}/contacts

**Discrepancy:** API spec mentions ALPHAPHONE, but screen uses PHONE

---

### Screen 8: Proposer Details (Page 67)
**Tables:** **qanbfadmin.application, address, organization, employment_details**

**Purpose:** Enter proposer information

**Operations:**
- UPDATE application - Proposer link
- INSERT/UPDATE address - Proposer address
- INSERT/UPDATE organization - Organization details
- INSERT/UPDATE employment_details - Employment info

**API Mapping:** Data Entry API - PUT /proposals/{proposalNumber}/proposer_details

**Discrepancy:** API spec mentions ALPHAEMP, but screen uses EMPLOYMENT_DETAILS

---

### Screen 9: Policy Information (Page 74)
**Tables:** **qanbfadmin.application**

**Purpose:** Enter policy details (coverage, term, sum assured)

**Operations:**
- UPDATE application - Policy information fields

**API Mapping:** Data Entry API - PUT /proposals/{proposalNumber}/policy_information

---

### Screen 10: Nominations (Page 77)
**Tables:** **qanbfadmin.person, relation**

**Purpose:** Enter nominee details

**Operations:**
- INSERT/UPDATE person - Nominee as person
- INSERT relation - Relationship to insured

**API Mapping:** Data Entry API - PUT /proposals/{proposalNumber}/nomination

**Discrepancy:** API spec mentions ALPHANAMEREL, but screen uses RELATION

---

### Screen 11: Base Coverage (Page 81)
**Tables:** **qanbfadmin.coverage**

**Purpose:** Enter coverage details

**Operations:**
- INSERT/UPDATE coverage - Coverage information

**API Mapping:** Data Entry API - PUT /proposals/{proposalNumber}/base-coverage

---

### Screen 12: Premium Information (Page 87)
**Tables:** qavpasadmin.payment_master

**Purpose:** Enter premium payment details

**Operations:**
- UPDATE payment_master - Premium information

**API Mapping:** Data Entry API - PUT /proposals/{proposalNumber}/premium_information

---

### Screen 13: Agent Details (Page 92)
**Tables:** **qanbfadmin.application**

**Purpose:** Enter agent information

**Operations:**
- UPDATE application - Agent ID and details

**API Mapping:** Data Entry API - PUT /proposals/{proposalNumber}/agent

---

### Screen 14: Medical Information (Page 95)
**Tables:** **qanbfadmin.medicaldetails**

**Purpose:** Enter medical examination details

**Operations:**
- INSERT/UPDATE medicaldetails - Medical exam data

**API Mapping:** Data Entry API - PUT /proposals/{proposalNumber}/medical_information

**Discrepancy:** API spec mentions CEMEDICALEXAMINER, but screen uses MEDICALDETAILS

---

### Screen 15: Good Order Status (Page 101)
**Tables:** **qanbfadmin.application_nigo**

**Purpose:** Track NIGO (Not In Good Order) errors

**Operations:**
- INSERT application_nigo - Error records
- UPDATE application_nigo - Resolution status

**API Mapping:** Data Entry API - PUT /proposals/{proposalNumber}/good-order_requirement

**Note:** This is a unique NBF table not present in VPAS schema

---

### Screen 16: Approving a Proposal (Page 121)
**Tables:** **qanbfadmin.verified_by**

**Purpose:** Approval workflow tracking

**Operations:**
- INSERT verified_by - Approval record
- UPDATE verified_by - Approval decision

**API Mapping:** Approval API - PUT /approval/submitApprovalDecision

---

## Entity Relationship Model (QANBFADMIN)

Based on the screen mappings, here's the inferred ERD:

```
APPLICATION (Main Entity)
├── PERSON (1:N - Insured, Proposer, Nominees)
│   ├── PARTY (1:N - Roles)
│   ├── PHONE (1:N - Contacts)
│   ├── ADDRESS (1:N - Addresses)
│   ├── EMPLOYMENT_DETAILS (1:N - Employment)
│   └── RELATION (M:N - Relationships via PERSON)
├── ORGANIZATION (1:N - Employer)
├── COVERAGE (1:N - Policy coverage)
├── MEDICALDETAILS (1:1 - Medical exam)
├── APPLICATION_NIGO (1:N - Error tracking)
└── VERIFIED_BY (1:N - Approval chain)

PAYMENT_MASTER (qavpasadmin)
└── PAYMENT_DETAILS (1:N)

ALPHA_SERVICE_REQUEST (qavpasadmin)
└── ALPHA_SERVICE_REQ_STAGE (1:N)
```

---

## Data Flow Analysis

### NBF Workflow Data Flow

```
1. INDEXING
   ├── Insert into qavpasadmin.ALPHA_SERVICE_REQUEST
   ├── Insert into qavpasadmin.PAYMENT_MASTER (initial premium)
   └── Create proposal number

2. DATA ENTRY
   ├── Insert into qanbfadmin.APPLICATION
   ├── Insert into qanbfadmin.PERSON (Insured, Proposer, Nominees)
   ├── Insert into qanbfadmin.PARTY (Roles)
   ├── Insert into qanbfadmin.ADDRESS
   ├── Insert into qanbfadmin.PHONE
   ├── Insert into qanbfadmin.EMPLOYMENT_DETAILS
   ├── Insert into qanbfadmin.ORGANIZATION
   ├── Insert into qanbfadmin.COVERAGE
   ├── Insert into qanbfadmin.MEDICALDETAILS
   ├── Insert into qanbfadmin.RELATION (Nominations)
   └── Track errors in qanbfadmin.APPLICATION_NIGO

3. QUALITY CHECK
   ├── Read from qanbfadmin.APPLICATION
   ├── Validate against qanbfadmin.APPLICATION_NIGO
   └── Update qavpasadmin.ALPHA_SERVICE_REQ_STAGE

4. APPROVAL
   ├── Insert into qanbfadmin.VERIFIED_BY
   └── Update qavpasadmin.ALPHA_SERVICE_REQ_STAGE

5. POLICY ISSUANCE (Post-Approval)
   └── ETL Process: QANBFADMIN → QAVPASADMIN
       ├── APPLICATION → POLICY
       ├── PERSON → ALPHANAME
       ├── ADDRESS → ALPHAADDRESS
       ├── PHONE → ALPHAPHONE
       ├── EMPLOYMENT_DETAILS → ALPHAEMP
       └── Create POLICY record in VPAS
```

---

## Critical Findings

### 1. Missing Schema (QANBFADMIN)
- **Status:** SQL file NOT provided
- **Impact:** Cannot analyze normalization, standardization
- **Risk:** High - Core NBF schema not documented

### 2. API Specification Mismatch
- **Issue:** API specs reference QAVPASADMIN.ALPHA* tables
- **Reality:** Screens use QANBFADMIN tables
- **Impact:** API documentation doesn't match implementation

### 3. Dual Schema Architecture
- **Pattern:** QANBFADMIN for data entry, QAVPASADMIN for policy administration
- **Integration:** Likely ETL/migration process post-approval
- **Benefit:** Separation of concerns (transactional vs. master data)

### 4. Table Name Improvements
- **QANBFADMIN:** Clean names (PERSON, ADDRESS, PHONE)
- **QAVPASADMIN:** Prefixed names (ALPHANAME, ALPHAADDRESS, ALPHAPHONE)
- **Assessment:** QANBFADMIN naming is clearer and more intuitive

---

## Recommendations

### Immediate Actions

1. **Obtain QANBFADMIN Schema SQL File**
   - Request from development team
   - Analyze normalization and standardization
   - Document complete table structures

2. **Update API Specifications**
   - Correct table references in API docs
   - Document QANBFADMIN → QAVPASADMIN mapping
   - Clarify which endpoints use which schema

3. **Document ETL Process**
   - How data moves from QANBFADMIN to QAVPASADMIN
   - When migration occurs (post-approval?)
   - Data transformation rules

### Analysis Needed

4. **Schema Comparison**
   - Compare QANBFADMIN.APPLICATION vs. QAVPASADMIN.ALPHA_SERVICE_REQUEST
   - Compare QANBFADMIN.PERSON vs. QAVPASADMIN.ALPHANAME
   - Identify field mappings

5. **Data Integrity**
   - How are foreign keys managed across schemas?
   - What happens to QANBFADMIN data after policy issuance?
   - Are QANBFADMIN tables archived or purged?

6. **Performance Analysis**
   - Is QANBFADMIN optimized for OLTP (data entry)?
   - Is QAVPASADMIN optimized for OLAP (reporting)?
   - Cross-schema query performance?

---

## Questions for Development Team

1. Can you provide the QANBFADMIN schema SQL file?
2. When was QANBFADMIN schema created and why?
3. How does data migrate from QANBFADMIN to QAVPASADMIN?
4. Are the API specifications current or outdated?
5. Is QANBFADMIN data retained after migration or deleted?
6. How are foreign key relationships managed between schemas?
7. Are there any views or synonyms that bridge the schemas?
8. What is the role of QACONFIGADMIN in the actual screens?
9. Is there a fourth schema we should know about?
10. Are there stored procedures or packages for data migration?

---

## Revised Architecture Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                    PLI NBF SYSTEM                            │
└─────────────────────────────────────────────────────────────┘

┌──────────────┐      ┌──────────────┐      ┌──────────────┐
│ PRESENTATION │      │   API LAYER  │      │   DATABASE   │
│    LAYER     │      │              │      │    LAYER     │
└──────────────┘      └──────────────┘      └──────────────┘
      │                      │                      │
      │                      │                      │
┌─────▼──────┐        ┌─────▼──────┐        ┌─────▼──────┐
│ NBF Screens│◄──────►│ REST APIs  │◄──────►│QANBFADMIN  │
│  (16)      │        │  (100+)    │        │ (12 tables)│
│            │        │            │        │            │
│- Premium   │        │- Data Entry│        │- application
│- Search    │        │- Quote     │        │- person    │
│- Insured   │        │- QC        │        │- address   │
│- Proposer  │        │- Approval  │        │- phone     │
│- Nomination│        │            │        │- coverage  │
│- Medical   │        │            │        │- nigo      │
│- Approval  │        │            │        │- verified_by
└────────────┘        └────────────┘        └──────┬─────┘
                                                    │
                                                    │ ETL
                                              (Post-Approval)
                                                    │
                                             ┌──────▼─────┐
                                             │QAVPASADMIN │
                                             │ (825 tables│
                                             │            │
                                             │- POLICY    │
                                             │- ALPHANAME │
                                             │- PAYMENT   │
                                             │- AGENT     │
                                             └──────┬─────┘
                                                    │
                                             ┌──────▼─────┐
                                             │QACONFIGADMIN
                                             │ (32 tables)│
                                             │            │
                                             │- Users     │
                                             │- Queues    │
                                             │- Offices   │
                                             └────────────┘
```

---

## Next Steps

1. **Obtain QANBFADMIN.sql** and analyze
2. **Map all fields** between QANBFADMIN and QAVPASADMIN tables
3. **Update DATABASE_API_ANALYSIS.md** with corrected mappings
4. **Create data dictionary** for QANBFADMIN schema
5. **Document ETL/migration process** from NBF to VPAS
6. **Verify API specifications** against actual implementation

---

**End of Analysis**

**Status:** Incomplete - QANBFADMIN schema not available for analysis
**Date:** 2025-11-17
**Analyst:** Claude
