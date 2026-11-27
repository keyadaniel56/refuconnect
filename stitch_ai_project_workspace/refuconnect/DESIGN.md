---
name: RefuConnect
colors:
  surface: '#faf8ff'
  surface-dim: '#d2d9f4'
  surface-bright: '#faf8ff'
  surface-container-lowest: '#ffffff'
  surface-container-low: '#f2f3ff'
  surface-container: '#eaedff'
  surface-container-high: '#e2e7ff'
  surface-container-highest: '#dae2fd'
  on-surface: '#131b2e'
  on-surface-variant: '#3d4947'
  inverse-surface: '#283044'
  inverse-on-surface: '#eef0ff'
  outline: '#6d7a77'
  outline-variant: '#bcc9c6'
  surface-tint: '#006a61'
  primary: '#00685f'
  on-primary: '#ffffff'
  primary-container: '#008378'
  on-primary-container: '#f4fffc'
  inverse-primary: '#6bd8cb'
  secondary: '#904d00'
  on-secondary: '#ffffff'
  secondary-container: '#fe932c'
  on-secondary-container: '#663500'
  tertiary: '#0051d5'
  on-tertiary: '#ffffff'
  tertiary-container: '#316bf3'
  on-tertiary-container: '#fefcff'
  error: '#ba1a1a'
  on-error: '#ffffff'
  error-container: '#ffdad6'
  on-error-container: '#93000a'
  primary-fixed: '#89f5e7'
  primary-fixed-dim: '#6bd8cb'
  on-primary-fixed: '#00201d'
  on-primary-fixed-variant: '#005049'
  secondary-fixed: '#ffdcc3'
  secondary-fixed-dim: '#ffb77d'
  on-secondary-fixed: '#2f1500'
  on-secondary-fixed-variant: '#6e3900'
  tertiary-fixed: '#dbe1ff'
  tertiary-fixed-dim: '#b4c5ff'
  on-tertiary-fixed: '#00174b'
  on-tertiary-fixed-variant: '#003ea8'
  background: '#faf8ff'
  on-background: '#131b2e'
  surface-variant: '#dae2fd'
typography:
  display:
    fontFamily: Plus Jakarta Sans
    fontSize: 32px
    fontWeight: '700'
    lineHeight: 40px
    letterSpacing: -0.02em
  headline-lg:
    fontFamily: Plus Jakarta Sans
    fontSize: 26px
    fontWeight: '700'
    lineHeight: 34px
    letterSpacing: -0.015em
  headline-lg-mobile:
    fontFamily: Plus Jakarta Sans
    fontSize: 22px
    fontWeight: '700'
    lineHeight: 28px
    letterSpacing: -0.01em
  headline-md:
    fontFamily: Plus Jakarta Sans
    fontSize: 20px
    fontWeight: '600'
    lineHeight: 26px
    letterSpacing: -0.01em
  headline-sm:
    fontFamily: Plus Jakarta Sans
    fontSize: 18px
    fontWeight: '600'
    lineHeight: 24px
  body-lg:
    fontFamily: Plus Jakarta Sans
    fontSize: 16px
    fontWeight: '400'
    lineHeight: 24px
  body-md:
    fontFamily: Plus Jakarta Sans
    fontSize: 15px
    fontWeight: '400'
    lineHeight: 22px
  body-sm:
    fontFamily: Plus Jakarta Sans
    fontSize: 13px
    fontWeight: '400'
    lineHeight: 18px
  label-lg:
    fontFamily: Plus Jakarta Sans
    fontSize: 14px
    fontWeight: '600'
    lineHeight: 20px
    letterSpacing: 0.01em
  label-md:
    fontFamily: Plus Jakarta Sans
    fontSize: 12px
    fontWeight: '600'
    lineHeight: 16px
    letterSpacing: 0.02em
  label-sm:
    fontFamily: Plus Jakarta Sans
    fontSize: 11px
    fontWeight: '700'
    lineHeight: 14px
    letterSpacing: 0.04em
