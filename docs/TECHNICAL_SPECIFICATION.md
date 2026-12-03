# TomLights — Technical Specification

> **Version**: 1.0
> **Status**: Ready for implementation

A one-page landing site for "Magnetna šinska rasveta" (magnetic track
lighting) plus a small admin panel for products, prices and sales.
Owner: Tom Studio 021 doo.

Implementation follows [`SERVICE_DEVELOPMENT_STANDARD.md`](./SERVICE_DEVELOPMENT_STANDARD.md)
and [`PROTO_DEVELOPMENT_STANDARD.md`](./PROTO_DEVELOPMENT_STANDARD.md).

---

## 1. Scope

**In scope**

- Public landing page: Hero, Sistem, Advantages, Katalog, Kako naručiti, Footer.
- Subpages: `/o-sistemu` (how the system works), `/sertifikacija` (CE documents).
- Admin panel: login from config, products with an ordered detail list,
  prices and discounts with full price history, orders (internal sales log).
- Backend API serving both.
- Runs with `docker compose up`.

**Out of scope**: online payment, cart/checkout on the site, customer
accounts, multiple admin users, stock management. Hosting, domain, HTTPS and
backups are handled by the owner.

**Stack** (already in the repo)

| Layer | Technology |
| --- | --- |
| Backend | Go, go-atlas, gRPC :7779 + HTTP :9080 |
| Database | MongoDB |
| Frontend (public + admin) | Nuxt 3, Nuxt UI, Tailwind, Node server runtime calling gRPC |
| Images | Local volume (`app.uploads.dir`), served over HTTP |
| Deploy | Docker / docker compose |

---

## 2. Design system

Block structure mirrors `my-business-crm-go/web-public` (full-bleed photo
hero, large bold headings, flat light sections alternating with dark ones,
thin-bordered cards, no gradients or shadows), recoloured to white, dark grey
and butter yellow.

| Token | Value | Use |
| --- | --- | --- |
| `surface.base` | #FFFFFF | Page background, cards |
| `surface.subtle` | #EEEEEB | Alternate light sections |
| `surface.dark` | #2B2B2B | Dark sections (Advantages, Footer) |
| `text.primary` | #2B2B2B | Body text on light, hero text |
| `text.secondary` | #6B6B6B | Captions, notes |
| `text.inverse` | #FFFFFF | Text on dark |
| `accent.butter` | #F6E7A1 | Buttons, active category, discount badge |
| `accent.butterDark` | #E8D27A | Button hover, accent borders |
| `border` | #E5E5E5 | Card and input borders |

- Font: one sans-serif with Latin Extended (š, ć, č, ž, đ), e.g. Inter or
  Manrope. Hero heading 2.5 / 4 / 5 rem (mobile / lg / xl), weight 700,
  line-height 1.05. Section headings 2–2.5 rem, weight 600.
- Compact spacing: sections 40 px vertical padding (56 px on desktop), grids
  16 px gaps. Radius 4 / 8 / 12 px; spacing unit 4 px; container max-width 1280 px
  (1800 px on 2xl); side padding 16 px mobile, 32 px desktop.
- Buttons: primary = butter fill + dark text; secondary = dark outline.
- Section headings that remain (Sistem, Kako naručiti) are centred.
- Reveal-on-scroll fade, smooth scroll to anchors, respect
  `prefers-reduced-motion`.
- Tokens in `web/app/design/tokens.js`, mapped into Tailwind / Nuxt UI config.
- Language: Serbian Latin (sr-Latn) via i18n, ready for more locales.

---

## 3. Landing page

One page at `/`. Menu items scroll to anchors `#katalog`, `#porudzbina`, `#kontakt`
(the scroll-down chevron leads to `#sistem`). Responsive from 360 px.

### 3.1 Hero

- 100vh (min 560 px), full-bleed image: a magnetic track set at an angle
  with lit fixtures on a white background. No overlay; text in dark grey
  (`text.primary`).
- **Top left**: H1 "Magnetna šinska rasveta", left-aligned.
- **Top right**: horizontal menu — Katalog, Kako naručiti, Kontakt. Dark text,
  butter underline on hover. Mobile: burger (top
  right) → full-screen overlay menu.
