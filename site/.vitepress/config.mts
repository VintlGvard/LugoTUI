import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vitepress'

const here = path.dirname(fileURLToPath(import.meta.url))
const repoRoot = path.resolve(here, '../..')
const siteUrl = 'https://vintlgvard.github.io/LugoTUI'

const pageDescriptions: Record<string, string> = {
  'index.md': 'Build terminal UIs in Go and Lua. Try live layout changes in Orbit, explore Harbor Log and test keyboard interactions with Pilot.',
  'quickstart.md': 'Get started with LugoTUI v0.5.0 using the standalone CLI, Pure Go View Builder DSL, or hot-reloadable Lua views.',
  'pure-go.md': 'Build declarative and reactive terminal UIs in Pure Go with LugoTUI View DSL, WithViewFunc, Memo, Canvas, and tuitest.Pilot.',
  'ai-agents.md': 'Connect AI coding agents to LugoTUI via local JSON Lines IPC (--socket), F12 DevTools, Linux bubblewrap sandbox, and Agent Skills.',
  'api-reference.md': 'GoDoc packages, generated component schema catalog, JSON Schema, LuaLS annotations, and IPC v1 contract for LugoTUI v0.5.0.',
  'changelog.md': 'LugoTUI release history following Keep a Changelog and Semantic Versioning.',
  'contributing.md': 'Development setup, test commands, schema regeneration, and contribution guidelines for LugoTUI.',
  'docs/install.md': 'Install the LugoTUI CLI from verified 6-platform release archives or build from Go 1.24+ source.',
  'docs/lua-apps.md': 'Author multi-file Lua apps with WithLuaRoot, WithLuaFS, file-backed hot reload, watch callbacks, reactive render(state), and LuaLS.',
  'docs/hybrid-slots.md': 'Mount native Go widgets and Canvas surfaces inside Lua layouts using WithSlot and ui.slot in one unified runtime tree.',
  'docs/go-lua-parity.md': 'Capability matrix and language boundaries across Pure Go and Lua 5.1 in LugoTUI.',
  'docs/widgets.md': 'Complete guide to LugoTUI containers, Flexbox, Grid, overlays, modals, editors, atomic spans, collections, and rich views.',
  'docs/widget-gallery.md': 'Real terminal screenshots of Harbor Log, Offline AI Chat, Reactive Slots, Collections, Flex Layout, and F12 DevTools.',
  'docs/benchmarks.md': 'Audited LugoTUI v0.5.0 latency, memory allocations, idle PTY RSS, and stripped binary size measurements.',
  'docs/architecture.md': 'LugoTUI package architecture, transactional commit pipeline, focus restoration, and tuitest.Pilot determinism.',
  'docs/comparison.md': 'Objective architectural comparison of LugoTUI v0.5.0 vs Bubble Tea v2, OpenTUI, and tview.',
  'docs/dev-tools.md': 'Inspect committed node trees, bounds, frame timings, and event categories using LugoTUI opt-in F12 DevTools.',
  'docs/socket-protocol.md': 'Local JSON Lines IPC v1 wire protocol for semantic snapshots, transactional apply packets, actions, and metrics.',
  'docs/sandbox.md': 'Run untrusted single-file Lua scripts inside the LugoTUI Linux bubblewrap process sandbox.',
  'docs/terminal.md': 'Terminal capability detection, keyboard fallback chords, OSC 52 clipboard behavior, and ConPTY notes.',
  'docs/component-schema.md': 'Canonical LugoTUI component catalog generated from internal/core metadata.',
  'docs/migrate-0.5.0.md': 'Migrate retained Go and Lua applications from v0.4.1 to LugoTUI v0.5.0 and adopt reactive views.',
  'examples/README.md': 'Runnable LugoTUI examples for Pure Go, hybrid Go/Lua slots, reactive scenes, offline AI chat, and background workers.',
  'examples/reference/README.md': 'Harbor Log reference application demonstrating Pure Go and hybrid Lua frames, Markdown streaming, diffs, dialogs, and ExecContext.',
  'examples/ai_chat/README.md': 'Minimal offline AI chat example using WithViewFunc, MarkdownStream, RichView, fenced code highlighting, and SubmitOnEnter.',
  'examples/worker/README.md': 'Dispatch background Go workers from Lua actions with cancellation and error handling.',
  'skills/lugotui/SKILL.md': 'Official LugoTUI coding-agent skill covering Pure Go, Lua, hybrid slots, reactive rendering, tuitest.Pilot, DevTools, and IPC.',
}

