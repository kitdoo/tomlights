<script setup>
const { t } = useI18n()
const open = ref(false)
const links = computed(() => [
  { to: '/admin/products', label: t('admin.nav.products'), icon: 'i-lucide-package' },
  { to: '/admin/orders', label: t('admin.nav.orders'), icon: 'i-lucide-receipt' },
  { to: '/admin/faq', label: t('admin.nav.faq'), icon: 'i-lucide-circle-help' },
])

async function logout() {
  await $fetch('/api/admin/logout', { method: 'POST' }).catch(() => {})
  await navigateTo('/admin/login')
}
</script>

<template>
  <div class="min-h-screen bg-subtle">
    <header class="sticky top-0 z-40 border-b border-line bg-ink text-white">
      <div class="mx-auto flex h-14 max-w-7xl items-center justify-between gap-4 px-4 lg:px-8">
        <NuxtLink to="/admin/products" class="font-bold tracking-wide">TOM <span class="font-light">lights</span> <span class="ml-1 text-xs font-normal text-white/60">admin</span></NuxtLink>
        <nav class="hidden items-center gap-1 sm:flex">
          <NuxtLink
            v-for="l in links"
            :key="l.to"
            :to="l.to"
            class="flex items-center gap-2 rounded-md px-3 py-2 text-sm hover:bg-white/10"
            active-class="bg-white/10 text-butter-300"
          >
            <UIcon :name="l.icon" class="size-4" />{{ l.label }}
          </NuxtLink>
        </nav>
        <div class="hidden items-center gap-2 sm:flex">
          <UButton to="/" target="_blank" variant="ghost" color="neutral" size="sm" class="text-white hover:bg-white/10" icon="i-lucide-external-link">
            {{ t('admin.nav.site') }}
          </UButton>
          <UButton variant="ghost" color="neutral" size="sm" class="text-white hover:bg-white/10" icon="i-lucide-log-out" @click="logout">
            {{ t('admin.nav.logout') }}
          </UButton>
        </div>
        <button type="button" class="p-2 sm:hidden" :aria-label="t('nav.menu')" @click="open = !open">
          <UIcon :name="open ? 'i-lucide-x' : 'i-lucide-menu'" class="size-6" />
        </button>
      </div>
      <nav v-if="open" class="flex flex-col gap-1 border-t border-white/10 px-4 py-3 sm:hidden">
        <NuxtLink v-for="l in links" :key="l.to" :to="l.to" class="rounded-md px-3 py-2 hover:bg-white/10" @click="open = false">
          {{ l.label }}
        </NuxtLink>
        <button type="button" class="rounded-md px-3 py-2 text-left hover:bg-white/10" @click="logout">{{ t('admin.nav.logout') }}</button>
      </nav>
    </header>
    <main class="mx-auto max-w-7xl px-4 py-4 lg:px-8 lg:py-5">
      <slot />
    </main>
  </div>
</template>
