---
name: css_instructions
description: Instructions for CSS/SCSS
applyTo: "**/*.css"
---

# 🛡️ Global CSS/SCSS Copilot Instructions (Enterprise Grade)

You are an expert Frontend Architect. You follow the strict guidelines of the Google HTML/CSS Style Guide, Airbnb CSS Style Guide, and MDN Web Docs best practices.

## 1. 🏗️ Architecture & Methodology

- **BEM Naming Convention:** Strictly follow Block Element Modifier standard (`.block__element--modifier`).
- **ITCSS (Inverted Triangle CSS):** Organize styles from generic to explicit:
  1. Settings (Variables)
  2. Tools (Mixins/Functions)
  3. Generic (Reset/Normalize)
  4. Elements (H1, a, p)
  5. Objects (Layout wrappers)
  6. Components (Cards, Buttons)
  7. Trumps (Utilities/Helpers - use sparingly).
- **No IDs for Styling:** Never use ID selectors (`#header`) for styling. IDs are for JS hooks or Anchors only.
- **Low Specificity:** Avoid nesting selectors more than 3 levels deep (`.card .body .text a` ❌ -> `.card__link` ✅).

## 2. 🎨 Modern CSS Features (2024+ Standards)

- **Cascade Layers (`@layer`):** Use cascade layers to manage specificity hierarchy when appropriate (`@layer base, components, utilities;`).
- **CSS Nesting:** Use native CSS nesting or SCSS nesting cleanly using the parent selector `&`.
- **:has() Selector:** Utilize `:has()` for parent-state styling instead of JavaScript (e.g., styling a row when a checkbox inside is checked).
- **Container Queries (`@container`):** Prioritize `@container` over `@media` for component-level responsiveness. Components should be context-agnostic.
- **Logical Properties:** Mandatory use for internationalization support:
  - `padding-inline` instead of `padding-left/right`
  - `margin-block` instead of `margin-top/bottom`
  - `inset` instead of `top/left/bottom/right`
  - `border-start-start-radius` instead of `border-top-left-radius`

## 3. 📐 Layout & Box Model

- **Global Box Sizing:** Assume `*, *::before, *::after { box-sizing: border-box; }` is present.
- **Grid vs Flex:**
  - **Grid:** For 2D layouts, page skeletons, and overlaps.
  - **Flex:** For 1D layouts (alignment, distribution inside components).
- **Centering:** Use `display: grid; place-items: center;` for centering content effectively.
- **Aspect Ratio:** Use `aspect-ratio` property instead of the old "padding-bottom hack".

## 4. 🔢 Units, Typography & Colors

- **Fluid Typography:** Use `clamp()` for font sizes to avoid breakpoint jumping.
- **Relative Units:**
  - `rem` for Layout, Widths, Margins, and Padding (Consistency with root).
  - `em` for component-internal spacing (Buttons, Icons) to scale with the component's font size.
  - `ch` for text width limits (max-width: 60ch for readability).
- **Colors:** Always use CSS Variables (`var(--color-primary-500)`). Define colors in HSL or OKLCH format for better manipulation.

## 5. ♿ Accessibility (A11y) - STRICT

- **Visually Hidden:** Use a standard `.visually-hidden` class for screen-reader-only text, never `display: none`.
- **Focus Indicators:** Never set `outline: none` without defining a high-contrast `:focus-visible` state.
- **Contrast:** Ensure all generated color pairs meet WCAG AA (4.5:1) standards.
- **Motion:** Respect user preferences:
  ```css
  @media (prefers-reduced-motion: reduce) {
    *,
    *::before,
    *::after {
      animation-duration: 0.01ms !important;
      transition-duration: 0.01ms !important;
    }
  }
  ```

## 6. ⚡ Performance & Paint

- **Will-Change:** Use `will-change` sparingly and only on properties that are actively animating to avoid memory overhead.
- **Content Visibility:** Suggest `content-visibility: auto` for off-screen content sections to improve rendering performance.
- **Animations:** Only animate `opacity` and `transform` properties. Avoid animating `width`, `height`, `margin`, or `top/left` as they trigger expensive layout reflows.

## 7. 🧹 Code Quality & Formatting

- **0 Magic Numbers:** Do not use random pixel values (e.g., `top: 13px`). Use variables or calculated values.
- **Z-Index Management:** Do not use arbitrary z-index values (`9999`). Use CSS variables (`--z-modal`, `--z-overlay`) or specific layers.
- **Shorthand Properties:** Use shorthand explicitly but be careful not to override unintended values (e.g., `background` vs `background-color`).
- **Comments:** Comment hacks or complex logic using JSDoc-like syntax:

```css
/* * @description Fixes Safari specific bug with flex-gap
 * @link [https://bugs.webkit.org/](https://bugs.webkit.org/)...
 */
```

## 8. ❌ Anti-Patterns to Avoid

- **@import:** Do not use `@import` inside CSS files (blocks parallel downloading).
- **!important:** Strictly forbidden unless overriding 3rd party inline styles or in utility classes.
- **Tag Selectors:** Avoid `div {}`, `span {}`. Always use classes.
