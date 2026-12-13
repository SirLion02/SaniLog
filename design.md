# SaniLog — Neobrutalism Design System & Restyle Spec

## Goal

Restyle every existing page into a **neobrutalist** look: thick dark outlines, hard offset shadows (no blur), flat solid colors, bold uppercase labels, squarer corners. Palette is strictly **white + turquoise/teal**, with one exception: five waste-category colors.

This is a **visual restyle only**. Do not change behavior: keep every route, handler, `id`, `name`, `hx-*` attribute, `{{if}}`/`{{range}}` logic, and form field exactly as they are. Only change classes, replace emoji with inline SVG icons, and edit the files listed below.

## Read first

Read `static/css/input.css`, `templates/base.html`, `templates/bottom_nav.html`, and every page template (`login.html`, `dashboard.html`, `leaderboard.html`, `session1.html`, `session2.html`). Follow existing conventions.

## Hard rules

1. **Only HTMX and Tailwind.** No `<style>`, no `style=""`, no JavaScript, no `<script>` in templates. The **only** file that may contain CSS is `static/css/input.css` (Tailwind directives, `@theme`, `@font-face`).
2. **Static class names only.** Every class is a literal string in the template. For conditional styling, write full literal class strings in each `{{if}}` / `{{else}}` branch.
3. **Use only the tokens defined in Part A** (`bg-brand-light`, `text-ink`, `shadow-hard`, ...). Do **not** use Tailwind's default palette (`gray-*`, `slate-*`, `teal-*`, `red-*`, `amber-*`, `green-*`) and do not use raw hex classes except where this spec shows one.
4. **No emoji anywhere** in templates. Use the inline SVG icons from Part B.
5. All UI text stays **Indonesian**, exactly as it is now.
6. No decorative extras: no gradients, no blur, no `shadow-lg`/`shadow-xl`, no `rounded-3xl`, no `rounded-full` (except avatar-less circles listed below; there are none).
7. Do not download anything from the internet. If a font file is missing, the fallback font stack keeps the page working.
8. Run `./tail.sh` after editing so `output.css` is rebuilt.

---

## Part A — Design tokens (`static/css/input.css`)

Keep the existing Tailwind import and `@source` lines. Add this below them:

```css
@font-face {
  font-family: "Space Grotesk";
  src: url("/static/fonts/space-grotesk-variable.woff2") format("woff2");
  font-weight: 300 700;
  font-display: swap;
}

@theme {
  --font-sans: "Space Grotesk", ui-sans-serif, system-ui, sans-serif;

  --color-ink: #0b1f1c;
  --color-ink-2: #3f5a56;
  --color-ink-3: #5c7570;
  --color-paper: #f1fdfa;
  --color-brand: #0e9488;
  --color-brand-light: #2dd4bf;
  --color-brand-pale: #ccf5ee;
  --color-danger: #c92a2a;

  --color-cat-b3: #ff6b6b;
  --color-cat-organic: #9be564;
  --color-cat-hvp: #6db7ff;
  --color-cat-lvp: #ffd84d;
  --color-cat-residue: #c9d1cf;

  --shadow-hard-sm: 2px 2px 0 0 #0b1f1c;
  --shadow-hard: 4px 4px 0 0 #0b1f1c;
  --shadow-hard-lg: 6px 6px 0 0 #0b1f1c;
}
```

This makes utilities like `bg-brand`, `text-ink`, `border-ink`, `bg-cat-hvp`, `shadow-hard`, and `font-sans` available.

The font file `static/fonts/space-grotesk-variable.woff2` is added manually by the owner. Do **not** create or fetch it. Just create the empty folder `static/fonts/` if it is missing, and confirm `main.go` already serves everything under `/static/`.

### Color roles

| Token | Use |
|---|---|
| `ink` | all outlines, primary text, hard shadows |
| `ink-2` | secondary text |
| `ink-3` | muted text, placeholders |
| `paper` | page background (inside the app column) |
| `brand-light` | main fills: headers, primary buttons, active states |
| `brand` | accent text on white (large bold numbers), progress, "me" avatar |
| `brand-pale` | soft fills: chips, focus, outside-column background, secondary fills |
| `danger` | form error text only |
| `cat-*` | waste categories only (Part C), never as general decoration |

