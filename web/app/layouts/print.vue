<script setup>
// Printed documents (/print/*): A4 pages, saved as PDF by
// scripts/print-pdf.mjs. On screen the page shows the document at A4 width.
useHead({
  meta: [{ name: 'robots', content: 'noindex, nofollow' }],
  bodyAttrs: { class: 'print-body' },
})
</script>

<template>
  <div class="print-doc">
    <slot />
  </div>
</template>

<style>
/*
 * A4 with 14 mm side margins; "bleed" pages (cover, back cover) have none.
 * Page numbers use @page margin boxes (Chrome 131+).
 */
@page {
  size: A4;
  margin: 16mm 14mm 18mm;
  @bottom-left {
    content: "TOM lights";
    font: 600 7.5pt Inter, sans-serif;
    color: #6b6b6b;
  }
  @bottom-right {
    content: counter(page);
    font: 7.5pt Inter, sans-serif;
    color: #6b6b6b;
  }
}
@page bleed {
  margin: 0;
  @bottom-left { content: none; }
  @bottom-right { content: none; }
}

html:has(.print-body), .print-body {
  -webkit-print-color-adjust: exact;
  print-color-adjust: exact;
  background: #ffffff;
  scroll-behavior: auto;
}
.print-body {
  font-size: 9.5pt;
  line-height: 1.45;
}

/* Screen preview: a grey desk with the document at A4 content width. */
@media screen {
  .print-body { background: #eeeeeb; }
  .print-doc {
    width: 210mm;
    margin: 0 auto;
    padding: 16mm 14mm;
    background: #ffffff;
  }
  .print-doc .bleed { margin-inline: -14mm; }
  .print-doc > * > .bleed:first-child { margin-top: -16mm; }
  .print-doc > * > .bleed:last-child { margin-bottom: -16mm; }
}

.bleed {
  page: bleed;
  width: 210mm;
  height: 297mm;
  overflow: hidden;
  position: relative;
}
.sheet { break-before: page; }
.keep { break-inside: avoid; }
.keep-next { break-after: avoid; }

/* In the components layer so Tailwind utilities (text-[..]) can override. */
@layer components {
  .print-h1 { font-size: 34pt; font-weight: 700; line-height: 1.05; letter-spacing: -0.01em; }
  .print-h2 { font-size: 20pt; font-weight: 600; line-height: 1.15; }
  .print-h3 { font-size: 12pt; font-weight: 600; line-height: 1.25; }
  .print-eyebrow { font-size: 8pt; font-weight: 600; letter-spacing: 0.08em; text-transform: uppercase; color: #6b6b6b; }
  .print-wordmark { font-weight: 700; letter-spacing: -0.02em; }
}
</style>
