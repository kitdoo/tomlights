<script setup>
// The inquiry form in a drawer from the right, like a cart: opened by the
// envelope in the header (InquiryButton.vue), "U upit" toasts, "Dodaj u
// upit" on a product page and "Pošaljite upit" under "Kako naručiti".
// Mounted once in app.vue for the public site.
const { t } = useI18n()
const { open } = useInquiry()
</script>

<template>
  <USlideover v-model:open="open" :title="t('inquiry.title')" :ui="{ content: 'sm:max-w-xl' }">
    <template #body>
      <InquiryForm />
    </template>
  </USlideover>
</template>
