/** @type {import('tailwindcss').Config} */
export default {
  content: ['./src/**/*.{html,js,svelte,ts}'],
  theme: {
    extend: {
      colors: {
        'elkonor-green': '#9ACA3C',
        'elkonor-dark-green': '#002D00',
        'elkonor-lime': '#AAEA39',
        'elkonor-success': '#6BBE57',
        'elkonor-error': '#A92E00',
        'elkonor': '#9ACA3C' // Alias for primary green
      },
      fontFamily: {
        sans: ['Outfit', 'sans-serif']
      }
    }
  },
  plugins: [require('daisyui'), require('@tailwindcss/typography')],
  daisyui: {
    themes: [
      {
        light: {
          'primary': '#0D7AB3', // Ocean Blue (knapper og CTA)
          'primary-content': '#ffffff', // Hvit tekst på blå knapper
          'secondary': '#002D00', // Elkonor dark green
          'secondary-content': '#ffffff', // Hvit tekst på mørk grønn
          'accent': '#AAEA39', // Elkonor lime
          'accent-content': '#002D00', // Mørk grønn tekst på lime
          'neutral': '#3d4451',
          'base-100': '#ffffff',
          'base-200': '#f3f4f6',
          'base-300': '#e5e7eb',
          'info': '#3abff8',
          'success': '#6BBE57', // Elkonor success
          'warning': '#fbbd23',
          'error': '#A92E00' // Elkonor error
        },
        dark: {
          'primary': '#0EA5E9', // Lysere blå for dark mode
          'primary-content': '#ffffff',
          'secondary': '#002D00', // Mørk grønn
          'secondary-content': '#ffffff',
          'accent': '#AAEA39', // Lime
          'accent-content': '#1f2937',
          'neutral': '#2a2e37',
          'base-100': '#1f2937',
          'base-200': '#374151',
          'base-300': '#4b5563',
          'info': '#3abff8',
          'success': '#6BBE57',
          'warning': '#fbbd23',
          'error': '#A92E00'
        }
      }
    ]
  }
};