- **Bottom right**: "TOM lights" wordmark.
- Scroll-down chevron at the bottom centre.
- After the hero scrolls out, a compact sticky top bar appears (logo left,
  menu right).

### 3.2 Sistem

- Desktop: two columns — **left** 4 images in a 2×2 grid, **right** heading
  + text. Mobile: images first, then text.
- Images (`web/public/images/system/`), click opens a lightbox:
  1. Set of 3 pieces in an interior.
  2. All system components in one picture.
  3. Installation types (recessed, surface, suspended).
  4. A set with the smart-home app on a phone in front.

**Heading:** Magnetna šinska rasveta — svetlo koje se prilagođava vama

**Text:**

> Magnetna šinska rasveta je moderan sistem osvetljenja u kome se svetiljke
> magnetom pričvršćuju za tanku šinu i slobodno pomeraju duž nje, bez alata i
> bez novog povezivanja. Jedna šina napaja ceo sistem, a vi birate kombinaciju
> svetiljki koja odgovara vašem prostoru. Šina se može ugraditi u plafon,
> montirati nadgradno ili spustiti na sajlama, pa se uklapa u stan, poslovni
> prostor ili lokal. Sve svetiljke su pametne: jačinu i boju svetla, od tople
> 2700 K do hladne 6000 K, podešavate iz aplikacije na telefonu. Raspored
> menjate kad god poželite — svetiljku dodate, pomerite ili zamenite za
> nekoliko sekundi.

**Meta description:** Magnetna šinska rasveta TOM lights: pametne LED
svetiljke 2700–6000 K, ugradna, nadgradna i visilica montaža, garancija 24
meseca.

### 3.3 Key advantages

Dark section with no heading, 3 cards in a row (stacked on mobile), each
with icon, title, text:

| # | Title | Text |
| --- | --- | --- |
| 1 | Pametna rasveta | Upravljajte svetlom iz aplikacije na telefonu: scene, rasporedi i uključivanje na daljinu. |
| 2 | Svetlo po meri | Od tople 2700 K do hladne 6000 K u jednoj svetiljci, uz podešavanje jačine svetla. |
| 3 | Sigurna kupovina | Garancija 24 meseca na sve proizvode, od dana kupovine. |

### 3.4 Katalog

- No section heading (the menu item is enough); the category buttons come
  first.
- Category buttons: **Sve** (default), **Svetiljke**, **Šine**,
  **Kontrolni blokovi**, **Više** (downlights and other non-track
  luminaires), **Ostalo** (accessories: connectors, end caps, suspension
  kits, power supplies). Active button = butter fill.
- Grid: 3 per row desktop, 2 tablet, 1 mobile.
- First 6 products; **Učitaj još** loads the next 6 (cursor pagination).
  Switching category resets to the first 6.
- Only published, non-deleted products: **featured** first (already ordered
  for realized projects), then by `sortPosition`, then oldest first. A
  variant family (see 4.2) is one card and counts once for pagination.
- **Product card**: main image (hover/swipe through up to 5 images), name,
  short description, ordered detail list ("Snaga: 12 W"), price.
- **Variant card**: above the price, one row of buttons per variant
  parameter with more than one value (e.g. "Snaga: 10 W / 20 W / 30 W",
  "Boja: crna / bela"); selected = dark fill. Picking a value shows that
  variant's photos, details and price (incl. its own discount). Values that
  don't combine with the other picks are dimmed but clickable (jump to the
  first variant with that value). Default = the family head.
- **Price**: RSD, VAT included, format `1.234,00 RSD`.
  - Active discount: new price bold, old price struck through, butter
    "−X%" badge, line "Najniža cena u poslednjih 30 dana: N RSD".
  - Price on request: "Cena na upit" instead of a price.
- No order button on the card; visitors order through the contacts in the
  footer and the "Kako naručiti" section.

### 3.5 Kako naručiti

Section `#porudzbina` (replaces the former FAQ). Static i18n content
(`order.*`). Centred heading, a short invitation to get in touch, then the
order process as six numbered steps (3 per row desktop, 2 tablet, 1 mobile):

