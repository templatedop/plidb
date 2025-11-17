# Schema Analysis Clarification

**Date:** 2025-11-17

## Current Situation

### What We Have

**File: NBF.sql**
- **Contains:** QACONFIGADMIN schema (32 tables)
- **Purpose:** Configuration, User Management, Queues, Office Hierarchy

**All 32 tables in NBF.sql:**
1. GDS_MASTER_USER
2. SESSION_DATA
3. OFFICE_GST
4. POLRENEWALSMS
5. CK_LOG
6. SECURITY_QUESTION
7. BCP_USER
8. CONSTANTSVALUE
9. PRINTER_MAINTENANCE
10. PRINTER_FUNCTIONALITIES
11. OFFICE_QUEUE_MAPPING
12. QUEUE_DETAILS
13. OFFICE_HIERARCHY_CHA
14. QNS_ANS_USER
15. MENU
16. USER_HISTORY
17. USER_LOGIN_DETAILS
18. OFFICEMERGER_AUDIT
19. QUEUE_USERS
20. USER_EMP_CODE_MAPPING
21. WF_BATCH_FILE_MASTER
22. USER_ROLE
23. HRMS_LEAVEDETAILS
24. OFFICE_HIERARCHY
25. PRINTER_FUNCTION_XREF
26. WF_BATCH_FILE_PROCESSED_DET
27. USERADDITIONAL_OFFICES
28. OPERATION_CENTER_DETAILS
29. HRMS_USER
30. BRMS_PARAMS
31. DESIGNATION_QUEUE_MAPPING
32. MCCAMISH_CSI_MAPPING
33. CONSTANTSNAME
34. WF_BATCH_FILE_IN_DETAILS

**File: VPAS.sql**
- **Contains:** QAVPASADMIN schema (825 tables)
- **Purpose:** Policy Administration, Premium, Billing, Agent Management

### What Screens Need (According to Your Mapping)

**QANBFADMIN Schema Tables (NOT in NBF.sql or VPAS.sql):**
1. application
2. person
3. party
4. phone
5. address
6. organization
7. employment_details
8. coverage
9. medicaldetails
10. application_nigo
11. relation
12. verified_by

## The Gap

**CRITICAL ISSUE:** The screens reference QANBFADMIN tables, but we have NO SQL file containing QANBFADMIN schema!

### Screen Mapping vs. Available Schemas

| Screen | Tables Needed | Schema | Available? |
|--------|---------------|--------|------------|
| Premium Calculation | rtpremsel, prdmktinfoext | qavpasadmin | ✓ YES (in VPAS.sql) |
| Premium Receipt | payment_master, payment_details | qavpasadmin | ✓ YES (in VPAS.sql) |
| Application Search | alpha_service_request | qavpasadmin | ✓ YES (in VPAS.sql) |
| Update Information | **application** | **qanbfadmin** | ❌ **NO - MISSING** |
| Insured Details | **person, party, phone** | **qanbfadmin** | ❌ **NO - MISSING** |
| Insured Address | **address** | **qanbfadmin** | ❌ **NO - MISSING** |
| Proposer Details | **application, address, organization, employment_details** | **qanbfadmin** | ❌ **NO - MISSING** |
| Policy Information | **application** | **qanbfadmin** | ❌ **NO - MISSING** |
| Nominations | **person, relation** | **qanbfadmin** | ❌ **NO - MISSING** |
| Base Coverage | **coverage** | **qanbfadmin** | ❌ **NO - MISSING** |
| Premium Information | payment_master | qavpasadmin | ✓ YES (in VPAS.sql) |
| Agent Details | **application** | **qanbfadmin** | ❌ **NO - MISSING** |
| Medical Information | **medicaldetails** | **qanbfadmin** | ❌ **NO - MISSING** |
| Good Order Status | **application_nigo** | **qanbfadmin** | ❌ **NO - MISSING** |
| Approval | **verified_by** | **qanbfadmin** | ❌ **NO - MISSING** |

**Result:** 12 out of 16 screens reference QANBFADMIN tables that we don't have!

## Questions for User

1. **Is there a separate QANBFADMIN.sql file?**
   - If yes, please provide it
   - If no, where are these tables defined?

