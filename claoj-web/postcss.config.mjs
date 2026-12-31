const config = {
  plugins: {
    "@tailwindcss/postcss": {},
    // By full path: Turbopack looks relative names up from its own build folder.
    [`${process.cwd()}/postcss-alpha-fallback.cjs`]: {},
  },
};

export default config;
