import { tokens } from '~/design/tokens.js'

export default defineAppConfig({
  ui: {
    colors: {
      primary: 'butter',
      neutral: 'neutral',
    },
    tabs: {
      compoundVariants: [{ color: 'primary', variant: 'pill', class: { trigger: 'data-[state=active]:text-ink' } }],
    },
    badge: {
      compoundVariants: [{ color: 'primary', variant: 'solid', class: 'text-ink' }],
    },
    button: {
      // Primary = butter fill + dark text; the default solid style puts
      // white text on the primary color, unreadable on butter.
      compoundVariants: [
        { color: 'primary', variant: 'solid', class: 'text-ink bg-butter-300 hover:bg-butter-400 active:bg-butter-400 disabled:bg-butter-300 aria-disabled:bg-butter-300 focus-visible:outline-butter-500' },
        // Neutral solid = the site's dark button (ink fill, white text); the
        // default inverted background renders unfilled with these tokens.
        { color: 'neutral', variant: 'solid', class: 'bg-ink text-white hover:bg-ink/85 active:bg-ink/85 disabled:bg-ink aria-disabled:bg-ink focus-visible:outline-ink' },
        { color: 'neutral', variant: 'outline', class: 'ring-ink text-ink hover:bg-ink/5' },
      ],
    },
  },
  brand: tokens,
})
