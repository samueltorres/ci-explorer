---
name: PRP CI Explorer
colors:
  surface: '#0b1326'
  surface-dim: '#0b1326'
  surface-bright: '#31394d'
  surface-container-lowest: '#060e20'
  surface-container-low: '#131b2e'
  surface-container: '#171f33'
  surface-container-high: '#222a3d'
  surface-container-highest: '#2d3449'
  on-surface: '#dae2fd'
  on-surface-variant: '#bdc8d1'
  inverse-surface: '#dae2fd'
  inverse-on-surface: '#283044'
  outline: '#87929a'
  outline-variant: '#3e484f'
  surface-tint: '#7bd0ff'
  primary: '#8ed5ff'
  on-primary: '#00354a'
  primary-container: '#38bdf8'
  on-primary-container: '#004965'
  inverse-primary: '#00668a'
  secondary: '#b9c8de'
  on-secondary: '#233143'
  secondary-container: '#39485a'
  on-secondary-container: '#a7b6cc'
  tertiary: '#ffc176'
  on-tertiary: '#472a00'
  tertiary-container: '#f1a02b'
  on-tertiary-container: '#613b00'
  error: '#ffb4ab'
  on-error: '#690005'
  error-container: '#93000a'
  on-error-container: '#ffdad6'
  primary-fixed: '#c4e7ff'
  primary-fixed-dim: '#7bd0ff'
  on-primary-fixed: '#001e2c'
  on-primary-fixed-variant: '#004c69'
  secondary-fixed: '#d4e4fa'
  secondary-fixed-dim: '#b9c8de'
  on-secondary-fixed: '#0d1c2d'
  on-secondary-fixed-variant: '#39485a'
  tertiary-fixed: '#ffddb8'
  tertiary-fixed-dim: '#ffb960'
  on-tertiary-fixed: '#2a1700'
  on-tertiary-fixed-variant: '#653e00'
  background: '#0b1326'
  on-background: '#dae2fd'
  surface-variant: '#2d3449'
typography:
  headline-lg:
    fontFamily: Inter
    fontSize: 24px
    fontWeight: '600'
    lineHeight: 32px
    letterSpacing: -0.02em
  headline-md:
    fontFamily: Inter
    fontSize: 18px
    fontWeight: '600'
    lineHeight: 24px
    letterSpacing: -0.01em
  body-md:
    fontFamily: Inter
    fontSize: 14px
    fontWeight: '400'
    lineHeight: 20px
  body-sm:
    fontFamily: Inter
    fontSize: 12px
    fontWeight: '400'
    lineHeight: 16px
  code-md:
    fontFamily: JetBrains Mono
    fontSize: 13px
    fontWeight: '400'
    lineHeight: 18px
  code-sm:
    fontFamily: JetBrains Mono
    fontSize: 11px
    fontWeight: '500'
    lineHeight: 14px
    letterSpacing: 0.02em
  label-caps:
    fontFamily: Inter
    fontSize: 11px
    fontWeight: '700'
    lineHeight: 12px
    letterSpacing: 0.05em
rounded:
  sm: 0.125rem
  DEFAULT: 0.25rem
  md: 0.375rem
  lg: 0.5rem
  xl: 0.75rem
  full: 9999px
spacing:
  unit: 4px
  container-padding: 24px
  gutter: 16px
  stack-xs: 4px
  stack-sm: 8px
  stack-md: 16px
---

## Brand & Style
The design system is engineered for high-velocity engineering teams monitoring CI/CD health. The brand personality is **precise, functional, and authoritative**, prioritizing information density over decorative white space. 

Drawing from **Modern Corporate and Developer Tool** aesthetics, the system utilizes a high-contrast dark-mode default to reduce eye strain during prolonged monitoring. The visual language is "Technical Minimalist"—eliminating all unnecessary ornamentation to ensure that the user's focus remains entirely on build performance and failure patterns. The UI should feel like a high-performance instrument: responsive, predictable, and dense with actionable data.

## Colors
This design system utilizes a **Technical High-Contrast** palette optimized for data-dense environments. 

