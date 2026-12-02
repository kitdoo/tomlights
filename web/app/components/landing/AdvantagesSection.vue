<script setup>
const { t } = useI18n()
const { el, visible } = useRevealOnScroll()
const items = ['smart', 'custom', 'safe']
</script>

<template>
  <section class="relative bg-ink py-8 text-white lg:py-10">
    <div ref="el" class="container-site reveal" :class="{ 'is-visible': visible }">
      <div class="grid divide-y divide-white/10 md:grid-cols-3 md:divide-x md:divide-y-0">
        <article
          v-for="item in items"
          :key="item"
          class="py-6 first:pt-0 last:pb-0 md:px-8 md:py-0 md:first:pl-0 md:last:pr-0"
        >
          <h3 class="text-4xl font-bold tracking-tight lg:text-5xl">{{ t(`advantages.items.${item}.fact`) }}</h3>
          <p class="mt-3 max-w-xs leading-relaxed text-white/60">{{ t(`advantages.items.${item}.text`) }}</p>
        </article>
      </div>
    </div>
    <!-- Soft fade into the next section instead of a hard edge (eased, see .fade). -->
    <div aria-hidden="true" class="fade pointer-events-none absolute inset-x-0 top-full z-10 h-25" />
  </section>
</template>

<style scoped>
/* Eased ink→transparent: an ease-in-out curve starts flat, so the join with
   the solid block has no visible line (a linear fade leaves one). */
.fade {
  background: linear-gradient(
    to bottom,
    rgb(43 43 43 / 1) 0%,
    rgb(43 43 43 / 0.987) 8.1%,
    rgb(43 43 43 / 0.951) 15.5%,
    rgb(43 43 43 / 0.896) 22.5%,
    rgb(43 43 43 / 0.825) 29%,
    rgb(43 43 43 / 0.741) 35.3%,
    rgb(43 43 43 / 0.648) 41.2%,
    rgb(43 43 43 / 0.55) 47.1%,
    rgb(43 43 43 / 0.45) 52.9%,
    rgb(43 43 43 / 0.352) 58.8%,
    rgb(43 43 43 / 0.259) 64.7%,
    rgb(43 43 43 / 0.175) 71%,
    rgb(43 43 43 / 0.104) 77.5%,
    rgb(43 43 43 / 0.049) 84.5%,
    rgb(43 43 43 / 0.013) 91.9%,
    rgb(43 43 43 / 0) 100%
  );
}
</style>