rounded:
  sm: 0.25rem
  DEFAULT: 0.5rem
  md: 0.75rem
  lg: 1rem
  xl: 1.5rem
  full: 9999px
spacing:
  gutter: 1rem
  gutter-mobile: 0.75rem
  margin: 1.5rem
  margin-mobile: 1rem
  space-xs: 0.25rem
  space-sm: 0.5rem
  space-md: 1rem
  space-lg: 1.5rem
  space-xl: 2rem
---

## Brand & Style

The design system is grounded in human dignity, clarity, and resilient optimism. Designed specifically for refugees and host community members in resource-constrained environments like Kakuma and Kalobeyei, the interface prioritizes immediate comprehension, accessibility over low-bandwidth connections, and uncompromised trust. 

The aesthetic marries **modern humanist minimalism** with **warm civic clarity**. Rather than appearing clinical or institutional, the UI feels welcoming, luminous, and empowering. It avoids visual clutter, heavy cognitive loads, and decorative novelties, choosing instead purposeful whitespace, robust contrast ratios, and tactile micro-affordances that accommodate non-linear literacy levels and multilingual switching (English, Kiswahili, Somali, Oromo, Arabic).

## Colors

The palette balances hope, agency, and institutional legitimacy while maintaining strict WCAG 2.1 AAA compliance for outdoor sunlight viewability.

- **Primary Teal (`#0d9488` / `#0f766e` on light surfaces):** Represents renewal, safety, and forward momentum. Used for primary CTAs, active navigation states, and verified organizational indicators.
- **Secondary Amber (`#d97706` / `#f59e0b`):** Radiates energy, opportunity, and warmth. Reserved for high-value signals: scholarships, grants, urgent community notices, and verified opportunity tags.
- **Tertiary Blue (`#2563eb`):** Applied selectively for institutional partner linkages (e.g., official UNHCR, LWF, IRC, or HIAS referrals) and informational data points.
- **Neutral Slate (`#0f172a` text, `#f8fafc` canvas, `#f1f5f9` surface-subtle):** Replaces harsh pure blacks with rich, deeply legible slate tones that reduce glare under harsh direct sunlight, backed by clean off-white container layers.
- **Status & Utility:**
  - Success/Offline-Available: `#059669` (Emerald)
  - Critical/Deadline: `#dc2626` (Crimson)
  - Zero-Fee Badge: `#047857` (Forest Green tinted with `#ecfdf5`)

## Typography

The design system employs **Plus Jakarta Sans** across all levels. Its open counters, generous x-height, and contemporary humanist geometric construction provide maximum legibility across lower-resolution Android displays common in camp settings.

- **Multilingual Accommodation:** Font scale allows generous vertical rhythm (`lineHeight` set between 135% and 150%) to prevent diacritic clipping when rendering localized phrases in Somali, Swahili, and Arabic transliterations.
- **Hierarchy Enforcement:** Bold weights (`600` and `700`) are strictly utilized for interactive labels, category anchors, and card headers to allow rapid scanning without requiring exhaustive text reading.
- **Numerics:** Tabular figures are enforced for financial grants, stipend values, and application deadlines to preserve alignment across compact screens.

## Layout & Spacing

A mobile-first, strict 4px/8px modular spacing system directs spatial flow. Because mobile handsets represent the vast majority of touchpoints in Kakuma 1-4 and Kalobeyei, screens favor vertical stacking and clear horizontal gutters over complex multi-column grids.

- **Mobile Viewports (<640px):** Single-column layout with 16px (`1rem`) outer canvas margins and 12px column gutters. Touch targets maintain a mandatory minimum dimension of 48px to support physical accessibility and ease of interaction on budget touchscreens.
- **Tablet / Community Kiosk Viewports (640px - 1024px):** 2-to-4 column fluid grid with 24px margins, accommodating dual-pane list-detail workflows for community caseworkers.
- **Content Density:** High breathing room around cards with condensed inner spacing (`space-sm` to `space-md`) ensures multiple opportunities can fit above the fold without sacrificing clarity.

