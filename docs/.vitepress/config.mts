import { defineConfig } from 'vitepress'

// The site is served from https://archivr.tynsoe.org/, so assets live at the root. The
// deploy workflow passes DOCS_BASE from the Pages URL ("/<repo>/" without a custom domain).
const base = process.env.DOCS_BASE ?? '/'
const repo = 'https://github.com/ybizeul/Archivr'

export default defineConfig({
  title: 'Archivr',
  description: 'A self-hosted archive for your scanned paper and PDFs, with OCR, full-text search and plain files on disk.',
  lang: 'en-US',
  base,
  cleanUrls: true,
  lastUpdated: true,
  srcExclude: ['node_modules/**'],
  // Internal links are checked and fail the build. Local example addresses are not links.
  ignoreDeadLinks: [/^https?:\/\/localhost/],

  head: [
    ['link', { rel: 'icon', type: 'image/svg+xml', href: `${base}logo.svg` }],
    ['link', { rel: 'icon', type: 'image/png', sizes: '32x32', href: `${base}favicon-32.png` }],
    ['link', { rel: 'apple-touch-icon', href: `${base}apple-touch-icon.png` }],
    ['meta', { name: 'theme-color', content: '#1f4e79' }],
    ['meta', { property: 'og:title', content: 'Archivr documentation' }],
    ['meta', { property: 'og:description', content: 'A self-hosted archive for your scanned paper and PDFs.' }],
    ['meta', { property: 'og:image', content: `${base}icon-512.png` }],
  ],

  themeConfig: {
    logo: '/logo.svg',
    siteTitle: 'Archivr',

    nav: [
      { text: 'Guide', link: '/guide/introduction', activeMatch: '/guide/' },
      { text: 'Reference', link: '/configuration', activeMatch: '/(configuration|api|data-model|architecture)' },
      { text: 'Development', link: '/development' },
    ],

    sidebar: [
      {
        text: 'Getting started',
        items: [
          { text: 'Introduction', link: '/guide/introduction' },
          { text: 'Installation', link: '/guide/installation' },
          { text: 'First steps', link: '/guide/first-steps' },
        ],
      },
      {
        text: 'Using Archivr',
        items: [
          { text: 'Bringing documents in', link: '/guide/intake' },
          { text: 'Sorting the Inbox', link: '/guide/inbox' },
          { text: 'Folders, types and tags', link: '/guide/organizing' },
          { text: 'Searching', link: '/guide/search' },
          { text: 'Text recognition (OCR)', link: '/guide/ocr' },
          { text: 'Auto-filing', link: '/guide/auto-filing' },
          { text: 'Sharing a document', link: '/guide/sharing' },
          { text: 'Trash and expiry', link: '/guide/trash-and-expiry' },
          { text: 'Importing from Paperless-ngx', link: '/guide/paperless' },
        ],
      },
      {
        text: 'Administration',
        items: [
          { text: 'Users and single sign-on', link: '/guide/users-and-sso' },
          { text: 'Deployment', link: '/guide/deployment' },
          { text: 'Backups and Litestream', link: '/guide/backups' },
          { text: 'MCP server for AI clients', link: '/guide/mcp' },
          { text: 'Troubleshooting', link: '/guide/troubleshooting' },
          { text: 'Known limits', link: '/guide/known-limits' },
        ],
      },
      {
        text: 'Reference',
        items: [
          { text: 'Configuration', link: '/configuration' },
          { text: 'Files on disk', link: '/files-on-disk' },
          { text: 'HTTP API', link: '/api' },
          { text: 'Data model', link: '/data-model' },
          { text: 'Architecture', link: '/architecture' },
        ],
      },
      {
        text: 'Contributing',
        items: [{ text: 'Development guide', link: '/development' }],
      },
    ],

    socialLinks: [{ icon: 'github', link: repo }],

    search: { provider: 'local' },

    editLink: {
      pattern: `${repo}/edit/main/docs/:path`,
      text: 'Edit this page on GitHub',
    },

    outline: { level: [2, 3], label: 'On this page' },

    footer: {
      message: 'Your documents stay in plain files on your own disk.',
      copyright: 'Archivr documentation',
    },
  },
})
