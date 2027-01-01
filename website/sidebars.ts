import type {SidebarsConfig} from '@docusaurus/plugin-content-docs';

const sidebars: SidebarsConfig = {
  guide: [
    'intro',
    'quickstart',
    'authentication',
    'versioning',
  ],
  reference: [
    'reference/clientset',
    {
      type: 'category',
      label: 'Resources',
      collapsed: false,
      items: [
        'reference/tracks',
        'reference/playlists-and-albums',
        'reference/users',
        'reference/me',
        'reference/comments',
        'reference/likes-and-reposts',
        'reference/resolver',
      ],
    },
    'reference/types',
    'reference/errors',
    'reference/auth',
    'reference/rest-client',
    'reference/fake-clientset',
  ],
  examples: [
    'examples/upload-a-track',
    'examples/build-an-album',
    'examples/search-tracks',
    'examples/partial-updates',
    'examples/resolve-a-url',
    'examples/keep-a-token-fresh',
    'examples/test-with-the-fake',
  ],
};

export default sidebars;