function toGitHubRepoUrl(relFromRoot: string): string {
  const clean = relFromRoot.replace(/^\//, '')
  const full = path.resolve(repoRoot, clean)
  if (fs.existsSync(full) && fs.statSync(full).isDirectory()) {
    return `https://github.com/VintlGvard/LugoTUI/tree/main/${clean}`
  }
  return `https://github.com/VintlGvard/LugoTUI/blob/main/${clean}`
}

function rewriteRepoLinksPlugin(md: { core: { ruler: { after: (name: string, ruleName: string, fn: (state: any) => void) => void } } }) {
  md.core.ruler.after('inline', 'lugotui-repo-links', (state) => {
    const filePath: string = state.env?.realPath || state.env?.path || ''
    const fileDir = filePath ? path.dirname(path.relative(repoRoot, filePath)) : '.'
    for (const token of state.tokens) {
      if (token.type !== 'inline' || !token.children) continue
      for (const child of token.children) {
        if (child.type !== 'link_open') continue
        const href = child.attrGet('href')
        if (!href || href.startsWith('http://') || href.startsWith('https://') || href.startsWith('mailto:')) {
          continue
        }
        const [rawPath, fragment] = href.split('#')
        const hash = fragment?.replace(/[_-]+/g, '-').replace(/^(\d)/, '_$1')
        if (hash && (rawPath === '' || rawPath.endsWith('.md'))) {
          child.attrSet('href', `${rawPath}#${hash}`)
        }
        if (!rawPath || rawPath.startsWith('/')) continue
        const resolved = path.posix.normalize(path.posix.join(fileDir.split(path.sep).join('/'), rawPath))
        const targetFs = path.resolve(repoRoot, resolved)
        const isMarkdown = rawPath.endsWith('.md')
        if (isMarkdown) {
          if (resolved === 'README.md') {
            child.attrSet('href', `${siteUrl}/quickstart.html${hash ? '#' + hash : ''}`)
          } else if (resolved === 'CHANGELOG.md') {
            child.attrSet('href', `${siteUrl}/changelog.html${hash ? '#' + hash : ''}`)
          } else if (resolved === 'CONTRIBUTING.md') {
            child.attrSet('href', `${siteUrl}/contributing.html${hash ? '#' + hash : ''}`)
          }
          continue
        }
        if (fs.existsSync(targetFs)) {
          child.attrSet('href', toGitHubRepoUrl(resolved) + (hash ? '#' + hash : ''))
        } else if (fileDir === 'site') {
          const rootCandidate = rawPath.replace(/^\.\.?\//, '')
          if (fs.existsSync(path.resolve(repoRoot, rootCandidate))) {
            child.attrSet('href', toGitHubRepoUrl(rootCandidate) + (hash ? '#' + hash : ''))
          }
        }
      }
    }
  })
}

export default defineConfig({
  lang: 'en-US',
  title: 'LugoTUI',
  description: pageDescriptions['index.md'],
  base: '/LugoTUI/',
  srcDir: '..',
  cleanUrls: false,
  lastUpdated: true,

  srcExclude: [
    'README.md',
    'README.ru.md',
    'README.zh-CN.md',
    'CHANGELOG.md',
    'CONTRIBUTING.md',
    'packaging/**',
    'internal/**',
    'tui/**',
    'tuitest/**',
    'cmd/**',
    'site/node_modules/**',
    'site/.vitepress/**',
    'site/public/**',
    'site/package*.json',
  ],

  rewrites: {
    'site/index.md': 'index.md',
    'site/quickstart.md': 'quickstart.md',
    'site/pure-go.md': 'pure-go.md',
    'site/ai-agents.md': 'ai-agents.md',
    'site/api-reference.md': 'api-reference.md',
    'site/changelog.md': 'changelog.md',
    'site/contributing.md': 'contributing.md',
  },

  vite: {
    publicDir: path.resolve(here, '../public'),
    resolve: {
      alias: {
        'vue/server-renderer': path.resolve(here, '../node_modules/vue/server-renderer'),
        'vue': path.resolve(here, '../node_modules/vue'),
      },
    },
  },

  markdown: {
    config: (md) => {
      const defaultCodeInline = md.renderer.rules.code_inline
      md.renderer.rules.code_inline = (tokens, idx, options, env, self) => {
        const rendered = defaultCodeInline
          ? defaultCodeInline(tokens, idx, options, env, self)
          : `<code>${md.utils.escapeHtml(tokens[idx].content)}</code>`
        return rendered.replace(/^<code\b/, '<code v-pre')
      }
      md.use(rewriteRepoLinksPlugin)
    },
  },

  sitemap: {
    hostname: `${siteUrl}/`,
  },

  head: [
    ['link', { rel: 'icon', type: 'image/svg+xml', href: '/LugoTUI/favicon.svg' }],
    ['link', { rel: 'preload', as: 'font', href: '/LugoTUI/spline.woff2', type: 'font/woff2', crossorigin: '' }],
    ['meta', { name: 'theme-color', content: '#ffbf40', media: '(prefers-color-scheme: light)' }],
    ['meta', { name: 'theme-color', content: '#232420', media: '(prefers-color-scheme: dark)' }],
  ],

  transformPageData(pageData) {
    const rel = pageData.relativePath
    const isHome = rel === 'index.md'
    const pageTitle = isHome
      ? 'LugoTUI | Declarative TUI Framework for Go and Lua'
      : `${pageData.title} | LugoTUI`
    const desc = pageData.frontmatter.description || pageDescriptions[rel] || pageDescriptions['index.md']
    const urlPath = rel === 'index.md' ? '' : rel.replace(/\.md$/, '.html')
    const canonical = `${siteUrl}/${urlPath}`
    const ogImage = `${siteUrl}/social-preview.png`

    pageData.description = desc
    pageData.frontmatter.head ??= []
    pageData.frontmatter.head.push(
      ['link', { rel: 'canonical', href: canonical }],
      ['meta', { property: 'og:type', content: isHome ? 'website' : 'article' }],
      ['meta', { property: 'og:site_name', content: 'LugoTUI' }],
      ['meta', { property: 'og:title', content: pageTitle }],
      ['meta', { property: 'og:description', content: desc }],
      ['meta', { property: 'og:url', content: canonical }],
      ['meta', { property: 'og:image', content: ogImage }],
      ['meta', { property: 'og:image:width', content: '1280' }],
      ['meta', { property: 'og:image:height', content: '640' }],
      ['meta', { property: 'og:image:type', content: 'image/png' }],
      ['meta', { property: 'og:image:alt', content: 'LugoTUI: Lua layout code beside Saturn drawn in a terminal' }],
      ['meta', { name: 'twitter:card', content: 'summary_large_image' }],
      ['meta', { name: 'twitter:title', content: pageTitle }],
      ['meta', { name: 'twitter:description', content: desc }],
      ['meta', { name: 'twitter:image', content: ogImage }],
    )

    if (isHome) {
      const jsonLd = {
        '@context': 'https://schema.org',
        '@type': 'SoftwareApplication',
        name: 'LugoTUI',
        description: pageDescriptions['index.md'],
        applicationCategory: 'DeveloperApplication',
        operatingSystem: 'Linux, macOS, Windows',
        softwareVersion: '0.5.0',
        programmingLanguage: ['Go', 'Lua'],
        license: 'https://opensource.org/license/mpl-2-0',
        url: `${siteUrl}/`,
        codeRepository: 'https://github.com/VintlGvard/LugoTUI',
        screenshot: ogImage,
        offers: {
          '@type': 'Offer',
          price: '0',
          priceCurrency: 'USD',
        },
      }
      pageData.frontmatter.head.push([
        'script',
        { type: 'application/ld+json' },
        JSON.stringify(jsonLd),
      ])
    }
  },

  buildEnd(siteConfig) {
    const srcPreview = path.join(repoRoot, 'docs/assets/social-preview.png')
    const destPreview = path.join(siteConfig.outDir, 'social-preview.png')
    if (fs.existsSync(srcPreview)) {
      fs.copyFileSync(srcPreview, destPreview)
    }
  },

  themeConfig: {
    siteTitle: 'LugoTUI',
    search: { provider: 'local' },
    editLink: {
      pattern: 'https://github.com/VintlGvard/LugoTUI/edit/main/:path',
      text: 'Edit this page on GitHub',
    },
    socialLinks: [
      { icon: 'github', link: 'https://github.com/VintlGvard/LugoTUI' },
    ],
    footer: {
      message: 'Released under the MPL-2.0 License.',
      copyright: 'LugoTUI v0.5.0 | Go 1.24+ and Embedded Lua 5.1',
    },
    nav: [
      { text: 'Quickstart', link: '/quickstart' },
      { text: 'Widgets', link: '/docs/widget-gallery' },
      { text: 'Examples', link: '/examples/README' },
      { text: 'Compare', link: '/docs/comparison' },
      { text: 'Agents', link: '/ai-agents' },
      { text: 'API', link: '/api-reference' },
    ],
    sidebar: [
      {
        text: 'Getting Started',
        items: [
          { text: 'Quickstart', link: '/quickstart' },
          { text: 'CLI Installation', link: '/docs/install' },
          { text: 'Migration (v0.4.1 → v0.5.0)', link: '/docs/migrate-0.5.0' },
        ],
      },
      {
        text: 'Authoring Modes',
        items: [
          { text: 'Pure Go', link: '/pure-go' },
          { text: 'Lua Applications', link: '/docs/lua-apps' },
          { text: 'Hybrid Go/Lua Slots', link: '/docs/hybrid-slots' },
          { text: 'Go & Lua Parity', link: '/docs/go-lua-parity' },
        ],
      },
      {
        text: 'UI & Examples',
        items: [
          { text: 'Widget Gallery', link: '/docs/widget-gallery' },
          { text: 'Widgets & DSL Contract', link: '/docs/widgets' },
          { text: 'Examples Overview', link: '/examples/README' },
          { text: 'Harbor Log (Reference)', link: '/examples/reference/README' },
          { text: 'Offline AI Chat', link: '/examples/ai_chat/README' },
          { text: 'Worker Dispatch', link: '/examples/worker/README' },
        ],
      },
      {
        text: 'Architecture & Benchmarks',
        items: [
          { text: 'Architecture & Limits', link: '/docs/architecture' },
          { text: 'Performance & Benchmarks', link: '/docs/benchmarks' },
          { text: 'Framework Comparison', link: '/docs/comparison' },
          { text: 'Terminal Fallbacks', link: '/docs/terminal' },
        ],
      },
      {
        text: 'AI Agent Integration',
        items: [
          { text: 'Overview & Agent Skill', link: '/ai-agents' },
          { text: 'Agent IPC Socket Protocol', link: '/docs/socket-protocol' },
          { text: 'DevTools & Diagnostics', link: '/docs/dev-tools' },
          { text: 'Linux Process Sandbox', link: '/docs/sandbox' },
          { text: 'SKILL.md Specification', link: '/skills/lugotui/SKILL' },
        ],
      },
      {
        text: 'Reference & Project',
        items: [
          { text: 'API Reference', link: '/api-reference' },
          { text: 'Component Schema Catalog', link: '/docs/component-schema' },
          { text: 'Changelog', link: '/changelog' },
          { text: 'Contributing', link: '/contributing' },
        ],
      },
    ],
  },
})
