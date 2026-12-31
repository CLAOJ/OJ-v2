import type { NextConfig } from "next";
import createNextIntlPlugin from 'next-intl/plugin';

const withNextIntl = createNextIntlPlugin('./src/i18n/request.ts');

const nextConfig: NextConfig = {
  reactCompiler: false,
  // pdf.js for older browsers: the standard build calls Promise.withResolvers, which
  // Chrome before 119 lacks, and the whole problem page fell over with it.
  turbopack: { resolveAlias: { 'pdfjs-dist': 'pdfjs-dist/legacy/build/pdf.mjs' } },
  async headers() {
    // The Allow page gives an app access with one click: no other site may
    // frame it, and its address must not travel on.
    const headers = [
      { key: 'Content-Security-Policy', value: "frame-ancestors 'none'" },
      { key: 'X-Frame-Options', value: 'DENY' },
      { key: 'Referrer-Policy', value: 'no-referrer' },
    ];
    return [
      { source: '/oauth/authorize', headers },
      { source: '/:locale(en|vi)/oauth/authorize', headers },
    ];
  },
  async redirects() {
    // The plagiarism page used to live at /admin/moss; keep old bookmarks working.
    return [
      { source: '/admin/moss', destination: '/admin/plagiarism', permanent: true },
      { source: '/:locale(en|vi)/admin/moss', destination: '/:locale/admin/plagiarism', permanent: true },
      // Suggested problems and exams share one page.
      { source: '/problems/suggest/:rest*', destination: '/suggest?kind=problem', permanent: false },
      { source: '/:locale(en|vi)/problems/suggest/:rest*', destination: '/:locale/suggest?kind=problem', permanent: false },
    ];
  },
};

export default withNextIntl(nextConfig);