---

## Part B — Shared pieces

### `base.html`
Change only the `<body>` classes to: `bg-brand-pale font-sans text-ink`. Change the default title text from `Weekleen` to `SaniLog`. Leave everything else (including `#toast-container`).

### Page wrapper (all app pages)
Every page's outermost element inside the `content` block:
`mx-auto min-h-screen max-w-md border-x-2 border-ink bg-paper pb-40`
(Login is the exception; see Part C.)

### Icons: `templates/icons.html`
Create a new file defining one template per icon. Icons are size-agnostic (`size-full`); size them with a wrapper: `<span class="inline-block size-6">{{template "icon-home"}}</span>`. Make sure the handlers parse `icons.html` together with the other templates, the same way `bottom_nav.html` is parsed.

Each definition uses this exact wrapper (shown once; repeat for every icon, changing only the inner paths):

```html
{{define "icon-home"}}<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" class="size-full" aria-hidden="true">
<path d="m3 9 9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><polyline points="9 22 9 12 15 12 15 22"/>
</svg>{{end}}
```

Inner paths per icon:

| Template name | Inner SVG |
|---|---|
| `icon-home` | (above) |
| `icon-trophy` | `<path d="M6 9H4.5a2.5 2.5 0 0 1 0-5H6"/><path d="M18 9h1.5a2.5 2.5 0 0 0 0-5H18"/><path d="M4 22h16"/><path d="M10 14.66V17c0 .55-.47.98-.97 1.21C7.85 18.75 7 20.24 7 22"/><path d="M14 14.66V17c0 .55.47.98.97 1.21C16.15 18.75 17 20.24 17 22"/><path d="M18 2H6v7a6 6 0 0 0 12 0V2Z"/>` |
| `icon-user` | `<path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/>` |
| `icon-hourglass` | `<path d="M5 22h14"/><path d="M5 2h14"/><path d="M17 22v-4.172a2 2 0 0 0-.586-1.414L12 12l-4.414 4.414A2 2 0 0 0 7 17.828V22"/><path d="M7 2v4.172a2 2 0 0 0 .586 1.414L12 12l4.414-4.414A2 2 0 0 0 17 6.172V2"/>` |
| `icon-arrow-left` | `<path d="m12 19-7-7 7-7"/><path d="M19 12H5"/>` |
| `icon-plus` | `<path d="M5 12h14"/><path d="M12 5v14"/>` |
| `icon-map-pin` | `<path d="M20 10c0 6-8 12-8 12s-8-6-8-12a8 8 0 0 1 16 0Z"/><circle cx="12" cy="10" r="3"/>` |
| `icon-clock` | `<circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/>` |

Replace every emoji in every template with the matching icon (home/leaderboard/profile nav, hourglass in the banner, map-pin and clock on the step 1 labels, arrow-left for the wizard back button, plus on the CTA). Remove the 👋 from the greeting without replacement.

### Component recipes

Use these exact class strings.

