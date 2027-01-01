import {themes as prismThemes} from 'prism-react-renderer';
import type {Config} from '@docusaurus/types';
import type * as Preset from '@docusaurus/preset-classic';

const repo = 'https://github.com/mechanical-collective/soundcloud-go';

const config: Config = {
  title: 'soundcloud-go',
  tagline: 'A Go client for the SoundCloud API, shaped like client-go',
  favicon: 'img/logo.svg',

  future: {
    v4: true,
  },

  url: 'https://mechanical-collective.github.io',
  baseUrl: '/soundcloud-go/',
  organizationName: 'mechanical-collective',
  projectName: 'soundcloud-go',
  trailingSlash: false,

  onBrokenLinks: 'throw',
  markdown: {
    hooks: {
      onBrokenMarkdownLinks: 'throw',
    },
  },

  i18n: {
    defaultLocale: 'en',
    locales: ['en'],
  },

  presets: [
    [
      'classic',
      {
        docs: {
          // Docs-only site: the docs are the homepage.
          routeBasePath: '/',
          sidebarPath: './sidebars.ts',
          editUrl: `${repo}/tree/main/website/`,
        },
        blog: false,
        theme: {
          customCss: './src/css/custom.css',
        },
      } satisfies Preset.Options,
    ],
  ],

  themeConfig: {
    colorMode: {
      respectPrefersColorScheme: true,
    },
    navbar: {
      title: 'soundcloud-go',
      logo: {
        alt: 'soundcloud-go',
        src: 'img/logo.svg',
      },
      items: [
        {type: 'docSidebar', sidebarId: 'guide', position: 'left', label: 'Guide'},
        {type: 'docSidebar', sidebarId: 'reference', position: 'left', label: 'Reference'},
        {type: 'docSidebar', sidebarId: 'examples', position: 'left', label: 'Examples'},
        {
          href: 'https://pkg.go.dev/github.com/mechanical-collective/soundcloud-go',
          label: 'pkg.go.dev',
          position: 'right',
        },
        {href: `${repo}/releases`, label: 'Releases', position: 'right'},
        {href: repo, label: 'GitHub', position: 'right'},
      ],
    },
    footer: {
      style: 'dark',
      links: [
        {
          title: 'Docs',
          items: [
            {label: 'Quickstart', to: '/quickstart'},
            {label: 'Reference', to: '/reference/clientset'},
            {label: 'Examples', to: '/examples/upload-a-track'},
          ],
        },
        {
          title: 'Project',
          items: [
            {label: 'GitHub', href: repo},
            {label: 'Changelog', href: `${repo}/blob/main/CHANGELOG.md`},
            {label: 'Versioning', to: '/versioning'},
          ],
        },
        {
          title: 'SoundCloud',
          items: [
            {label: 'API guide', href: 'https://developers.soundcloud.com/docs/api/guide'},
            {label: 'OpenAPI spec', href: 'https://developers.soundcloud.com/docs/api/explorer/api.json'},
          ],
        },
      ],
      copyright: `MIT licensed. Not affiliated with or endorsed by SoundCloud.`,
    },
    prism: {
      theme: prismThemes.github,
      darkTheme: prismThemes.dracula,
      additionalLanguages: ['bash'],
    },
  } satisfies Preset.ThemeConfig,
};

export default config;