1. **Kontakt** — phone, email or Instagram; plan, photos or room dimensions
   if available.
2. **Povratni poziv** — we call back within one working day.
3. **Proračun** — calculation of tracks, luminaires, power supplies and
   control blocks, plus a lighting layout.
4. **Ponuda** — offer with the full list and prices.
5. **Plaćanje** — by pro-forma invoice or cash on delivery.
6. **Isporuka** — courier across Serbia: up to 5 working days if in stock,
   up to 45 days if ordered.

Buttons: **Pozovite nas** (`tel:`), **Kopirajte mejl** (copies the address,
toast "Email kopiran"), **Instagram**. Certificates and the PDF catalog moved
to the footer (`/sertifikacija`, "Katalog PDF"); the 24-month warranty is in
the advantages strip.

### 3.6 Footer / Kontakt

Dark section with no heading, only the contacts. Contacts live in one
config/i18n place (placeholders for now):

- Adresa: Bulevar oslobođenja 1, 21000 Novi Sad (Google Maps link)
- Email: info@tomlights.rs (`mailto:`)
- Telefon: +381 60 000 0000 (`tel:`)
- Instagram: @tomlights (link + icon)

Bottom line: a discreet admin login link on the left, "© 2026 Tom Studio
021 doo" on the right.

### 3.7 Static assets

- `web/public/images/hero.jpg`: photo by Denovo Agency on Unsplash
  (https://unsplash.com/photos/black-vanity-light-EwMyJ8estqk, Unsplash
  License: free commercial use, no attribution required), tilted 9° and
  cropped to 16:10.
- `web/public/images/system/1–4.jpg`: real photos composed to match the
  illustrations in `system/illustrated/` (same scenes per §3.2); copies in
  `system/photos/`, sources in `web/public/images/CREDITS.md`.
- Product placeholder image: illustration.
- `web/public/docs/katalog.pdf`, `web/public/docs/sertifikat-*.pdf`.

### 3.8 SEO and performance

- SSR; `/` cached with SWR 300 s.
- Title, meta description, Open Graph image, `Product` JSON-LD for
  published products.
- Static photos (`public/images`) are pre-scaled to WebP once (`npm run
  images` → `<name>-<w>.webp`, committed) and served as plain files with a
  `srcset`: the server never re-encodes them per visitor. Uploaded product
  photos are scaled on demand by `/img/:w/:file` and cached in memory. Lazy
  below the fold; the hero image is preloaded with `fetchpriority=high`.

---

## 4. Admin panel

At `/admin` in the same Nuxt app: Proizvodi, Prodaja, logout.
Desktop-first, usable on a phone.

### 4.1 Authentication

- One admin from config: `app.admin.username`, `app.admin.password`
  (plain text in the environment). On every start the backend stores the
  password's bcrypt hash in the MongoDB `admins` collection (only if it
  changed) and `Login` checks against that hash. No registration or
  password reset; change the password in config and restart.
- `AuthService.Login` returns a signed token (HMAC with
  `app.admin.sessionSecret`, TTL `app.admin.sessionTtl`, default 12 h).
- Nuxt stores it in an `httpOnly`, `Secure`, `SameSite=Strict` cookie and
  forwards it as `authorization: Bearer <token>`. `/admin/**` redirects to
  `/admin/login` without a valid session.
- Login rate-limited: 5 attempts / minute / IP.

### 4.2 Products

**List**: thumbnail, name, category, current price, active discount,
published, sort position. Filter by category and published, search by name
or SKU, drag-and-drop reorder (sends `Update` per moved product).