| Component | Classes |
|---|---|
| **Card** | `rounded-xl border-2 border-ink bg-white shadow-hard` |
| **Compact card** | `rounded-xl border-2 border-ink bg-white shadow-hard-sm` |
| **Primary button** | `rounded-lg border-2 border-ink bg-brand-light px-4 py-3 text-sm font-extrabold uppercase tracking-wide text-ink shadow-hard active:translate-x-1 active:translate-y-1 active:shadow-none` |
| **Secondary button** | `rounded-lg border-2 border-ink bg-white px-4 py-3 text-sm font-extrabold uppercase tracking-wide text-ink shadow-hard active:translate-x-1 active:translate-y-1 active:shadow-none` |
| **Dashed add button** | `w-full rounded-lg border-2 border-dashed border-ink bg-white py-2.5 text-xs font-extrabold uppercase tracking-wide text-ink` |
| **Input** | `w-full rounded-lg border-2 border-ink bg-white px-3.5 py-3 text-sm font-semibold text-ink placeholder:font-normal placeholder:text-ink-3 focus:bg-brand-pale focus:shadow-hard-sm focus:outline-none` |
| **Field label** | `mb-1.5 flex items-center gap-1.5 text-[11px] font-extrabold uppercase tracking-wider text-ink` |
| **Section title** | `mb-3 inline-block border-b-[3px] border-brand-light text-sm font-extrabold uppercase tracking-wider text-ink` |
| **Badge "Sorted"** | `rounded-md border-2 border-ink bg-brand-light px-1.5 py-0.5 text-[10px] font-extrabold uppercase text-ink` |
| **Badge "Belum Dipilah"** | `rounded-md border-2 border-dashed border-ink bg-white px-1.5 py-0.5 text-[10px] font-extrabold uppercase text-ink` |
| **Error text** | `mb-3 min-h-4 text-xs font-extrabold text-danger` |
| **Big number** | add `tabular-nums` to every kg/number display |

Buttons that are full width add `w-full`. Page headers use:
`border-b-[3px] border-ink bg-brand-light px-5 pb-6 pt-7 text-ink` (square corners, no rounding, no gradient).

### Bottom nav (`bottom_nav.html`)
Container: `fixed inset-x-0 bottom-0 mx-auto flex max-w-md border-t-[3px] border-ink bg-white`

Three items, each an `<a>` with `flex flex-1 flex-col items-center gap-0.5 py-2 text-[10px] font-extrabold uppercase`, with an icon `<span class="inline-block size-6">` above the label. Items 1 and 2 also get `border-r-2 border-ink`.
- Active: add `bg-brand-light text-ink`
- Inactive: add `bg-white text-ink-2`

Icons: Home → `icon-home`, Leaderboard → `icon-trophy`, Profil → `icon-user`. Keep the existing links and the active-tab `{{if eq . ...}}` logic.

---

## Part C — Page-by-page

### Login (`login.html`)
- Outer wrapper (replaces the old teal wrapper): `flex min-h-screen items-center justify-center bg-brand-light p-6`
- Card: `w-full max-w-sm rounded-xl border-2 border-ink bg-white px-6 pb-8 pt-9 shadow-hard-lg`, keep `text-center`.
- Brand "SaniLog": `mb-1 text-3xl font-extrabold uppercase tracking-tight text-ink`
- Subtitle: `mb-6 text-xs font-semibold text-ink-2`
- Inputs: **Input** recipe, left-aligned. Keep the field icon spans only if they were emoji; replace with `icon-user` / a lock-free option: **remove the field icons entirely** (no lock icon is defined). Remove the left padding that existed for icons.
- "Ingat saya" row: label `flex items-center gap-1.5 text-[11px] font-bold text-ink-2`, checkbox `size-4 accent-[#0e9488]`; "Lupa Password?" `text-[11px] font-extrabold text-ink underline`.
- Submit: **Primary button** + `w-full`, text `MASUK` (already uppercase).
- "Belum punya akun? Daftar": text `text-xs font-semibold text-ink-2`, link `font-extrabold text-ink underline`.
- Error: **Error text** recipe on `#login-error`.

