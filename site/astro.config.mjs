import { defineConfig, passthroughImageService } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
  site: 'https://averyfreeman.github.io',
  base: process.env.DOCS_BASE ?? '/ansipath',
  image: {
    service: passthroughImageService(),
  },
  integrations: [
    starlight({
      title: 'ansipath',
      description:
        'Colorized $PATH diagnostics, live palette switcher, POSIX pathmunge/varmunge helpers, and shell-init auditor & migrator.',
      customCss: ['./src/styles/custom.css'],
      social: [
        {
          icon: 'github',
          label: 'GitHub',
          href: 'https://github.com/averyfreeman/ansipath',
        },
      ],
      editLink: {
        baseUrl: 'https://github.com/averyfreeman/ansipath/edit/main/site/',
      },
      sidebar: [
        {
          label: 'Commands',
          items: [
            { label: 'Command Reference & Live Demos', slug: 'commands' },
          ],
        },
        {
          label: 'Guides',
          items: [
            { label: 'Installation & Build Variants', slug: 'guides/installation' },
            { label: 'Palettes & Live Switcher', slug: 'guides/palettes' },
          ],
        },
        {
          label: 'Architecture & Reference',
          items: [
            { label: 'Blueprint & Shell Shim ADR', slug: 'architecture/blueprint' },
            { label: 'Go Packages, Shell Helpers & Man Page', slug: 'reference/api-and-helpers' },
          ],
        },
      ],
    }),
  ],
});
