# RefuConnect — Implementation Plan

## 1. Purpose

This document translates the RefuConnect concept PDF and the existing Stitch design screens into a concrete implementation plan. It is intended as the shared baseline before development starts.

**Status:** Draft for review  
**Date:** 2026-11-27  
**Sources reviewed:**
- `RefuConnect – Connecting Refugees to Verified Services, Opportunities, and Support.pdf`
- `stitch_ai_project_workspace/refuconnect/DESIGN.md`
- Stitch screen exports in `stitch_ai_project_workspace/*/code.html` and `screen.png`
  - `refugee_registration_setup`
  - `verified_services_directory`
  - `jobs_economic_opportunities`
  - `education_scholarships`

## 2. Product Understanding

### 2.1 Problem

Forcibly displaced people face fragmented aid systems, unverified information/scams, and exclusion from decent work opportunities. RefuConnect is positioned as a trusted digital gateway for verified support and livelihoods, designed for low-bandwidth environments.

### 2.2 Value Proposition

> One trusted digital gateway for verified support and decent work in one mobile hub.

### 2.3 Core Pillars (from PDF)

| Pillar | Scope from PDF | Design evidence |
|---|---|---|
| **Verified Services** | Legal/protection, healthcare access, education pathways, multilingual interface | Services directory screen with verified NGO badges, offline cached indicator, SOS, location filters |
| **Economic Opportunities** | Vetted employers, digital credentials, micro-enterprise grants, mobile money integration | Opportunities hub with local jobs, grants/capital, verified employer, apply with RefuConnect CV |
| **Community & Support** | Peer mentorship, mental wellness, safe reporting, offline access (USSD/SMS alerts) | Navigation includes Community tab; no exported screen yet |

### 2.4 How It Works (from PDF)

1. **Partner Vetting** — NGOs/employers pass strict audits.
2. **Lightweight Onboarding** — privacy-first registration via mobile or USSD.
3. **Smart Matching** — localized resources matched to user skills.
4. **Verified Delivery** — direct service booking and secure payments.

## 3. Goals, Non-Goals, and Assumptions

### 3.1 MVP Goals

- Deliver a mobile-first web experience aligned with Stitch designs.
- Provide verified listings for services, jobs/grants, and education opportunities.
- Support lightweight onboarding/profile capture for matching and alerts.
- Provide admin/partner workflows for vetting and publishing verified content.
- Build a secure, maintainable backend API with Go, Gin, Gorm, PostgreSQL.
- Establish foundations for multilingual, low-bandwidth, and offline-friendly behavior.

### 3.2 Non-Goals for Initial MVP

- Full native mobile app.
- Full USSD/SMS gateway implementation in first increment (design interfaces, stub/integrate later).
- Real mobile-money disbursement rails in first increment (model and integrate behind provider interface).
- Fully automated AI matching; start with rule-based matching.
- End-to-end legal case management or clinical record systems.

### 3.3 Assumptions to Confirm

- **Primary users:** refugees/asylum seekers, host community, community mobilizers/caseworkers, NGO/service partners.
- **Geography:** initial deployment focused on Kakuma 1-4, Kalobeyei Villages 1-3, Kakuma Town/host areas.
- **Languages:** English, Kiswahili, Somali, Oromo, Arabic (from design/PDF cues).
- **Auth model:** phone-first with optional email; anonymous browsing allowed.
- **Connectivity:** low bandwidth, intermittent connectivity; cached/read-only offline experience is valuable.
- **Verification:** only vetted partners can publish opportunities/services; "Zero Fee / Hakuna Malipo" must be visible where applicable.
- **Data sensitivity:** refugee profile data is sensitive; collect minimum necessary data and apply strict access controls.

## 4. Proposed Technical Architecture

### 4.1 Stack

| Layer | Technology | Rationale |
|---|---|---|
| Backend API | **Go + Gin** | Lightweight, fast, simple HTTP API development. |
| ORM/Data access | **Gorm** | Requested; use with explicit migration strategy and careful query control. |
| Database | **PostgreSQL** | Relational integrity for users, partners, listings, applications, audit trails. |
| Frontend | **HTML + CSS + Tailwind** | Requested; Stitch exports already use Tailwind patterns. |
| Auth | JWT access + refresh tokens, phone OTP/email magic-code ready | Supports mobile-first onboarding; provider integration can be phased. |
| File/object storage | Local disk in dev, S3-compatible in prod | Partner logos, documents, attachments. |
| Background jobs | Go worker / cron (initial), Redis queue later if needed | Notifications, matching, sync, report generation. |

