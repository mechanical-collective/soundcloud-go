/**
 * Ejected from @docusaurus/theme-classic 3.10.2 (DocSidebarItem/Link).
 *
 * Changed: the active page's link carries that page's headings nested under
 * it, replacing the theme's right-hand table of contents. It reuses the
 * theme's TOCItems, so the heading being read is still highlighted on scroll.
 */

import React, {type ReactNode} from 'react';
import clsx from 'clsx';
import {ThemeClassNames, useWindowSize} from '@docusaurus/theme-common';
import {isActiveSidebarItem} from '@docusaurus/plugin-content-docs/client';
import Link from '@docusaurus/Link';
import isInternalUrl from '@docusaurus/isInternalUrl';
import IconExternalLink from '@theme/Icon/ExternalLink';
import TOCItems from '@theme/TOCItems';
import type {Props} from '@theme/DocSidebarItem/Link';

import {usePageTOC} from '../../pageToc';
import styles from './styles.module.css';

function LinkLabel({label}: {label: string}) {
  return <span className={styles.linkLabel}>{label}</span>;
}

function PageHeadings({href}: {href: string}) {
  const page = usePageTOC();
  // Only on the desktop sidebar: the mobile drawer closes on navigation, so a
  // heading list there would be tapped once and vanish, and small screens
  // already have the theme's collapsible "On this page".
  const windowSize = useWindowSize();
  // The permalink check stops the previous page's headings flashing under the
  // new link during a client-side navigation.
  if (windowSize !== 'desktop' || !page || page.permalink !== href) {
    return null;
  }
  return (
    <nav aria-label="On this page">
      <TOCItems
        toc={page.toc}
        className={clsx('table-of-contents', styles.pageHeadings)}
        linkClassName={styles.pageHeadingLink}
        linkActiveClassName={styles.pageHeadingLinkActive}
      />
    </nav>
  );
}

export default function DocSidebarItemLink({
  item,
  onItemClick,
  activePath,
  level,
  index,
  ...props
}: Props): ReactNode {
  const {href, label, className, autoAddBaseUrl} = item;
  const isActive = isActiveSidebarItem(item, activePath);
  const isInternalLink = isInternalUrl(href);
  return (
    <li
      className={clsx(
        ThemeClassNames.docs.docSidebarItemLink,
        ThemeClassNames.docs.docSidebarItemLinkLevel(level),
        'menu__list-item',
        className,
      )}
      key={label}>
      <Link
        className={clsx(
          'menu__link',
          !isInternalLink && styles.menuExternalLink,
          {
            'menu__link--active': isActive,
          },
        )}
        autoAddBaseUrl={autoAddBaseUrl}
        aria-current={isActive ? 'page' : undefined}
        to={href}
        {...(isInternalLink && {
          onClick: onItemClick ? () => onItemClick(item) : undefined,
        })}
        {...props}>
        <LinkLabel label={label} />
        {!isInternalLink && <IconExternalLink />}
      </Link>
      {isActive && isInternalLink && <PageHeadings href={href} />}
    </li>
  );
}
