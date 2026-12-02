<script setup>
// Anchor links shared by the hero menu, the sticky bar, subpage headers and
// the mobile overlay. A section on this page scrolls in place; on a subpage
// (O sistemu) Katalog and Kako naručiti lead back to the
// landing page.
const { t } = useI18n()
const props = defineProps({
  orientation: { type: String, default: 'horizontal' },
  inverse: { type: Boolean, default: false },
})
const emit = defineEmits(['navigate'])

function go(event, href) {
  if (document.querySelector(href)) scrollToSection(event, href)
  else {
    event.preventDefault()
    navigateTo(`/${href}`)
  }
  emit('navigate')
}

const items = computed(() => [
  { href: '#katalog', label: t('nav.katalog') },
  { href: '#porudzbina', label: t('nav.order') },
  { href: '#kontakt', label: t('nav.kontakt') },
])
</script>

<template>
  <nav :aria-label="t('nav.menu')">
    <ul :class="props.orientation === 'vertical' ? 'flex flex-col gap-3' : 'flex items-center gap-6'">
      <li v-for="item in items" :key="item.href">
        <a
          :href="`/${item.href}`"
          class="inline-block border-b-2 border-transparent pb-0.5 font-medium transition-colors hover:border-butter-400 focus-visible:border-butter-400 focus-visible:outline-none"
          :class="props.inverse ? 'text-white' : 'text-ink'"
          @click="go($event, item.href)"
        >
          {{ item.label }}
        </a>
      </li>
    </ul>
  </nav>
</template>
