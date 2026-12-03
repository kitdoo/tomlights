<script setup>
// "Kako naručiti": no online checkout — the steps from picking products to
// delivery, and a button to the inquiry form (in the header's drawer). Shown
// under the catalog and at the bottom of every product page.
const { t, tm, rt } = useI18n()
const { openForm } = useInquiry()
const { el, visible } = useRevealOnScroll()
const steps = computed(() => tm('order.steps').map((s) => ({ title: rt(s.title), text: rt(s.text) })))
</script>

<template>
  <section id="porudzbina" class="scroll-mt-14 bg-white py-10 lg:py-14">
    <div ref="el" class="container-site reveal" :class="{ 'is-visible': visible }">
      <h2 class="text-section text-center">{{ t('order.heading') }}</h2>
      <p class="mx-auto mt-4 max-w-2xl text-center text-lg leading-relaxed text-muted">{{ t('order.lead') }}</p>

      <ol class="mx-auto mt-10 grid max-w-5xl gap-x-10 gap-y-8 sm:grid-cols-2 lg:grid-cols-3">
        <li v-for="(step, i) in steps" :key="step.title" class="flex gap-4">
          <span class="flex size-9 shrink-0 items-center justify-center rounded-full bg-ink font-semibold text-white">{{ i + 1 }}</span>
          <div>
            <h3 class="text-lg font-semibold">{{ step.title }}</h3>
            <p class="mt-1 leading-relaxed text-muted">{{ step.text }}</p>
          </div>
        </li>
      </ol>

      <div class="mt-10 text-center">
        <UButton color="neutral" size="xl" icon="i-lucide-mail" @click="openForm()">{{ t('inquiry.openButton') }}</UButton>
      </div>
    </div>
  </section>
</template>
