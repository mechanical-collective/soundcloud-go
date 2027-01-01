/**
 * Ejected from @docusaurus/theme-classic 3.10.2 (DocItem/Layout).
 *
 * Changed: the desktop table of contents no longer gets its own right-hand
 * column. The headings are published to the sidebar instead (see
 * ../../pageToc.ts and ../../DocSidebarItem/Link), and the content takes the
 * freed width. Narrow screens, which have no sidebar on the page, keep the
 * theme's collapsible "On this page" unchanged.
 */

import React, {type ReactNode, useEffect} from 'react';
import {useDoc} from '@docusaurus/plugin-content-docs/client';
import DocItemPaginator from '@theme/DocItem/Paginator';
import DocVersionBanner from '@theme/DocVersionBanner';
import DocVersionBadge from '@theme/DocVersionBadge';
import DocItemFooter from '@theme/DocItem/Footer';
import DocItemTOCMobile from '@theme/DocItem/TOC/Mobile';
import DocItemContent from '@theme/DocItem/Content';
import DocBreadcrumbs from '@theme/DocBreadcrumbs';
import ContentVisibility from '@theme/ContentVisibility';
import type {Props} from '@theme/DocItem/Layout';

import {publishPageTOC} from '../../pageToc';
import styles from './styles.module.css';

export default function DocItemLayout({children}: Props): ReactNode {
  const {metadata, frontMatter, toc} = useDoc();
  const showTOC = !frontMatter.hide_table_of_contents && toc.length > 0;

  useEffect(() => {
    publishPageTOC(showTOC ? {permalink: metadata.permalink, toc} : null);
    return () => publishPageTOC(null);
  }, [metadata.permalink, toc, showTOC]);

  return (
    <div className="row">
      <div className="col">
        <ContentVisibility metadata={metadata} />
        <DocVersionBanner />
        <div className={styles.docItemContainer}>
          <article>
            <DocBreadcrumbs />
            <DocVersionBadge />
            {/* The theme hides this at desktop widths, where the sidebar has the headings. */}
            {showTOC && <DocItemTOCMobile />}
            <DocItemContent>{children}</DocItemContent>
            <DocItemFooter />
          </article>
          <DocItemPaginator />
        </div>
      </div>
    </div>
  );
}