- **Foundation:** The background uses a deep `surface_background` (#020617) to provide a recessive base for content. `surface_container` is used for cards and table rows to create subtle hierarchy.
- **Accents:** A vibrant sky blue acts as the primary action color, ensuring interactive elements are distinct.
- **Semantic Status:** These are the most critical colors in the system. 
    - **Emerald (Pass):** Used for successful build icons and uptime percentages.
    - **Crimson (Fail):** Used for failed tests and critical error logs.
    - **Amber (Timeout):** Used for flaky tests and stalled jobs.
    - **Blue (Fixture Impact):** Used specifically to highlight infrastructure or environment-related changes.

## Typography
The typography strategy employs a dual-font approach to balance readability with technical precision.

- **Inter** is the primary typeface for all UI labels, navigation, and body text. It is chosen for its exceptional legibility at small sizes and high x-height.
- **JetBrains Mono** is used for all technical strings, including Commit SHAs, Job IDs, file paths, and log output. This provides a clear visual distinction between metadata and interface labels.
- **Hierarchy:** We use a compact scale. Headlines are kept relatively small to maximize the number of rows visible on a standard 1080p dashboard. `label-caps` is used for table headers and section grouping.

## Layout & Spacing
The design system follows a **Fixed-Fluid Hybrid** model. The sidebar navigation remains fixed at 240px, while the main content area expands to fill the viewport, utilizing a 12-column grid for dashboard widgets.

- **Density:** We use a tight 4px base unit. Component internal padding is minimized (e.g., 8px vertical padding for table rows) to allow for "at-a-glance" monitoring of 20+ records without scrolling.
- **Breakpoints:** 
    - **Desktop (1440px+):** 12 columns, 24px margins.
    - **Tablet (768px - 1439px):** 6 columns, 16px margins. Metric cards stack 2x2.
    - **Mobile (<767px):** Single column, 12px margins. Tables transition to a simplified card list.

## Elevation & Depth
In this design system, depth is communicated through **Tonal Layering and Low-Contrast Outlines** rather than shadows. This maintains the "flat" developer tool aesthetic.

- **Surface 0 (Background):** #020617 (Canvas).
- **Surface 1 (Cards/Tables):** #0F172A. Elements at this level use a 1px solid border (#1E293B) to define boundaries.
- **Surface 2 (Popovers/Modals):** #1E293B. These elements use a subtle ambient shadow (Black, 25% opacity, 12px blur) to differentiate from the base layout.
- **Active State:** Hovering over interactive rows or cards triggers a subtle background shift to #1E293B or a primary-colored left-accent border.

## Shapes
The shape language is **Soft (0.25rem)**. This provides a professional, modern feel without the playfulness of fully rounded corners.

- **Standard Elements:** Buttons, input fields, and status chips use the 4px (0.25rem) radius.
- **Large Elements:** Metric cards and data tables use the 8px (0.5rem) radius.
- **Status Indicators:** Small circular pips (non-rounded) are used for "Live" indicators to signify a different class of information.

## Components
- **Data Tables:** High-density. Use zebra-striping on hover. The first column is usually a status icon or Commit SHA (JetBrains Mono). Text should be truncated with ellipses, not wrapped.
- **Metric Cards:** Should feature a "Primary Value" (e.g., 99.2%), a "Context Label" (e.g., Success Rate), and a "Trend Indicator" (e.g., +0.2% vs last 24h) using semantic status colors.
- **Status Chips:** Small, low-saturation backgrounds with high-saturation text. For example, a "Fail" chip uses a dark red background with bright crimson text.
- **Navigation:** Vertical sidebar for primary app sections (Dashboard, Tests, Fixtures, Settings). Use "Ghost" style icons that fill/highlight on the active state.
- **Input Fields:** Dark background (#020617), 1px border (#1E293B). Focus state uses a 1px Primary Blue border with no outer glow.
- **Build Timeline:** A horizontal sparkline or bar chart component showing the last 50 builds as colored slivers (Green/Red/Amber) for immediate pattern recognition.