2. **When you said "consider nbf.sql for qanbfadmin", did you mean:**
   - Option A: NBF.sql should contain QANBFADMIN but currently doesn't?
   - Option B: NBF.sql and QANBFADMIN are the same thing (but they're not)?
   - Option C: The QANBFADMIN tables are created some other way?
   - Option D: Something else?

3. **Are the QANBFADMIN tables:**
   - In a different file we haven't seen?
   - Created by application code dynamically?
   - Actually in QAVPASADMIN with different names?
   - Not yet created/designed?

## Current State Summary

### Schema Files Available
```
✓ NBF.sql        → QACONFIGADMIN (32 tables)
✓ VPAS.sql       → QAVPASADMIN (825 tables)
❌ ???.sql        → QANBFADMIN (12 tables) - MISSING
```

### Tables by Schema

**QACONFIGADMIN (NBF.sql) - Configuration:**
- User management: SECURITYUSER, USER_ROLE, USER_HISTORY
- Office hierarchy: OFFICE_HIERARCHY, OPERATION_CENTER_DETAILS
- Queue management: QUEUE_DETAILS, QUEUE_USERS
- System config: CONSTANTSNAME, CONSTANTSVALUE, BRMS_PARAMS

**QAVPASADMIN (VPAS.sql) - Policy Administration:**
- Person data: ALPHANAME, ALPHAADDRESS, ALPHAPHONE, ALPHAEMP
- Policy data: POLICY, POLICYNAME, COVERAGE
- Payment data: PAYMENT_MASTER, PAYMENT_DETAILS
- Agent data: AGENT, AGENTREL
- Service requests: ALPHA_SERVICE_REQUEST, ALPHA_SERVICE_REQ_STAGE
- Product/Rating: PRODUCT, PRDCOVERAGE, RTPREMSEL

**QANBFADMIN (???.sql) - NBF Transactions:**
- ❌ APPLICATION - Main proposal entity
- ❌ PERSON - Person master
- ❌ PARTY - Party roles
- ❌ PHONE - Contact information
- ❌ ADDRESS - Address details
- ❌ ORGANIZATION - Organization details
- ❌ EMPLOYMENT_DETAILS - Employment data
- ❌ COVERAGE - Coverage information
- ❌ MEDICALDETAILS - Medical examination
- ❌ APPLICATION_NIGO - NIGO tracking
- ❌ RELATION - Person relationships
- ❌ VERIFIED_BY - Approval tracking

## Possible Scenarios

### Scenario 1: Missing File
The QANBFADMIN schema exists but the SQL file wasn't provided.

**Action Needed:** Request QANBFADMIN.sql file

### Scenario 2: Different Schema Name
QANBFADMIN might be a logical name, but physically uses QAVPASADMIN or another schema.

**Action Needed:** Check if QANBFADMIN is a synonym or schema alias

### Scenario 3: Application-Created Tables
The QANBFADMIN tables are created by application code, not SQL scripts.

**Action Needed:** Check application deployment scripts or ORM configurations

### Scenario 4: Naming Confusion
The screen documentation uses QANBFADMIN but the actual implementation uses different table names.

**Action Needed:** Verify actual table names in database

### Scenario 5: Work in Progress
QANBFADMIN schema is planned but not yet implemented.

**Action Needed:** Check if this is development documentation vs. actual implementation

## What I Can Do Now

**Without QANBFADMIN schema:**
- ✓ Complete analysis of QACONFIGADMIN (NBF.sql)
- ✓ Complete analysis of QAVPASADMIN (VPAS.sql)
- ❌ Cannot map NBF screens to actual tables
- ❌ Cannot analyze NBF data model normalization
- ❌ Cannot verify API implementations

**With QANBFADMIN schema:**
- ✓ Complete end-to-end data flow analysis
- ✓ Full normalization assessment
- ✓ Complete API-to-database mapping
- ✓ Data migration/ETL process documentation
- ✓ Comprehensive standardization analysis

## Recommendation

Please clarify:
1. Where is the QANBFADMIN schema defined?
2. Are the tables in your screen mapping documentation actual tables or logical representations?
3. Can you provide the QANBFADMIN schema SQL file or database export?

This will allow me to complete the comprehensive analysis you need.

---

**Status:** Awaiting clarification on QANBFADMIN schema location
**Blocking Issue:** Cannot map NBF screens without QANBFADMIN table definitions