**Cenovnici (Word)**: downloads showroom price tags of every published
product, grouped by category (the catalog's order, a heading per category).
A tag is one product as a single plain table, kept on one page: the photo
on the left over the full height; on the right the name, then a table
"Varijanta | Cena/kom sa PDV-om" with a row per variant: its axis values and
dimensions ("12 W · Ø 48 × L 118 mm"; a product without variants: its power
or length and dimensions, else "1 kom"), prices per piece in yellow; during a
discount a second line gives the regular price. "company · date" sits small
in the bottom right corner. Built by the backend
(`internal/pkg/reports`).
"Ponovo generiši PDF" regenerates the public catalog PDF.

**Edit form**

| Field | Type | Rules |
| --- | --- | --- |
| Name | text | required, ≤ 120 chars |
| Slug | text | auto from name, unique |
| Category | select: Svetiljke / Šine / Kontrolni blokovi / Više / Ostalo | required |
| Short description | textarea | ≤ 300 chars |
| SKU | text | optional, unique if set |
| Images | upload, reorder, delete | JPG/PNG/WebP, ≤ 5 MB each, up to 10; first = main |
| Details | ordered list of label + value | add, edit, delete, drag to reorder; shown on the card in this order. Standard order (button "Standardni redosled", labels suggested): Sistem, Snaga, Napon, Temperatura boje, CRI, Ugao snopa, Jačina svetla, Upravljanje, Nagib, Rotacija, Pravac svetla, Sijalica, Dimenzije, Dužina, Provodnici, Domet, Boja, Zaštita, Kućište (always last) |
| Price on request | toggle | hides price and discount on the site |
| Published | toggle | only published products appear on the site |
| Sort position | number | lower = earlier in the grid |

Delete is a soft delete: hidden from site and lists, still referenced by
orders and price history, slug/SKU freed.

**Variants** (tab "Varijante"). A family is a set of normal products —
each with its own SKU, price history, discounts, photos and order lines —
linked by `familyId`, plus the family's parameters `variantAxes` (detail
labels such as "Snaga", "Boja"). A variant's values are its own details with
those labels; its display name is "Naziv · 20 W · crna" (admin, orders,
XLSX export, structured data).

