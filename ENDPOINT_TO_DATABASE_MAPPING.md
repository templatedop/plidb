# API Endpoint to Database Table Mapping
## Postal Life Insurance System - New Business Fulfillment Module

---

## Table of Contents
1. [Quote & Premium Calculation Endpoints](#quote--premium-calculation-endpoints)
2. [Indexing & Application Creation Endpoints](#indexing--application-creation-endpoints)
3. [Data Entry Module Endpoints](#data-entry-module-endpoints)
4. [Quality Check Module Endpoints](#quality-check-module-endpoints)
5. [Approval Module Endpoints](#approval-module-endpoints)
6. [Reference/Lookup Endpoints](#referencelookup-endpoints)

---

## Quote & Premium Calculation Endpoints

### 1. Get Product Types
**Endpoint:** `GET /quote/products/{product_region}`
**Page Reference:** Page 25
**Screen Name:** Premium Calculation

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qavpasadmin | product | product_type, product_name, status |

**Purpose:** Fetches all active product types

---

### 2. Calculate Premium
**Endpoint:** `POST /quote/calculate`
**Page Reference:** Page 25
**Screen Name:** Premium Calculation

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qavpasadmin | rtpremsel | product_type, age_at_entry, sum_assured, premium_rate |
| qavpasadmin | prdmktinfoext | extensionid, rebate_value |

**Business Logic:**
```
Premium = (base_premium × (sum_assured / 5000)) − rebate_value
```

---

## Indexing & Application Creation Endpoints

### 3. Get Circles
**Endpoint:** `GET /indexing/offices/circles`
**Database Schema:** qaconfigadmin

| Table Name | Columns Used |
|------------|--------------|
| office_hierarchy | circle_code, circle_name, hierarchy_level |

---

### 4. Get Head Offices
**Endpoint:** `GET /indexing/offices/circles/{circle_code}/hos`
**Database Schema:** qaconfigadmin

| Table Name | Columns Used |
|------------|--------------|
| office_hierarchy | ho_code, ho_name, circle_code, parent_code |

---

### 5. Get Post Offices
**Endpoint:** `GET /indexing/offices/hos/{ho_code}/pos`
**Database Schema:** qaconfigadmin

| Table Name | Columns Used |
|------------|--------------|
| office_hierarchy | po_code, po_name, ho_code, parent_code |

---

### 6. Create Application
**Endpoint:** `POST /indexing/application`
**Page Reference:** Page 49
**Screen Name:** Navigation of Update Information

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | application | application_id, product_type, product_name, application_receipt_date, date_of_proposal, date_of_declaration, indexing_date, po_code, first_name, last_name, gender, issue_circle, issue_ho, issue_postoffice, sum_assured, premium_ceasing_age, premium_frequency |
| qavpasadmin | alpha_service_request | sr_id, application_id, sr_type, status, created_by, created_date |
| qavpasadmin | alpha_service_request_stage | stage_id, sr_id, queue_name, assigned_to, status |

---

## Data Entry Module Endpoints

### 7. Print Premium Receipt
**Endpoint:** `POST /premium/printing`
**Page Reference:** Page 30
**Screen Name:** Printing Premium Receipt

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qavpasadmin | payment_master | payment_type, transaction_type, proposal_number, payor_name, agent_id, premium_amount, payment_mode |
| qavpasadmin | payment_details | (related payment detail fields) |

---

### 8. Search Applications
**Endpoint:** `POST /applications/search`
**Page Reference:** Pages 33, 34
**Screen Name:** Application Search

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qavpasadmin | alpha_service_request | sr_id, application_id, proposal_number, product_id, circle, cpc, po_code, receipt_date |
| qanbfadmin | person (via alphaname) | first_name, last_name, fathers_name, date_of_birth, pan_number, aadhar_id, customer_id |
| qanbfadmin | address (via alphaaddress) | pin_code |

---

### 9. Update Insured Details
**Endpoint:** `PUT /proposals/{proposalNumber}/insured`
**Page Reference:** Pages 53, 57, 59, 60
**Screen Name:** Details for Insured

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | person (alphaname) | salutation, first_name, middle_name, last_name, gender, marital_status, fathers_name, date_of_birth, age_proof_type, aadhar_id, pan_number, nationality, spouse_name |

---

### 10. Update Insured Address
**Endpoint:** `PUT /proposals/{proposalNumber}/address`
**Page Reference:** Page 62
**Screen Name:** Insured Address

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | address (alphaaddress) | address_line1, address_line2, village, city, state, pin_code, post_office, taluk, district, country |

**Note:** Separate records for communication and permanent addresses

---

### 11. Update Contact Details
**Endpoint:** `PUT /proposals/{proposalNumber}/contacts`
**Page Reference:** Page 65
**Screen Name:** Insured Phone Details

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | phone (alphaphone) | phone_type, area_code, landline_number, mobile_number, email_address |

---

### 12. Update Employment Details
**Endpoint:** `PUT /proposals/{proposalNumber}/employment`
**Page Reference:** Page 70
**Screen Name:** Proposer Employment Details

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | employment_details (alphaemp) | occupation, organization, designation, date_of_entry, pan_number, income_range, ddo_code, qualification, address, city, state, country, pincode, official_phone, official_email |

---

### 13. Update Policy Information
**Endpoint:** `PUT /proposals/{proposalNumber}/policy_information`
**Page Reference:** Page 74
**Screen Name:** Policy Information

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | application (policy) | declaration_date, issue_date, receipt_date, policy_year_date, issue_branch, policy_under |

---

### 14. Update Nomination Details
**Endpoint:** `PUT /proposals/{proposalNumber}/nomination`
**Page Reference:** Page 77
**Screen Name:** Nominations

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | person (alphaname) | salutation, first_name, middle_name, last_name, gender, date_of_birth |
| qanbfadmin | relation | relationship, share_percentage, adhar_id, address, contact_details |

---

### 15. Get Additional Policy Details
**Endpoint:** `GET /{customer_id}/additional_policy_details`
**Page Reference:** Page 80

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | additional_policy | policy_number, policy_type, pli_rpli, sum_assured, insurer, maturity_date, premium_ceasing_date, policy_term_end_date, policy_status |

---

### 16. Update Proposer Details
**Endpoint:** `PUT /proposals/{proposalNumber}/proposer_details`
**Page Reference:** Page 67
**Screen Name:** Proposer Details

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | application | (proposer information) |
| qanbfadmin | address (alphaaddress) | full address fields |
| qanbfadmin | organization | organizational details |
| qanbfadmin | employment_details | employment information |

---

### 17. Update Base Coverage
**Endpoint:** `PUT /proposals/{proposalNumber}/base-coverage`
**Page Reference:** Page 81
**Screen Name:** Base Coverage

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | coverage | policy_type, age_at_maturity, policy_term, sum_assured, coverage_age, medical |

---

### 18. Update Premium Information
**Endpoint:** `PUT /proposals/{proposalNumber}/premium_information`
**Page Reference:** Page 87
**Screen Name:** Premium Information

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qavpasadmin | payment_master | first_year_prem, initial_premium, additional_prem, payment_method, additional_pay_method, premium_payment_frequency, modal_premium |

---

### 19. Update Agent Details
**Endpoint:** `PUT /proposals/{proposalNumber}/agent`
**Page Reference:** Page 92
**Screen Name:** Agent Details

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | application | agent_id, receives_correspondence |
| qanbfadmin | agent | agent_id, first_name, last_name, pmacs_agent_id, salutation, middle_name, area_std_code, mobile_number, landline_number, email_address |

---

### 20. Update Medical Examiner
**Endpoint:** `PUT /proposals/{proposalNumber}/medical_examiner`
**Page Reference:** Page 95

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | cemedicalexaminer | medical_examiner_code, medical_examiner_name |

---

### 21. Update Medical Information
**Endpoint:** `PUT /proposals/{proposalNumber}/medical_information`
**Page Reference:** Page 95
**Screen Name:** Medical Information

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | medicaldetails (cemedicalexaminer) | sound_health_present, heart_disorder, diabetes_or_liver_problem, stomach_or_bowel_growth, respiratory_disorder, ulcer_or_jaundice, blood_or_congenital_disorder, skin_or_lymph_disorder, mental_or_nervous_illness, reproductive_or_prostate_disorder, arthritis_or_bone_disorder, aids_or_hiv, cancer_or_tumor, other_illness_or_surgery, physical_deformity, epilepsy, paralysis, medical_leave_or_hospitalized, birth_defects, medical_examination_date, medical_reexamination_date |

---

### 22. Update Good Order Status
**Endpoint:** `PUT /proposals/{proposalNumber}/good-order_requirement`
**Page Reference:** Page 101
**Screen Name:** Good Order Status

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | application_nigo | severity, good_order_status, details, description, nigo_code, status |

---

## Quality Check Module Endpoints

### 23. Certify Proposal Quality
**Endpoint:** `PUT /quality-check/application/{applicationId}/certify`
**Database Schema:** qanbfadmin

| Table Name | Columns Used |
|------------|--------------|
| application | information_verified, signature_verified, documents_received, quality_accepted, quality_redirected, proposal_rejected, missing_documents, quality_checkers_comment, verified_by_name, verified_by_designation, verification_date |

---

### 24. Get View Document Options
**Endpoint:** `GET /view-document`
**Returns:** List of document types for dropdown

Document types include:
- age_proof
- identity_proof
- address_proof
- declaration_of_proponent/spouse
- medical_examiner's_certificate
- certificate_by_do/fo(pli)/agent
- certificate_by_immediate_supervisor
- additional_premium_required
- declaration_of_spouse
- huf_addendum_form
- pan(huf)_or_copy_of_itr(huf)
- aadhar(karta)
- income_proof_of_hua
- mwpa_addendum
- trust_deeds
- others

---

## Approval Module Endpoints

### 25. Approve/Reject Proposal
**Endpoint:** `PUT /quality-check/application/{applicationId}/approval`
**Page Reference:** Page 121
**Screen Name:** Approving a Proposal

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | application | approve, proposal_redirected, reject, missing_documents, approver_comment |
| qanbfadmin | verified_by | verifier details |

---

## Inbox & Workflow Endpoints

### 26. Get Inbox Items
**Endpoint:** `GET /inbox`
**Query Parameters:** request_queue, status, request_type, date_from, date_to, proposal_number, product, policy_number, operation_center

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qavpasadmin | alpha_service_request | ticket_id, customer_id, policy_number, proposal_number, request_type, status, request_date_and_time, request_owner, indexed_by, office |
| qavpasadmin | alpha_service_req_stage | stage details |
| qanbfadmin | person (alphaname) | customer name fields |

---

### 27. Update Inbox Status
**Endpoint:** `PUT /inbox/status_update`
**Actions:** pending, terminate, reserve

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qavpasadmin | alpha_service_request | status updates |
| qavpasadmin | alpha_service_req_stage | stage transitions |

---

### 28. Allocate to CPC
**Endpoint:** `PUT /inbox/allocate_to_cpc`

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qavpasadmin | alpha_service_request | ownership, stage updates |
| qavpasadmin | alpha_service_req_stage | queue assignments |

---

## Reference/Lookup Endpoints

### 29. Get Operation Centre
**Endpoint:** `GET /{employee_id}/operation-centre`

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qaconfigadmin | operation_center_details | operation_center_code, operation_center_name |
| qaconfigadmin | office_hierarchy | mapped office relationships |

---

### 30. Get Request Queue Options
**Endpoint:** `GET /{role}/request-queue`

Returns queue names based on user role:
- claim_handler
- qc_for_proposal
- quality_check_queue
- etc.

---

### 31. Get Status Options
**Endpoint:** `GET /status`

Returns status dropdown:
- pending
- reserved
- terminated
- redirected
- cancelled
- rejected
- waiting
- completed
- failed

---

### 32. Get Request Type Options
**Endpoint:** `GET /request-type`

Returns request types including:
- address_change
- agent_change
- assignment/re-assignment
- billing_frequency_change
- billing_method_change
- change_of_nomination
- commutation
- conversion
- death_claim
- duplicate_policy_bond
- forced_surrender
- freelook/policy_cancellation
- loan
- maturity_claim
- proposal
- surrender
- etc.

---

### 33. Get Product Types
**Endpoint:** `GET /product`

Returns product types:
- children_policy
- gram_priya
- gram_santosh
- gram_sumangal
- gram_suraksha
- gram_suvidha
- rural_children_policy
- santosh
- sumangal
- suraksha
- suvidha
- yugal_suraksha

---

### 34. Get Age Proof Options
**Endpoint:** `GET /age-proof`

Returns age proof types:
- municipal_birth_certificate
- certificate_of_baptism
- extract_from_school_register
- marriage_certificate_from_rcc
- extract_from_service_register
- extract_from_transfer_certificate
- id_card_in_case_of_defense_personal
- university_certificate
- ssc_certificate
- passport
- permanent_account_number
- aadhar_id_card
- ration_card

---

### 35. Get Occupation Options
**Endpoint:** `GET /occupations`

Returns occupations:
- central_govt
- state_govt
- psu
- railway
- telecom
- bank
- defence
- bsr_nse
- para_military_force
- others
- professional

---

### 36. Get Qualification Options
**Endpoint:** `GET /qualifications`

Returns qualifications:
- post_graduate
- graduate
- diploma
- se_secondary_education
- high_school
- middle_class
- primary_education
- illiterate
- other

---

### 37. Get Countries
**Endpoint:** `GET /countries`

Returns list of all countries for address dropdown

---

### 38. Get Indian States
**Endpoint:** `GET /states`

Returns list of all Indian states and union territories

---

### 39. Get Change Status Options
**Endpoint:** `GET /change-status`

Returns:
- waived
- cancelled
- completed_with_warning
- pending

---

### 40. Search Customer
**Endpoint:** `GET /customer/search`
**Query Parameters:** name, customer_id, pan, aadhar

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | person (alphaname) | customer_id, policy_number, first_name, last_name, pan_number, aadhar_id, passport_number, driving_license_number |

---

### 41. Search Customers (POST)
**Endpoint:** `POST /customers/search`
**Page Reference:** Page 52
**Screen Name:** Search Result

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | person (alphaname) | first_name, last_name, date_of_birth, pan_number, customer_id, aadhar_id, fathers_name, spouse_name, passport_number, driving_license_number |
| qanbfadmin | address (alphaaddress) | pin_code |

---

### 42. Get Proposal Details
**Endpoint:** `GET /proposals/{proposalNumber}/insured_details`

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qanbfadmin | application | product, insured_name, status, case, product_id, customer_id, gender, date_of_birth, first_name |

---

### 43. Get Office Hierarchy - Circle Offices
**Endpoint:** `GET /circle_office`

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qaconfigadmin | office_hierarchy | circle_office_id, circle_name |

---

### 44. Get Regional Offices
**Endpoint:** `GET /{circle_office_id}/regional_office`

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qaconfigadmin | office_hierarchy | regional_office_id, region_name (filtered by circle) |

---

### 45. Get Divisional Offices
**Endpoint:** `GET /{regional_office_id}/divisional_office`

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qaconfigadmin | office_hierarchy | divisional_office_id, divisional_office_name (filtered by region) |

---

### 46. Get Head Offices
**Endpoint:** `GET /{divisional_office}/head_office`

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qaconfigadmin | office_hierarchy | head_office_id, head_office_name (filtered by division) |

---

### 47. Get Sub Post Offices
**Endpoint:** `GET /{divisional_office}/sub_post_office`

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qaconfigadmin | office_hierarchy | sub_post_office_id, sub_post_office_name (filtered by division) |

---

### 48. Get Allocate CPC Result
**Endpoint:** `GET /{parent_office_id}/allocate_cpc_result`

| Database Schema | Table Name | Columns Used |
|----------------|------------|--------------|
| qaconfigadmin | office_hierarchy | office_code, office_name, office_address |

---

## Database Schema Summary

### Primary Schemas:

1. **qanbfadmin** - New Business Fulfillment data
   - application
   - person (alphaname)
   - address (alphaaddress)
   - phone (alphaphone)
   - party
   - relation
   - coverage
   - medicaldetails (cemedicalexaminer)
   - employment_details (alphaemp)
   - organization
   - application_nigo
   - verified_by
   - agent
   - additional_policy
   - banking
   - creditcard
   - beneficiary_details
   - mwpa

2. **qavpasadmin** - VPAS System data
   - product
   - rtpremsel
   - prdmktinfoext
   - payment_master
   - payment_details
   - alpha_service_request
   - alpha_service_req_stage

3. **qaconfigadmin** - Configuration data
   - office_hierarchy
   - operation_center_details
   - securityuser
   - user_role
   - queue_details
   - constantsvalue
   - constantsname

---

## Key Relationships

### Application Workflow:
```
alpha_service_request (qavpasadmin)
    ├── application (qanbfadmin)
    │   ├── person/party (insured)
    │   ├── person/party (proposer)
    │   ├── address
    │   ├── phone
    │   ├── coverage
    │   ├── employment_details
    │   ├── application_nigo
    │   ├── payment_master (qavpasadmin)
    │   └── additional_policy
    └── alpha_service_req_stage (qavpasadmin)
```

### Office Hierarchy:
```
office_hierarchy (qaconfigadmin)
    ├── Circle
    │   └── Region
    │       └── Division
    │           ├── Head Office
    │           └── Sub Post Office
    └── operation_center_details
```

---

## Notes

1. **Schema Prefixes:**
   - Tables with "ALPHA" prefix are aliased in descriptions (e.g., ALPHANAME = person, ALPHAADDRESS = address)
   - VPAS schema contains premium calculation and payment tables
   - NBF schema contains application and customer data
   - Config schema contains lookup/reference data

2. **Common Patterns:**
   - Most endpoints use composite queries joining multiple tables
   - Address endpoints handle both communication and permanent addresses separately
   - Workflow tables (alpha_service_request) link applications to queues and stages

3. **Page Numbers:**
   - Reference numbers correspond to the User Specification Document
   - Used for traceability between UI screens and API endpoints

4. **Data Flow:**
   1. Quote/Premium Calculation (qavpasadmin.product, rtpremsel)
   2. Application Creation (qanbfadmin.application, qavpasadmin.alpha_service_request)
   3. Data Entry (various qanbfadmin tables)
   4. Quality Check (qanbfadmin.application updates)
   5. Approval (qanbfadmin.verified_by, application status)

---

**Document Version:** 1.0
**Last Updated:** 2025-11-17
**Total Endpoints Mapped:** 48