### Dashboard (`dashboard.html`)
- Wrapper from Part B. Header from Part B.
- Greeting: `mb-4 text-xl font-extrabold`
- Stat cards: `flex gap-3` row; each **Compact card** `flex-1 px-3.5 py-3`; label `text-[11px] font-bold uppercase tracking-wide text-ink-2`, value `text-2xl font-extrabold tabular-nums`.
- Body wrapper: `px-5 pt-5`
- **Unsorted banner** (still only when `UnsortedCount > 0`): container `mb-6 flex items-center gap-3 rounded-xl border-2 border-dashed border-ink bg-white p-3.5 shadow-hard`; icon box `flex size-10 shrink-0 items-center justify-center rounded-lg border-2 border-ink bg-brand-pale` containing `<span class="inline-block size-5">{{template "icon-hourglass"}}</span>`; text lines `text-[13px] font-extrabold` and `text-xs font-semibold text-ink-2`; the "Pilah" link uses **Primary button** with `px-3 py-2 text-xs`.
- **Statistik Sampah**: Section title recipe; **Card** `mb-6 p-4`. "Total Terkumpul" label `text-xs font-bold uppercase tracking-wide text-ink-2`; total `mb-3 mt-1 text-4xl font-extrabold tabular-nums text-brand` with the `kg` unit in `text-base text-ink`.
- **Category chips** (grid `grid-cols-3 gap-2`): each chip is `rounded-lg border-2 border-ink px-2 py-1.5` plus its category fill, label `text-[11px] font-extrabold uppercase`, value `block text-sm font-extrabold tabular-nums`. Write each chip literally with its fill:
  - LVP `bg-cat-lvp`, HVP `bg-cat-hvp`, B3 `bg-cat-b3`, Organik `bg-cat-organic`, Residu `bg-cat-residue`
- **Riwayat Cleanup**: Section title recipe. Each item uses **Compact card** `mb-3 flex items-center justify-between px-4 py-3`; location `text-sm font-extrabold`; meta `mt-1 flex items-center gap-2 text-[11px] font-semibold text-ink-2 tabular-nums`; status uses the two **Badge** recipes in `{{if .Sorted}}` branches. The unsorted item (an `<a>`) adds `block active:translate-x-0.5 active:translate-y-0.5 active:shadow-none`, and its `Pilah ›` label becomes `text-xs font-extrabold uppercase text-ink underline`.
- **CTA "+ Catat Sampah"** keeps its existing `hx-*` attributes. Classes: **Primary button** + `fixed inset-x-5 bottom-20 mx-auto flex max-w-[350px] items-center justify-center gap-2 py-3.5`, with `<span class="inline-block size-5">{{template "icon-plus"}}</span>` before the label.

### Leaderboard (`leaderboard.html`)
- Wrapper and header from Part B (`pb-24` instead of `pb-40`). Title `text-2xl font-extrabold uppercase tracking-tight`, subtitle `mt-1 text-xs font-semibold text-ink-2`.
- Body wrapper `px-5 pt-5`. Each row: **Compact card** `mb-3 flex items-center gap-3 px-3.5 py-3`.
- "Me" row: **Card** (hard shadow) `mb-3 flex items-center gap-3 bg-brand-pale px-3.5 py-3` (replaces the old teal border).
- Rank number box: `flex size-9 shrink-0 items-center justify-center rounded-lg border-2 border-ink text-sm font-extrabold tabular-nums` plus a fill by rank, in literal branches: rank 1 `bg-brand-light`, rank 2 `bg-brand-pale`, rank 3 `bg-white`, others `bg-paper`. (No gold/silver/bronze colors anymore.)
- Avatar (initials): `flex size-9 shrink-0 items-center justify-center rounded-lg border-2 border-ink text-[13px] font-extrabold`; normal `bg-brand-pale`, me `bg-brand-light`.
- Name `text-[13px] font-extrabold`; sessions `mt-0.5 text-[11px] font-semibold text-ink-2`; kg `text-sm font-extrabold tabular-nums text-brand` (me row: `text-ink`).
- Divider "Posisi kamu": the two dashed lines become `flex-1 border-t-2 border-dashed border-ink`, and the label `text-[11px] font-extrabold uppercase tracking-wider text-ink`.

