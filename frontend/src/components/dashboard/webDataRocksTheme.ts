import lightThemeUrl from '@webdatarocks/webdatarocks/webdatarocks.min.css?url';
import darkThemeUrl from '@webdatarocks/webdatarocks/theme/dark/webdatarocks.min.css?url';

const LINK_ID = 'webdatarocks-theme';

/** Troca o stylesheet oficial do WebDataRocks (default ↔ dark). */
export function syncWebDataRocksTheme(mode: 'light' | 'dark'): void {
  if (typeof document === 'undefined') {
    return;
  }

  const href = mode === 'dark' ? darkThemeUrl : lightThemeUrl;
  let link = document.getElementById(LINK_ID) as HTMLLinkElement | null;
  if (!link) {
    link = document.createElement('link');
    link.id = LINK_ID;
    link.rel = 'stylesheet';
    document.head.appendChild(link);
  }
  if (link.getAttribute('href') !== href) {
    link.setAttribute('href', href);
  }
}