## Elevation & Depth

To preserve battery efficiency and guarantee rendering performance across legacy hardware, this system avoids blur-heavy glassmorphism and deep drop-shadow stacks. Visual separation is accomplished through **tonal layers and crisp micro-borders**:

- **Level 0 (Canvas Base):** Plain backdrop (`#f8fafc`).
- **Level 1 (Surface Containers / Cards):** Pure white background (`#ffffff`) surrounded by a subtle 1px structural stroke (`#e2e8f0`). No drop shadow in default state.
- **Level 2 (Interactive Floating / Active Filter Bars):** Raised with a soft, directional ambient shadow: `0 2px 6px -1px rgba(15, 23, 42, 0.08)`.
- **Level 3 (Modals / Location Drawer Sheets):** Pure white with a 1px border and high-scrim overlay (`rgba(15, 23, 42, 0.45)`), accompanied by `0 10px 25px -5px rgba(15, 23, 42, 0.12)`.

## Shapes

The system uses `roundedness: 2` (base 8px / `0.5rem`). This strikes an intentional balance: soft and approachable enough to feel human and protective, while retaining the structural precision required for institutional and educational trust.

- **Badges, Status Pills & Micro-indicators:** Full circular pill styling (`9999px`) to immediately separate categorical status from actionable cards.
- **Inputs, Buttons, and Surface Cards:** 8px (`0.5rem`) to 12px (`0.75rem`), producing comfortable thumb anchors.
- **Bottom Sheets & Modal Surfaces:** 16px (`1rem`) top radius for a smooth native mobile feel.

## Components

### Buttons & Interactive Controls
- **Primary Action Button:** Filled Teal (`#0d9488`), white text (`#ffffff`), `font-weight: 600`, minimum 48px height with 16px horizontal padding. Active state darkens to `#0f766e`.
- **Secondary Action Button:** Outlined with a 1.5px border (`#0d9488`), transparent background, and primary teal text.
- **Warning / Deadline Action Button:** Filled Amber (`#d97706`), bold white text, utilized for urgent registration windows.

### Trust & Verification Badges
- **Verified Partner Mark:** Compact pill containing a verified checkmark icon followed by partner agency text (e.g., "UNHCR Verified", "LWF Opportunity"). Background: `#f0fdfa`, border: `1px solid #ccfbf1`, text: `#0f766e`.
- **Zero-Fee Transparency Tag:** Explicit signal preventing exploitation. Solid emerald micro-badge: `#ecfdf5` background, `#047857` text, marked with a clear lock or shield icon ("100% Free / Hakuna Malipo").

### Location & Zone Selector Chips
- **Location Chips (e.g., 'Kakuma 1', 'Kakuma 2', 'Kalobeyei Village 1-3'):**
  - *Inactive:* Surface white, `1px solid #cbd5e1`, `#334155` text.
  - *Active:* Solid teal `#0d9488`, white text, with an instant checkmark prefix.
  - *Format:* Horizontally scrollable row with snap alignment for one-handed mobile navigation.

### Offline & Bandwidth Indicators
- **Offline Indicator Pill:** Static, prominent floating pill at top navigation bar. When device detects network loss: Amber/Emerald status pill stating `"Available offline"` with a local cache sync icon, assuring users that stored details and saved opportunity forms remain securely accessible without data costs.

### Cards & Feed Items
- **Opportunity & Service Card:** Crisp container (`#ffffff`, `border: 1px solid #e2e8f0`, `border-radius: 12px`). Top bar features the organization logo/name and the Zero-Fee badge. Headline links directly to application. Lower shelf features dual meta-tags: Location Chip (e.g., "Kalobeyei Hub 2") and Expiration Date ("Closes in 3 days").

### Input & Search Fields
- **Search Bar:** Sturdy 48px height, `#ffffff` surface, `1.5px solid #cbd5e1` resting state, shifting to `2px solid #0d9488` with a soft teal outer glow on focus. Includes quick clear-text touch targets and embedded voice/audio input cues for users with limited literacy.