### 4.2 High-Level Components

```text
[Mobile/Web Browser]
        |
        |  HTML/CSS/Tailwind pages
        |  fetch/XHR to JSON API
        v
[Go Gin API]
  - Auth & onboarding
  - Services/Opportunities/Education
  - Applications/Saved items
  - Partner verification/admin
  - Matching & notifications
        |
        +--> [PostgreSQL]
        +--> [Object Storage]
        +--> [Notification Providers: SMS/Email/USSD - phase 2]
        +--> [Mobile Money Provider - phase 2]
```

### 4.3 Backend Project Structure (proposed)

```text
backend/
  cmd/
    api/main.go
    worker/main.go              # optional phase 2
  internal/
    config/
    db/
      migrate/
      seed/
    http/
      handlers/
      middleware/
      routes/
      dto/
    domain/
      users/
      partners/
      services/
      opportunities/
      education/
      applications/
      community/
      notifications/
    repository/
    service/
    auth/
    i18n/
    storage/
  pkg/
    response/
    validator/
    logger/
  go.mod
```

**Convention:** handlers should be thin; business rules in `service`; DB access in `repository`; request/response DTOs separate from Gorm models.

## 5. Domain Model (Initial)

### 5.1 Core Entities

| Entity | Purpose | Key fields (initial) |
|---|---|---|
| `users` | End-user account/profile | id, role, phone, email, display_name, preferred_language, location_zone_id, anonymous, status, created_at |
| `user_profiles` | Extended profile for matching | user_id, skills, education_level, interests, document_status, consent_flags |
| `partners` | NGO/employer/agency | id, name, type, logo_url, description, verification_status, verified_at, contact_info |
| `locations` | Kakuma/Kalobeyei zones | id, name, parent_id, type, latitude, longitude |
| `services` | Verified service listings | id, partner_id, category, title, description, location_id, is_zero_fee, is_verified, availability, contact, offline_cacheable |
| `opportunities` | Jobs/grants/capital listings | id, partner_id, type, title, description, location_id/remote, compensation, deadline_at, is_verified, apply_mode |
| `education_programs` | Scholarships/courses/pathways | id, partner_id, category, title, description, eligibility, deadline_at, mode, is_verified |
| `applications` | User applications/submissions | id, user_id, listing_type, listing_id, status, submitted_at, notes |
| `saved_items` | Bookmarks | id, user_id, listing_type, listing_id |
| `reports` | Safe reporting/feedback | id, reporter_user_id nullable, listing_id nullable, category, message, status |
| `notifications` | SMS/email/in-app alerts | id, user_id, channel, template, payload, status, sent_at |
| `audit_logs` | Security/admin traceability | id, actor_id, action, entity_type, entity_id, metadata, created_at |

### 5.2 Enumerations (initial)

- **UserRole:** `refugee`, `host_community`, `mobilizer_caseworker`, `partner_admin`, `platform_admin`
- **PartnerType:** `ngo`, `employer`, `education_provider`, `government`, `community_org`
- **VerificationStatus:** `pending`, `under_review`, `verified`, `rejected`, `suspended`
- **ServiceCategory:** `legal_protection`, `healthcare`, `education`, `food_aid`, `shelter`, `mental_wellness`, `other`
- **OpportunityType:** `local_job`, `remote_job`, `grant`, `micro_enterprise`, `training`
- **ApplicationStatus:** `draft`, `submitted`, `under_review`, `accepted`, `rejected`, `withdrawn`
- **Language:** `en`, `sw`, `so`, `om`, `ar`

### 5.3 Data Model Notes

- Use UUID primary keys for public-facing resources.
- Never expose internal sequential IDs in APIs.
- Soft-delete listings/content where auditability matters (`deleted_at`).
- Add `source`, `verified_by`, `verified_at`, `last_reviewed_at` to public listings for trust.
- Store multilingual text via translation table or JSONB with controlled keys; start simple: translation table for user-facing listing fields.

## 6. API Design (Initial)

### 6.1 API Conventions

- Base path: `/api/v1`
- JSON request/response.
- Consistent envelope: `{ "data": ..., "meta": ..., "error": ... }`
- Pagination: `page`, `page_size`, cursor later if needed.
- Filtering via query params: `location`, `category`, `verified`, `q`, `language`.
- Auth: `Authorization: Bearer <access_token>`.
- RBAC middleware for partner/admin endpoints.