- **Napravi / Dodaj varijante**: enter parameters and values; every
  combination not yet in the family is listed with SKU and price
  (pre-filled with this product's regular price) and is created as a copy of
  this product (name, description, category, photos, details with the
  values set) plus a regular price record. "Objavi odmah" sets `published`.
- Members table: photo, values, SKU, price, published, **Izdvoji** (leave
  the family).
- **Primeni i na ostale varijante** (edit form, family members only): on
  save, copies the ticked fields to the other members — name, description,
  details (shared ones; each keeps its own parameter values) on by default,
  photos and price-on-request off.
- Category and `variantAxes` are always the same across a family: changing
  them on one member updates the others; a new member adopts the family's.

### 4.3 Prices, discounts, history

Prices are never edited in place; every change is a new immutable **price
record**.

- **Regular price**: amount (RSD, VAT incl.) + start (default now). The
  newest started regular record wins.
- **Discount**: integer percent (or a final price, percent derived), start,
  optional end. Stored with its own final amount.
- **Effective price at T**: the discount active at T, else the newest
  regular record started by T.
- **Lowest price in last 30 days**: for an active discount, the lowest
  effective price in the 30 days before the discount started
  (`app.prices.lowestPriceWindow`). Shown as the struck-through old price
  (Serbian consumer protection rule / EU Omnibus).
- Future-dated records are allowed; prices are computed on read, so no
  background job is needed.
- **History tab**: all records, newest first — type, price, discount %,
  starts, ends, created at. Only a record that has not started can be
  cancelled (soft delete).

### 4.4 Orders (Prodaja)

Internal sales log, not a checkout.

- **Create**: date (default today), customer (optional free text), lines
  (product search + quantity), note.
- Adding a product snapshots its name and **effective price on the order
  date**; unit price can be overridden per line (negotiated price, price on
  request). Line and order totals are computed.
- **Status**: Kreirana (created, default) ↔ Završena (finished). One button,
  revertible. No stock effect.
- **List**: date, number (`2026-0001`), status, item count, total, note
  preview. Filter by date range and status; search number, customer, note.
  Sum of totals for the filtered range at the bottom.
- Edit and soft delete allowed; saves carry the etag.
- **Period**: year and month (default: the current month; "Svi meseci" =
  the whole year), or from–to dates with "Proizvoljan period".
- Excel (XLSX) export with its own period picker (starting from the list's)
  plus the list's status and search; built by the backend
  (`internal/pkg/reports`, excelize streaming writer).
- **Garantni list** (Word) on the order page, to print and hand over with
  the goods: seller (site contacts, PIB and MB from
  `catalogpdf.CompanyLegal`), order number, purchase date (the order
  date), warranty end (+24 months), customer, the lines (name snapshot, SKU
  of the product if it still exists, quantity), the warranty terms, place
  and date, signature lines. Editable before printing.

### 4.5 Česta pitanja (FAQ)

Internal answer base for consulting customers by mail, phone or Instagram;
not shown on the site. Question (≤ 300), answer (≤ 4000, plain text).
Drag-and-drop or arrows rank them (positions renumbered 10, 20, …, one
`Update` per moved question); a new question goes last. Search by words of
the question (backend: folded `question_search`, every word must match),
edit in a dialog, soft delete.

---

## 5. Data model (MongoDB)

**Common fields on every collection**

| Field | Type | Notes |
| --- | --- | --- |
| `_id` | string (UUID) | `uuid.NewString()` in the entity constructor |
| `cursor_id` | ObjectID | `ListCursor` tie-breaker, unique index |
| `created_at`, `updated_at` | datetime (UTC) | set by the entity |
| `deleted_at` | datetime / explicit `null` | soft delete; unique indexes partial on `{deleted_at: null}` |
| `etag` | string | OCC, rolled by `BeforeUpdate()` |

Money: `int64` × 100 with `_amount` suffix. Percentages: `int32`, 0–100.
Enums: `int32`, aligned with proto values (0 = unspecified).

**`products`**

| Field | Type | Notes |
| --- | --- | --- |
| `slug` | string | unique, partial |
| `sku` | string, optional | unique, partial |
| `name` | string | |
| `short_description` | string | |
| `category` | int32 `ProductCategory`: 1 lights, 2 tracks, 3 control, 4 other, 5 more | |
| `images` | array of {`path`, `alt`} | display order |
| `details` | array of {`label`, `value`} | display order |
| `price_on_request` | bool | |
| `published` | bool | index (`published`, `category`, `catalog_order`) |
| `sort_position` | int32 | |
| `featured` | bool | already ordered for a realized project; same on all family members |
| `catalog_order` | int64 | derived on every write: `sort_position`, plus 2³² when not featured. The list sort key (cursor pagination sorts by one field; ties by `cursor_id`, i.e. creation order) |
| `family_id` | string (UUID), optional | variant family; index (`family_id`, `catalog_order`) |
| `variant_axes` | array of string | detail labels that vary in the family; same on all members |
| `family_head` | bool | derived: the published member with the lowest `sort_position` (then oldest); true for standalone products, missing = true. Index (`deleted_at`, `published`, `family_head`, `category`, `catalog_order`) for the catalog |

**`price_records`**

| Field | Type | Notes |
| --- | --- | --- |
| `product_id` | string (UUID) | index (`product_id`, `starts_at`) |
| `kind` | int32 `PriceKind`: 1 regular, 2 discount | |
| `price_amount` | int64 | final price of this record |
| `discount_percentage` | int32 | discount only |
| `starts_at` | datetime | |
| `ends_at` | datetime / null | discount only; null = open-ended |

Records are never updated; cancel = soft delete of a not-yet-started record.
Effective, old and 30-day lowest prices are computed by the prices service on
read; nothing is copied onto the product.

**`orders`**

| Field | Type | Notes |
| --- | --- | --- |
| `number` | string `YYYY-NNNN` | unique, partial; atomic `$inc` on a `counters` document |
| `ordered_at` | datetime | order date (midnight Europe/Belgrade, stored UTC); index |
| `status` | int32 `OrderStatus`: 1 created, 2 finished | index |
| `finished_at` | datetime / null | |
| `customer` | string | optional |
| `items` | array of {`product_id`, `product_name`, `quantity`, `unit_price_amount`, `line_total_amount`} | snapshots |
| `total_amount` | int64 | |
| `note` | string | |

**`faqs`**

| Field | Type | Notes |
| --- | --- | --- |
| `question` | string | ≤ 300 |
| `question_search` | string | derived on every write: the question folded (lower case, no diacritics, Cyrillic → Latin) for word search |
| `answer` | string | ≤ 4000, plain text |
| `sort_position` | int32 | index (`deleted_at`, `sort_position`) |

Indexes via migrations, one file per concern:
`<unix-ts>_<resource>_<concern>.go`.

---

## 6. API

### 6.1 Proto conventions

- Types: `proto/types/<domain>/<entity>.proto`, package
  `tomlights.types.<domain>`, no validation.
- Services: `proto/services/grpc/<domain>/v1/<entity>_service.proto`,
  package `tomlights.grpc.<domain>.v1`. Create/Update fields on the request,
  protovalidate rules (`uuid` on every id, `enum.defined_only`, length and
  range bounds).
- camelCase fields; timestamps `int64` Unix seconds (`createdAt`,
  `orderedAt`, `startsAt`, …); money `…Amount`; references `{entity}Id`.
- `etag` = field 101 on entities; `optional Options options = 99` on every
  request (`readMask`, `updateMask`, `etag`).
- Lists: shared `Pagination` (limit + cursor), `SortDirection`,
  `PeriodFilter` from `types/common/`; response `items`, `nextCursor`,
  optional `total`.
- Methods: `Create / Get / Update / Delete / List`; Delete is soft.

### 6.2 Services

| Service | Methods | Access | Notes |
| --- | --- | --- | --- |
| `catalog.v1.CatalogService` | `List`, `Get` | public | Published, non-deleted. Filter `categories`; `pagination.limit` = 6 + cursor; sorted featured first, then `sortPosition`, then oldest. Item = product + `priceAmount`, `oldPriceAmount`, `discountPercentage`, `lowestPrice30dAmount`, `priceOnRequest`. Lists family heads only; `variants` = all published members, each priced. |
| `auth.v1.AuthService` | `Login` | public, rate-limited | Returns `token`, `expiresAt`. |
| `product.v1.ProductsService` | `Create`, `Get`, `Update`, `Delete`, `List` | admin | `details`, `images`, `sortPosition`, `published`, `featured`, `priceOnRequest` are plain fields; `featured` set on one member applies to its family. Sort `FIELD_SORT_POSITION` = catalog order (featured first). Filter: `categories`, `published`, `searchQuery` (name, SKU), `createdAt` period, `familyIds`, `familyHeadsOnly`. `familyId` / `variantAxes` on Create/Update (empty `familyId` leaves the family); `familyHead` is derived. |
| `price.v1.PricesService` | `Create`, `Delete`, `List` | admin | No `Update`. `Delete` only before `startsAt`, else `FAILED_PRECONDITION`. Scope `productId`; filter `kinds`, `startsAt` period. |
| `order.v1.OrdersService` | `Create`, `Get`, `Update`, `Delete`, `List` | admin | `status` is a plain `Update` field. Filter: `statuses`, `productIds`, `searchQuery` (number, customer, note), `orderedAt` period; response adds `sumTotalAmount`. |
| `faq.v1.FaqService` | `Create`, `Get`, `Update`, `Delete`, `List` | admin | Sorted by `sortPosition` (ties: oldest first). Filter `searchQuery` (every word in the question, case and diacritics ignored). |

### 6.3 Service dependencies

Each service owns one storage and reaches other data only through another
service via a narrow interface declared on the consumer side:

| Service | Storage | Depends on |
| --- | --- | --- |
| ProductsService | `products` | — |
| PricesService | `price_records` | `ProductGetter` (ProductsService) |
| OrdersService | `orders` | `ProductGetter` (ProductsService), `PriceResolver` (PricesService) |
| CatalogService | — | `ProductsLister` (ProductsService), `PriceResolver` (PricesService) |
| FaqService | `faqs` | — |
| InquiryService | — | `ProductsLister` (ProductsService): the email names each requested SKU (name · variant · voltage, SKU below) |
| ReportsService | — | OrdersService, CatalogService; product photos from the uploads directory |
| AuthService | — | credentials passed in by `internal/fx` |

No cycles.

### 6.4 Auth interceptor

Custom gRPC interceptor (go-atlas has none): `CatalogService/*`,
`InquiryService/Send`, `AuthService/Login` and
health pass; all other methods require a valid
`authorization: Bearer <token>`. `errs.ErrUnauthenticated` →
`UNAUTHENTICATED` in `MapError`.

### 6.5 Image upload (HTTP)

`POST /v1/admin/uploads` (multipart) in `internal/transports/http/uploads`:
positional constructor, one error-mapping function, same token check.
Files stored in `app.uploads.dir`, served at `/uploads/*`.

### 6.5a Reports (HTTP)

`internal/transports/http/reports`, same token check, the file built in
memory and sent as an attachment:

- `GET /v1/admin/reports/orders.xlsx?from=&to=&status=&q=&name=` — the
  orders matching the filter, newest first, and their sum; `name` (the
  period, `[a-z0-9_-]`) names the file `prodaja-<name>.xlsx`.
- `GET /v1/admin/reports/price-tags.docx` — `cenovnici-<date>.docx`. One
  document at a time (photo decoding is the memory peak); the heap is handed
  back to the OS afterwards.
- `GET /v1/admin/reports/warranty.docx?order=<id>` —
  `garantni-list-<number>.docx`, the order's warranty card; 404 for an
  unknown order.

### 6.6 Nuxt server routes

| Route | Calls |
| --- | --- |
| `GET /api/products` | `CatalogService.List` |
| `POST /api/admin/login`, `POST /api/admin/logout` | `AuthService.Login` / clears cookie |
| `/api/admin/products[/:id]` | `ProductsService.*` (`?familyId=` lists a family) |
| `POST /api/admin/products/:id/variants` | `ProductsService.Update` + `Create` per variant + `PricesService.Create` (regular price) |
| `POST /api/admin/products/:id/family` | `apply`: `ProductsService.Update` per member; `detach`: clears `familyId` |
| `/api/admin/products/:id/prices[/:priceId]` | `PricesService.*` |
| `/api/admin/orders[/:id]` | `OrdersService.*` |
| `GET /api/admin/orders.xlsx` | backend `GET /v1/admin/reports/orders.xlsx`, streamed through |
| `GET /api/admin/price-tags.docx` | backend `GET /v1/admin/reports/price-tags.docx`, streamed through |
| `GET /api/admin/orders/:id/warranty.docx` | backend `GET /v1/admin/reports/warranty.docx?order=<id>`, streamed through |
| `/api/admin/faq[/:id]` | `FaqService.*` |
| `POST /api/admin/uploads` | HTTP upload endpoint |

---

## 7. Configuration

| Env key | YAML (`configs/app.yaml`) | Example | Purpose |
| --- | --- | --- | --- |
| `APP__ADMIN__USERNAME` | `app.admin.username` | `admin` | Admin login |
| `APP__ADMIN__PASSWORD` | `app.admin.password` | `change-me` | Admin password (stored as bcrypt hash) |
| `APP__ADMIN__SESSION_SECRET` | `app.admin.sessionSecret` | 32+ random bytes | Token signing |
| `APP__ADMIN__SESSION_TTL` | `app.admin.sessionTtl` | `12h` | Session lifetime |
| `APP__UPLOADS__DIR` | `app.uploads.dir` | `./var/uploads` | Product images |
| `APP__PRICES__LOWEST_PRICE_WINDOW` | `app.prices.lowestPriceWindow` | `720h` | 30-day lowest-price window |

Keys live in `internal/pkg/appconfig`; `internal/fx` passes plain values to
constructors (transports never import appconfig). Add all keys to
`.env.example` and `configs/app.yaml`.

**Deployment**: `docker compose up` starts backend + web; the backend joins
the network of the standalone MongoDB already running on the host
(`MONGO_NETWORK`, service `mongo`) and uses its own `tomlights` database.
No replica set, so no transactions: multi-document writes (product family
sync, order number + insert) are sequential. `docker-compose.local.yml` adds
a local mongo (`make compose-up`, `make mongo-up`). Uploads on a named
volume.
