/**
 * Design tokens (TECHNICAL_SPECIFICATION.md §2). Tailwind v4 reads its theme
 * from CSS, so the colors are mirrored in assets/css/main.css (@theme) —
 * keep both in sync.
 */
export const tokens = {
  color: {
    surface: {
      base: '#FFFFFF',
      subtle: '#EEEEEB',
      dark: '#2B2B2B',
    },
    text: {
      primary: '#2B2B2B',
      secondary: '#6B6B6B',
      inverse: '#FFFFFF',
    },
    accent: {
      butter: '#F6E7A1',
      butterDark: '#E8D27A',
    },
    border: '#E5E5E5',
  },
  typography: {
    fontFamily: 'Inter',
    hero: { fontSize: { base: '2.5rem', lg: '4rem', xl: '5rem' }, fontWeight: '700', lineHeight: '1.05' },
    section: { fontSize: { base: '2rem', lg: '2.5rem' }, fontWeight: '600' },
  },
  radius: { sm: '4px', md: '8px', lg: '12px' },
  spacing: { unit: '4px' },
  container: { maxWidth: '1280px', maxWidth2xl: '1800px', paddingMobile: '16px', paddingDesktop: '32px' },
}
