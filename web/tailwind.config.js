/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    "./index.html",
    "./src/**/*.{vue,js,ts,jsx,tsx}",
  ],
  important: true,
  theme: {
    extend: {
      backgroundColor: {
        "main": "#fff", // F5F5F5
      }
    },
  },
  plugins: [],
  corePlugins: {
    preflight: false
  }
}