### 6.2 Endpoint Map (MVP)

#### Auth & Onboarding
- `POST /auth/register` — phone/email/anonymous onboarding.
- `POST /auth/otp/request` — request SMS/email code.
- `POST /auth/otp/verify` — verify code, issue tokens.
- `POST /auth/login`
- `POST /auth/refresh`
- `GET /me` / `PATCH /me` — profile, language, location, role.

#### Public/Protected Listings
- `GET /locations`
- `GET /services` — filter by category/location/verified/search.
- `GET /services/:id`
- `GET /opportunities`
- `GET /opportunities/:id`
- `GET /education`
- `GET /education/:id`

#### User Actions
- `POST /applications`
- `GET /applications/me`
- `POST /saved-items`
- `DELETE /saved-items/:id`
- `GET /saved-items/me`
- `POST /reports` — safe/anonymous reporting.

#### Partner/Admin
- `POST /admin/partners`
- `PATCH /admin/partners/:id/verify`
- `POST /partner/services`
- `POST /partner/opportunities`
- `POST /partner/education`
- `PATCH /partner/listings/:type/:id`
- `GET /admin/reports`
- `GET /admin/audit-logs`

#### System
- `GET /healthz`
- `GET /readyz`
- `GET /meta/bootstrap` — languages, locations, categories, feature flags for frontend.

## 7. Frontend Implementation Strategy

### 7.1 Design Source of Truth

- Use `stitch_ai_project_workspace/refuconnect/DESIGN.md` as token/style reference.
- Use exported Stitch `code.html` screens as layout/content reference, then refactor into maintainable pages/components.
- Preserve design intent: mobile-first, high contrast, 48px touch targets, zero-fee/verified trust cues, low-clutter.

### 7.2 Frontend Structure (proposed)

```text
frontend/
  public/
    images/
    icons/
    manifest.webmanifest      # optional PWA later
  src/
    styles/
      tokens.css              # CSS variables from DESIGN.md
      main.css                # Tailwind entry + custom utilities
    js/
      api.js
      auth.js
      i18n.js
      offline.js
      ui.js
  pages/
    index.html                # landing / entry
    onboarding.html
    services.html
    opportunities.html
    education.html
    community.html
    profile.html
  tailwind.config.js          # if build step used
  package.json                # only for Tailwind build tooling
```

### 7.3 Tailwind/Styling Approach

Two acceptable options; confirm before implementation:

1. **Build-based Tailwind (recommended):** use Tailwind CLI/PostCSS to generate a small production CSS file; keeps utility workflow and clean output.
2. **No-build static Tailwind CDN:** fastest prototype, but less production-ready and harder to control bundle/performance.

**Recommendation:** Option 1 for maintainability, while keeping frontend as plain HTML/CSS/JS (no SPA framework).

### 7.4 Screen Mapping

| Stitch screen | Planned page/module | Backend data |
|---|---|---|
| Refugee Registration Setup | `onboarding.html` | auth/register, locations, languages, profile |
| Verified Services Directory | `services.html` | services, partners, locations, saved items |
| Jobs & Economic Opportunities | `opportunities.html` | opportunities, partners, applications |
| Education & Scholarships | `education.html` | education programs, eligibility rules, applications |
| Missing: Community & Support | `community.html` (design needed or derive from system) | mentorship, wellness, reports, alerts |

### 7.5 Frontend Integration Pattern

- Start as static HTML pages styled with Tailwind.
- Add small vanilla JS modules for API calls, form submission, filters, and state.
- Use progressive enhancement: pages should render meaningful structure before JS data loads.
- Keep components consistent by extracting repeated HTML patterns (header, nav, listing card, badge, filter chip) during implementation.

## 8. Cross-Cutting Concerns

### 8.1 Security & Privacy

- Minimum data collection; clearly separate optional identity fields.
- Encrypt secrets at rest where applicable; HTTPS everywhere in production.
- Hash passwords if password auth used; prefer OTP/magic-code for low-friction mobile access.
- RBAC for admin/partner endpoints.
- Audit log for verification actions, listing changes, and report handling.
- Rate limit auth, OTP, and report endpoints.
- Validate and sanitize all inputs; parameterized DB access through Gorm.
- PII handling policy for refugee data; avoid logging sensitive fields.

### 8.2 Verification & Trust

