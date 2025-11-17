# NBF Complete Workflow Analysis

**Project:** Postal Life Insurance - New Business Fulfillment
**Date:** 2025-11-17
**Source:** NBF Workflow Diagram

---

## Table of Contents

1. [Workflow Overview](#1-workflow-overview)
2. [Stage-by-Stage Analysis](#2-stage-by-stage-analysis)
3. [Database Operations by Stage](#3-database-operations-by-stage)
4. [API Mappings by Stage](#4-api-mappings-by-stage)
5. [State Transitions](#5-state-transitions)
6. [Child Workflows](#6-child-workflows)
7. [Integration Points](#7-integration-points)

---

## 1. Workflow Overview

### Complete NBF Lifecycle

```
Quote → Payment → Indexing → Data Entry → Document Upload →
Quality Check → Underwriting → Approval →
[Policy Creation | Refund | Deferred]
```

### Workflow Stages (10 Main Stages)

| Stage | Type | System | Trigger | Output |
|-------|------|--------|---------|--------|
| 1. Quote & Payment | Automatic | NBF + CEPT IT2.0 | User Request | Premium Receipt |
| 2. Indexing | Automatic | NBF | Payment Confirmation | Application/SR Created |
| 3. Data Entry | Wait | NBF | Manual Signal | Data Entry Completed |
| 4. Document Upload | Wait | NBF/ECMS | Manual Signal | Documents Uploaded |
| 5. Quality Check | Decision | NBF | Document Upload Signal | QC Verified / NIGO |
| 6. Re-Entry Loop | Conditional | NBF | NIGO Signal | Return to Data Entry |
| 7. Underwriting | Wait | NBF | QC Verified | Underwriting Completed |
| 8. Approval | Decision | NBF | UW Completed | Approved/Rejected/Deferred |
| 9. Policy Creation | Automatic | VPAS | Approval (Approved) | Policy Issued |
| 10. Refund/Deferred | Automatic | CEPT IT2.0 / NBF | Approval (Rejected/Deferred) | Refund/Timer |

---

## 2. Stage-by-Stage Analysis

### Stage 1: Quote & Payment

#### Activities

1. **NBF_Get_Quote API** (Calculate Premium)
   - Input: Product, Age, Sum Assured, Term, Frequency
   - Output: Premium Amount, Rebate, Tax breakdown

2. **Display Quote** to User/Portal/Counter App
   - Show premium breakdown
   - Allow product selection

3. **CEPT IT2.0 Payment Gateway** - Collect Initial Premium
   - Payment modes: Online, UPI, Card, Cash, Cheque
   - Integration with Payment Service

4. **Payment Confirmation** via Payment Service
   - Generate Receipt
   - Generate Transaction Reference
   - Update payment status

#### Database Operations

**QAVPASADMIN Tables:**
- **READ:** `rtpremsel` - Premium rate lookup
- **READ:** `prdmktinfoext` - Product rebate information
- **INSERT:** `payment_master` - Payment header
- **INSERT:** `payment_details` - Payment line items

#### API Endpoints

- **POST** `/quote/calculatePremium` (Quote API)
- **POST** `/quote/saveQuote` (Quote API)
- **POST** `/premium/printing` (Data Entry API)

#### Signals/Events

- **OUTPUT:** `payment_confirmed` event → Triggers Indexing

---

### Stage 2: Indexing – Create Application/SR

#### Activities

1. **Create Application** Record
   - Generate unique Proposal Number (Format: N-XXX0000000000)
   - Link to payment receipt
   - Set initial status

2. **Create Service Request** (SR)
   - Create workflow instance
   - Initialize service request stages
   - Set office/queue assignments

#### Database Operations

**QAVPASADMIN Tables:**
- **INSERT:** `alpha_service_request`
  - Fields: SERVICE_REQUEST_ID, PROPOSAL_NUMBER, SERVICE_REQUEST_TYPE='NBF'
  - Status: 'INDEXED'
- **INSERT:** `alpha_service_req_stage`
  - Stage: 'INDEXING', Status: 'COMPLETED'

**QANBFADMIN Tables (Inferred):**
- **INSERT:** `application`
  - Proposal number, dates, office code, status

**QACONFIGADMIN Tables:**
- **READ:** `office_hierarchy` - Validate office
- **READ:** `queue_details` - Assign to queue
- **INSERT:** `queue_users` - Queue assignment

#### API Endpoints

- **POST** `/quote/indexProposal` (Quote API)

#### Signals/Events

- **OUTPUT:** Wait for `data_entry_completed` signal

---

### Stage 3: Data Entry

#### Activities

**15+ Data Entry Screens:**

1. **Insured Details** (Screen 5)
   - Person master data
   - Party role assignment
   - Contact information

2. **Insured Address** (Screen 6)
   - Communication, Permanent, Official addresses

3. **Insured Phone Details** (Screen 7)
   - Mobile, email, alternate contacts

4. **Proposer Details** (Screen 8)
   - Proposer information
   - Organization details
   - Employment information

5. **Policy Information** (Screen 9)
   - Product, coverage, sum assured, term
   - Premium payment frequency

6. **Nominations** (Screen 10)
   - Nominee details
   - Relationship
   - Distribution percentage (must total 100%)

7. **Base Coverage** (Screen 11)
   - Coverage details
   - Riders/add-ons

8. **Premium Information** (Screen 12)
   - Premium breakdown
   - Payment method

9. **Agent Details** (Screen 13)
   - Agent code
   - Commission details

10. **Medical Information** (Screen 14)
    - Medical examination details
    - Medical examiner information

11. **Good Order Status** (Screen 15)
    - NIGO tracking
    - Missing requirements

#### Database Operations

**QANBFADMIN Tables:**
- **INSERT/UPDATE:** `application` - Main proposal
- **INSERT/UPDATE:** `person` - Insured, Proposer, Nominees
- **INSERT/UPDATE:** `party` - Party roles
- **INSERT/UPDATE:** `phone` - Contact information
- **INSERT/UPDATE:** `address` - Address details
- **INSERT/UPDATE:** `organization` - Employer/organization
- **INSERT/UPDATE:** `employment_details` - Employment info
- **INSERT/UPDATE:** `coverage` - Coverage details
- **INSERT/UPDATE:** `relation` - Nominee relationships
- **INSERT/UPDATE:** `medicaldetails` - Medical exam
- **INSERT/UPDATE:** `application_nigo` - Error tracking

**QAVPASADMIN Tables:**
- **UPDATE:** `alpha_service_req_stage`
  - Stage: 'DATA_ENTRY', Status: 'IN_PROGRESS' → 'COMPLETED'

#### API Endpoints

- **PUT** `/proposals/{proposalNumber}/insured` (Data Entry API)
- **PUT** `/proposals/{proposalNumber}/address` (Data Entry API)
- **PUT** `/proposals/{proposalNumber}/contacts` (Data Entry API)
- **PUT** `/proposals/{proposalNumber}/employment` (Data Entry API)
- **PUT** `/proposals/{proposalNumber}/policy_information` (Data Entry API)
- **PUT** `/proposals/{proposalNumber}/nomination` (Data Entry API)
- **PUT** `/proposals/{proposalNumber}/base-coverage` (Data Entry API)
- **PUT** `/proposals/{proposalNumber}/premium_information` (Data Entry API)
- **PUT** `/proposals/{proposalNumber}/agent` (Data Entry API)
- **PUT** `/proposals/{proposalNumber}/medical_information` (Data Entry API)
- **PUT** `/proposals/{proposalNumber}/good-order_requirement` (Data Entry API)

#### Signals/Events

- **OUTPUT:** `data_entry_completed` signal → Triggers Document Upload wait

---

### Stage 4: Document Upload (New Independent Activity)

#### Activities

1. **Document Scanning** via ECMS
   - Scan physical documents
   - Generate barcodes
   - Associate with proposal

2. **OCR Processing** via DataCap
   - Extract data from scanned documents
   - Validate against entered data
   - Flag discrepancies

3. **Document Association**
   - Link documents to proposal
   - Track document types (14 standard types)
   - Update document receipt status

#### Database Operations

**QANBFADMIN Tables (Inferred):**
- **INSERT:** `document` (or similar)
  - Document type, barcode, scan reference
  - Associated proposal number

**QAVPASADMIN Tables:**
- **UPDATE:** `alpha_service_req_stage`
  - Stage: 'DOCUMENT_UPLOAD', Status: 'IN_PROGRESS' → 'COMPLETED'

#### Integration Systems

- **ECMS** - Enterprise Content Management System
- **DataCap** - OCR processing engine

#### Signals/Events

- **OUTPUT:** `document_uploaded` signal → Triggers QC wait

---

### Stage 5: Quality Check

#### Activities

1. **Perform Quality Review**
   - Data validation
   - Document verification
   - Consistency checks

2. **Document Completeness Check** (14 document types)
   - Age proof
   - Address proof
   - Identity proof
   - Proposal form
   - Medical examination report
   - etc.

3. **NIGO Management**
   - Identify errors
   - Classify severity (Fatal, Warning, Informational)
   - Track resolution

4. **QC Decision**
   - **Verified:** All checks passed
   - **NIGO/Discrepancy:** Issues found, requires re-work

#### Database Operations

**QANBFADMIN Tables:**
- **READ:** `application` - All proposal data
- **READ:** `person`, `address`, `phone`, `employment_details` - Validate data
- **READ:** `application_nigo` - Check for errors
- **UPDATE:** `application_nigo` - Update NIGO status

**QAVPASADMIN Tables:**
- **INSERT:** `alpha_service_req_stage`
  - Stage: 'QUALITY_CHECK'
  - Status: 'COMPLETED' (if verified)
- **INSERT:** `alpha_service_req_comments` - QC comments

**QACONFIGADMIN Tables:**
- **INSERT:** `user_history` - Log QC action

#### API Endpoints

- **GET** `/qc/getInbox` (QC API)
- **GET** `/qc/getProposalForQC/{serviceRequestId}` (QC API)
- **POST** `/qc/submitQCDecision` (QC API)
- **GET** `/qc/getQCHistory/{serviceRequestId}` (QC API)

#### Signals/Events

- **OUTPUT (Verified):** `qc_verified` signal → Triggers Underwriting wait
- **OUTPUT (NIGO):** `requeue_data_entry` signal → Returns to Data Entry wait

#### Re-Entry Loop

```
QC (NIGO) → requeue_data_entry → Wait Data Entry →
Data Entry (Fix Issues) → data_entry_completed →
Wait Document Upload → document_uploaded →
Wait QC → QC (Re-check)
```

---

### Stage 6: Re-Entry Logic (NIGO Loop)

#### Trigger

- QC identifies NIGO (Not In Good Order) errors

#### Activities

1. **Requeue to Data Entry**
   - Update application status
   - Assign back to data entry queue
   - Notify data entry operator

2. **Fix Issues**
   - Data entry operator corrects errors
   - Updates documents if needed
   - Re-submits for QC

3. **Re-check**
   - QC verifies fixes
   - Either approves or sends back again

#### Database Operations

**QANBFADMIN Tables:**
- **UPDATE:** `application` - Status: 'QC_REJECTED' → 'DATA_ENTRY'
- **UPDATE:** `application_nigo` - Track resolution attempts

**QAVPASADMIN Tables:**
- **INSERT:** `alpha_service_req_stage`
  - New stage entry for re-entry
- **INSERT:** `alpha_service_req_comments` - Reason for rejection

**QACONFIGADMIN Tables:**
- **UPDATE:** `queue_users` - Re-assign to data entry queue

#### Loop Control

- Maximum re-entry attempts (configurable)
- Escalation if repeated NIGO
- Audit trail of all attempts

---

### Stage 7: Underwriting

#### Activities

1. **Medical Underwriting**
   - Review medical examination results
   - Assess risk based on age, health, occupation
   - Check medical history

2. **Financial Underwriting**
   - Verify income/employment
   - Validate sum assured appropriateness
   - Check for over-insurance

3. **Document Review**
   - Final verification of all documents
   - Cross-check with external databases

4. **Risk Assessment**
   - Calculate risk score
   - Determine loading/discount
   - Recommend acceptance/rejection

#### Database Operations

**QANBFADMIN Tables:**
- **READ:** All application data for underwriting review
- **UPDATE:** `application` - Add underwriting notes

**QAVPASADMIN Tables:**
- **INSERT:** `alpha_service_req_stage`
  - Stage: 'UNDERWRITING', Status: 'IN_PROGRESS' → 'COMPLETED'
- **INSERT:** `alpha_service_req_comments` - Underwriting notes

#### Signals/Events

- **OUTPUT:** `underwriting_completed` signal → Triggers Approval wait

---

### Stage 8: Approval

#### Activities

1. **Approval Hierarchy** (3 levels based on Sum Assured)
   - **Approver 1:** Sum Assured ≤ 500,000
   - **Approver 2:** Sum Assured 500,000 - 1,000,000
   - **Approver 3:** Sum Assured > 1,000,000

2. **Review & Decision**
   - Review complete proposal
   - Review underwriting notes
   - Review QC reports
   - Make decision: Approve / Reject / Defer

3. **Approval Outcomes**
   - **Approved:** Proceed to policy creation
   - **Rejected:** Initiate refund process
   - **Deferred:** Set timer for re-evaluation

#### Database Operations

**QANBFADMIN Tables:**
- **INSERT:** `verified_by` - Approval record
  - Approver ID, decision, date, comments

**QAVPASADMIN Tables:**
- **INSERT:** `alpha_service_req_stage`
  - Stage: 'APPROVAL'
  - Decision: 'APPROVED' / 'REJECTED' / 'DEFERRED'
- **UPDATE:** `alpha_service_request`
  - Status: 'APPROVED' / 'REJECTED' / 'DEFERRED'

**QACONFIGADMIN Tables:**
- **INSERT:** `user_history` - Log approval action

#### API Endpoints

- **GET** `/approval/getPendingApprovals` (Approval API)
- **GET** `/approval/getApprovalDetails/{serviceRequestId}` (Approval API)
- **POST** `/approval/submitApprovalDecision` (Approval API)
- **GET** `/approval/getApprovalHistory` (Approval API)

#### Signals/Events

- **OUTPUT:** `approval_signal` with decision
  - `Approved` → Triggers Policy Creation child workflow
  - `Rejected` → Triggers Refund child workflow
  - `Deferred` → Triggers Deferred child workflow

---

## 3. Child Workflows

### Child Workflow 1: Policy Creation (Approved)

#### Activities

1. **Create Policy in VPAS**
   - Migrate data from QANBFADMIN to QAVPASADMIN
   - Create POLICY record
   - Generate Policy Number

2. **Data Migration**
   ```
   QANBFADMIN.application → QAVPASADMIN.POLICY
   QANBFADMIN.person → QAVPASADMIN.ALPHANAME
   QANBFADMIN.address → QAVPASADMIN.ALPHAADDRESS
   QANBFADMIN.phone → QAVPASADMIN.ALPHAPHONE
   QANBFADMIN.employment_details → QAVPASADMIN.ALPHAEMP
   QANBFADMIN.coverage → QAVPASADMIN.COVERAGE tables
   ```

3. **Generate Policy Bond & Documents**
   - Policy bond PDF
   - Welcome letter
   - Premium schedule
   - Terms and conditions

4. **Emit Event: Policy Issued**
   - Trigger downstream systems
   - Send notifications (SMS, Email)
   - Update dashboards

#### Database Operations

**QAVPASADMIN Tables:**
- **INSERT:** `POLICY`
  - Fields: CELLID, POLICYNUMBER, PROCESSSTATUS='ISSUED'
- **INSERT:** `POLICYNAME`
  - Link persons to policy (Insured, Owner, Payor)
- **INSERT:** `ALPHANAME` (if not exists)
  - Person master data
- **INSERT:** `ALPHAADDRESS`, `ALPHAPHONE`, `ALPHAEMP`
  - Related person data
- **INSERT:** `AGENTCASEREL`
  - Link agent to policy
- **UPDATE:** `alpha_service_request`
  - Status: 'POLICY_ISSUED'

**QANBFADMIN Tables:**
- **UPDATE:** `application`
  - Status: 'MIGRATED_TO_VPAS'
  - Policy number reference

#### Integration

- **Document Generation Service** - PDF creation
- **Notification Service** - SMS/Email
- **Printing Service** - Physical policy bond

#### End State

- **Policy Created** and available in VPAS
- **Policy Number** generated
- **Policy Bond** sent to customer

---

### Child Workflow 2: Refund (Rejected)

#### Activities

1. **Create Financial_Request_Indexing**
   - Use CEPT IT2.0 Finance Service
   - Create refund request
   - Link to original payment

2. **Disburse via IT2.0 FG** (Financial Gateway)
   - Process refund to original payment source
   - Update refund status
   - Generate refund receipt

3. **Notify Customer**
   - Send rejection letter
   - Send refund confirmation
   - Close application

#### Database Operations

**QAVPASADMIN Tables:**
- **UPDATE:** `alpha_service_request`
  - Status: 'REJECTED', 'REFUND_INITIATED', 'REFUND_COMPLETED'
- **UPDATE:** `payment_master`
  - Add refund reference

**QANBFADMIN Tables:**
- **UPDATE:** `application`
  - Status: 'REJECTED'
  - Rejection reason
  - Refund details

#### Integration

- **CEPT IT2.0 Finance Service** - Refund processing
- **Payment Gateway** - Reverse transaction
- **Notification Service** - Customer communication

#### End State

- **Refund Completed**
- **Application Closed**

---

### Child Workflow 3: Deferred

#### Activities

1. **Notify Applicant** (SMS/Email)
   - Inform about deferral
   - Provide reason
   - Set expectations for re-evaluation

2. **Timer: 180 Days / Re-medical**
   - Wait for specified period
   - Or wait for re-medical examination
   - Or wait for additional documents

3. **Re-evaluate Proposal**
   - Review updated information
   - Re-run underwriting
   - Return to Approval stage

#### Database Operations

**QAVPASADMIN Tables:**
- **UPDATE:** `alpha_service_request`
  - Status: 'DEFERRED'
  - Deferral reason
  - Re-evaluation date

**QANBFADMIN Tables:**
- **UPDATE:** `application`
  - Status: 'DEFERRED'
  - Timer expiry date

#### Timer Management

- **Timer Duration:** Configurable (default 180 days)
- **Timer Events:**
  - Expiry → Trigger re-evaluation
  - Early completion → Trigger re-evaluation
  - Timeout → Auto-reject

#### Re-evaluation

- Returns to **Underwriting stage**
- Then proceeds to **Approval stage** again
- Can result in: Approved, Rejected, or Deferred again

---

## 4. Database Operations by Stage

### Summary Table

| Stage | Primary Schema | Tables Used | Operations |
|-------|----------------|-------------|------------|
| Quote & Payment | qavpasadmin | rtpremsel, prdmktinfoext, payment_master | R, I |
| Indexing | qavpasadmin + qanbfadmin | alpha_service_request, application | I |
| Data Entry | qanbfadmin | application, person, party, phone, address, organization, employment_details, coverage, relation, medicaldetails, application_nigo | I, U |
| Document Upload | qanbfadmin | document (inferred) | I |
| Quality Check | qanbfadmin + qavpasadmin | application, person, address, application_nigo, alpha_service_req_stage | R, U, I |
| Underwriting | qavpasadmin | alpha_service_req_stage, alpha_service_req_comments | R, I |
| Approval | qanbfadmin + qavpasadmin | verified_by, alpha_service_request, alpha_service_req_stage | I, U |
| Policy Creation | qavpasadmin | POLICY, POLICYNAME, ALPHANAME, ALPHAADDRESS, ALPHAPHONE | I |
| Refund | qavpasadmin | alpha_service_request, payment_master | U |
| Deferred | qavpasadmin | alpha_service_request | U |

**Legend:** R=Read, I=Insert, U=Update

---

## 5. State Transitions

### Application Status States

```
INDEXED →
DATA_ENTRY →
DATA_ENTRY_COMPLETED →
DOCUMENT_UPLOAD →
DOCUMENT_UPLOADED →
QC_IN_PROGRESS →
[QC_VERIFIED | QC_REJECTED] →
(if QC_REJECTED → DATA_ENTRY) →
UNDERWRITING →
UNDERWRITING_COMPLETED →
APPROVAL_IN_PROGRESS →
[APPROVED | REJECTED | DEFERRED] →
(if APPROVED → POLICY_CREATION → POLICY_ISSUED) →
(if REJECTED → REFUND_INITIATED → REFUND_COMPLETED) →
(if DEFERRED → DEFERRED → UNDERWRITING)
```

### Service Request Stage States

1. **INDEXING** - Status: COMPLETED
2. **DATA_ENTRY** - Status: IN_PROGRESS → COMPLETED
3. **DOCUMENT_UPLOAD** - Status: IN_PROGRESS → COMPLETED
4. **QUALITY_CHECK** - Status: IN_PROGRESS → COMPLETED (or REJECTED)
5. **UNDERWRITING** - Status: IN_PROGRESS → COMPLETED
6. **APPROVAL** - Status: IN_PROGRESS → COMPLETED
7. **POLICY_CREATION** - Status: IN_PROGRESS → COMPLETED

---

## 6. Integration Points

### External Systems

| System | Purpose | Integration Type | Usage |
|--------|---------|------------------|-------|
| **CEPT IT2.0 Payment Gateway** | Premium collection | REST API / Web Service | Quote & Payment stage |
| **CEPT IT2.0 Finance Service** | Refund processing | REST API | Refund workflow |
| **ECMS** | Document scanning | File-based / API | Document Upload stage |
| **DataCap** | OCR processing | File-based | Document Upload stage |
| **VPAS** | Policy administration | Database ETL | Policy Creation workflow |
| **Notification Service** | SMS/Email | REST API | Multiple stages |
| **Document Generation Service** | PDF generation | REST API | Policy Creation workflow |
| **Printing Service** | Physical document printing | Print Queue | Policy Creation workflow |

### Inter-Schema Data Flow

```
QACONFIGADMIN (Configuration)
    ↓ (User, Queue, Office reference)
QANBFADMIN (NBF Transactions)
    ↓ (Data Entry, QC, Approval)
QAVPASADMIN (Policy Administration)
    ↓ (Service Request tracking)
QAVPASADMIN (Policy Master)
    ↓ (Policy issuance)
```

---

## 7. Key Workflow Characteristics

### Asynchronous Processing

- **Wait States:** Data Entry, Document Upload, QC, Underwriting, Approval
- **Signals:** Event-driven transitions between stages
- **Timers:** Deferred workflow (180 days)

### Error Handling

- **NIGO Loop:** Quality Check can send back to Data Entry
- **Retry Logic:** Re-entry with tracking of attempts
- **Escalation:** Configurable escalation rules

### Audit Trail

- **alpha_service_req_stage:** Every stage transition logged
- **alpha_service_req_comments:** Comments at each stage
- **user_history:** All user actions logged
- **verified_by:** Complete approval chain

### Performance Optimizations

- **Parallel Processing:** Multiple applications can be in different stages
- **Queue-based:** Work distribution via queues
- **Batch Processing:** Document upload and OCR can be batched

### Business Rules

- **3-level Approval:** Based on sum assured
- **Document Requirements:** 14 document types
- **NIGO Classification:** Fatal, Warning, Informational
- **Nomination Rules:** Distribution must total 100%
- **Age Limits:** 19-55 years (5 years for Children Policy)

---

## 8. Critical Success Factors

### Data Integrity

1. **QANBFADMIN → QAVPASADMIN Migration** must be atomic
2. **Payment → Application** linking must be maintained
3. **NIGO tracking** ensures data quality
4. **Audit trail** provides complete history

### Integration Reliability

1. **Payment Gateway** availability critical for Quote stage
2. **ECMS/DataCap** integration needed for Document Upload
3. **VPAS** availability required for Policy Creation
4. **Finance Service** needed for Refund processing

### User Experience

1. **Clear status updates** at each stage
2. **Notification at key milestones**
3. **Easy NIGO resolution** workflow
4. **Fast approval** for low-value policies

---

## 9. Next Steps for Analysis

**Once QANBFADMIN schema is available:**

1. **Verify table structures** match workflow requirements
2. **Map foreign keys** between QANBFADMIN tables
3. **Document ETL process** from QANBFADMIN to QAVPASADMIN
4. **Analyze normalization** of QANBFADMIN schema
5. **Check standardization** (naming, data types, constraints)
6. **Map API endpoints** to actual database operations
7. **Document data migration rules** for Policy Creation
8. **Create data dictionary** for all QANBFADMIN tables
9. **Identify missing indexes** for performance
10. **Review transaction boundaries** for data integrity

---

**End of Workflow Analysis**

**Status:** Awaiting QANBFADMIN schema for complete mapping
**Date:** 2025-11-17