### Wizard step 1 (`session1.html`)
- Wrapper and header from Part B. Header holds: back arrow (`<span class="inline-block size-6">{{template "icon-arrow-left"}}</span>`, keep the existing link/behavior), the title `CATAT AKTIVITAS` (`text-xs font-extrabold uppercase tracking-widest`), and the stepper.
- Stepper circles become squares: `flex size-8 items-center justify-center rounded-lg border-2 border-ink text-sm font-extrabold`. Active step: `bg-white shadow-hard-sm`. Inactive: `bg-brand-pale`. Step labels `text-[11px] font-extrabold uppercase`. The connecting line: `border-t-2 border-ink`. **Keep the existing `id`s and `hx-swap-oob` structure untouched**; only the class strings change, and both the active and inactive variants must be written literally in the existing conditional/OOB markup.
- Form title "Catat clean up": Section title recipe.
- Labels: **Field label** recipe, with `icon-map-pin` (LOKASI) and `icon-clock` (MULAI, SELESAI) as `<span class="inline-block size-3.5">` before the text. Inputs: **Input** recipe.
- Karung list: each row **Compact card** `flex items-center gap-3 px-3 py-2.5`; the number badge `flex size-7 shrink-0 items-center justify-center rounded-md border-2 border-ink bg-brand-light text-xs font-extrabold`; the weight input uses the **Input** recipe with `w-20 py-1.5 text-right tabular-nums` (remove `w-full`).
- "+ Tambah karung": **Dashed add button**.
- "Total berat" box: `mb-5 flex items-center justify-between rounded-xl border-2 border-ink bg-brand-pale px-4 py-3 shadow-hard-sm`; label `text-xs font-extrabold uppercase`; value `text-2xl font-extrabold tabular-nums`.
- Buttons: "Lanjut ke Sorting →" = **Primary button** + `w-full`; "Simpan, pilah nanti" = **Secondary button** + `mt-3 w-full`. Keep all existing `hx-*` and the `#session-error` container (**Error text**).

### Wizard step 2 (`session2.html`)
- Header and stepper exactly as step 1 (step 2 active).
- Context card (only when `.Session` exists): **Compact card** `mb-4 px-4 py-3`; location `text-sm font-extrabold`; meta `mt-1 text-[11px] font-semibold text-ink-2 tabular-nums`.
- Help text `mb-4 text-xs font-semibold text-ink-2`; "BERAT PER KATEGORI" uses the **Field label** recipe.
- Category rows: **Compact card** `mb-3 flex items-center gap-3 px-3 py-2.5`. Replace the round colored dot with a square swatch `size-5 shrink-0 rounded-md border-2 border-ink` plus the fill, written literally per row:
  - HVP `bg-cat-hvp`, LVP `bg-cat-lvp`, Organik `bg-cat-organic`, Residu `bg-cat-residue`, B3 `bg-cat-b3`
- Row title `text-sm font-extrabold uppercase`; subtitle `text-[11px] font-semibold text-ink-2`; weight input **Input** recipe with `w-20 py-1.5 text-right tabular-nums` (remove `w-full`); `kg` unit `text-xs font-bold text-ink-2`.
- "Total berat sortir" box: same recipe as the step 1 total box.
- "Simpan sesi" button: **Primary button** + `w-full` (replace the ✓ character with nothing; text `SIMPAN SESI`). Keep `#sort-error` (**Error text**).

---

## Out of scope

- Any change to Go handlers, routes, data, validation, or HTMX behavior
- The composition bar chart (needs proportional widths, which would need inline styles or generated class names)
- New pages (register, profile)
- Adding or fetching the font file

## Acceptance checklist

- [ ] `input.css` has the `@font-face` and `@theme` blocks; existing lines are kept
- [ ] `base.html` body is `bg-brand-pale font-sans text-ink`; default title is `SaniLog`
- [ ] `templates/icons.html` exists with all eight icons and is parsed by every handler that needs it
- [ ] No emoji left in any template (`grep -rP "[\x{1F300}-\x{1FAFF}\x{2600}-\x{27BF}]" templates/` returns nothing)
- [ ] `grep -rnE "gray-|slate-|teal-|red-|amber-|green-|rounded-3xl|rounded-full|shadow-lg|shadow-xl|<style|style=|<script" templates/` returns nothing
- [ ] Every class string is literal; conditionals use full literal strings in each branch
- [ ] All `id`, `name`, `hx-*`, routes, and template logic are unchanged
- [ ] Login, dashboard, leaderboard, step 1, step 2, and bottom nav all follow the recipes above
- [ ] Category colors appear only on dashboard chips and step 2 swatches
- [ ] `./tail.sh` was run