- Verification badge only for `verified` partners/listings.
- Zero-fee badge must be explicit and auditable.
- Partner vetting workflow requires status history and reviewer identity.
- Report/scam flag flow for suspicious listings.

### 8.3 Low Bandwidth & Offline

- Mobile-first, lightweight pages and optimized images.
- Paginated APIs and compressed responses.
- Cache static assets aggressively.
- Phase 1: "cached" UX indicator and browser storage for recently viewed listings.
- Phase 2: Service Worker for shell/assets and read-only cached listings.
- Phase 3: USSD/SMS alert flows for no-data users.

### 8.4 Internationalization

- Support `en`, `sw`, `so`, `om`, `ar` initially.
- Externalize UI strings in frontend i18n JSON files.
- Store translatable listing content in DB translation tables.
- Design for RTL readiness for Arabic (layout mirroring audit required).

### 8.5 Accessibility

- WCAG 2.1 AA minimum; aim for AAA where design already supports it.
- 48px minimum touch targets.
- Visible focus states, semantic HTML, ARIA labels for icon buttons.
- Text alternatives for icons/badges; do not rely on color alone.

## 9. Delivery Plan / Milestones

### Phase 0 — Alignment (this stage)
- Review this document with stakeholders.
- Confirm MVP scope, auth model, languages, partner verification workflow, and Community screen requirements.
- Decide Tailwind build approach and deployment target.

### Phase 1 — Foundation
- Initialize backend Go module, config, logging, DB connection, migrations.
- Initialize frontend structure and Tailwind token setup from DESIGN.md.
- Create core schema: users, locations, partners, listings.
- Implement health/bootstrap endpoints.

### Phase 2 — Public Discovery MVP
- Implement Services, Opportunities, Education read APIs.
- Build frontend pages from Stitch references.
- Add filters, listing detail views, verified/zero-fee badges, location/language selectors.

### Phase 3 — Onboarding & User Actions
- Implement onboarding/auth/profile endpoints.
- Add save/bookmark, apply, report flows.
- Add basic rule-based matching and "recommended for you" section.

### Phase 4 — Partner/Admin Operations
- Partner login and listing management.
- Admin verification workflow and audit logs.
- Seed initial locations/categories/partners.

### Phase 5 — Hardening & Pilot
- Tests, security review, performance pass, accessibility audit.
- Deployment, backups, monitoring, analytics.
- Pilot feedback loop for Kakuma/Kalobeyei users.

## 10. Testing Strategy

- **Backend unit tests:** services, validation, matching rules, RBAC.
- **Backend integration tests:** Gin handlers + PostgreSQL test DB.
- **Migration tests:** up/down or fresh migrate in CI.
- **Frontend checks:** responsive/manual visual QA against Stitch screens, accessibility checks.
- **Security checks:** auth tests, rate-limit tests, input validation, dependency scanning.
- **Pilot/UAT:** test with low-end Android browsers and low-bandwidth conditions.

## 11. Risks and Open Questions

| Risk / Question | Impact | Proposed action |
|---|---|---|
| PDF is high-level; requirements may be broader than MVP | Scope creep | Lock MVP to 4 visible screens + core APIs first. |
| Community screen not present in Stitch exports | Missing pillar UI | Confirm design/source; derive from design system if needed. |
| USSD/SMS/mobile money integrations require providers | External dependency | Abstract provider interfaces; mock/stub in MVP. |
| Sensitive refugee data | Privacy/compliance risk | Data minimization, RBAC, audit logs, encryption, consent. |
| Gorm misuse can hide SQL/perf issues | Performance/maintainability | Use explicit queries for hot paths; review migrations/indexes. |
| Multilingual + RTL support | UX complexity | Start with i18n foundation; include Arabic RTL audit before launch. |
| Offline claims can be overstated | Trust risk | Clearly label what is cached/available offline. |

## 12. Recommended Immediate Next Steps

1. **Review and approve this plan** — confirm scope, assumptions, and milestone order.
2. **Decide frontend build mode** — Tailwind CLI build recommended.
3. **Create backend skeleton** — Go module, Gin server, config, PostgreSQL, Gorm, migrations.
4. **Create frontend skeleton** — tokenized Tailwind setup and shared layout/components extracted from Stitch screens.
5. **Model the initial PostgreSQL schema** — migrations for users, partners, locations, services, opportunities, education, applications.

---

*Prepared by Opencode after reviewing the RefuConnect PDF, Stitch design system, and exported Stitch screens in this repository.*
