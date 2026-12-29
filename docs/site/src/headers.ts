import { createHash } from 'node:crypto'

/** Security headers and the page policy, as the Mitoshi and vxc sites send them (mitoshi docs/site/src/headers.ts). */
export const securityHeaders: Record<string, string> = {
  'strict-transport-security': 'max-age=31536000; includeSubDomains',
  'x-content-type-options': 'nosniff',
  'x-frame-options': 'DENY',
  'referrer-policy': 'strict-origin-when-cross-origin',
  'permissions-policy':
    'accelerometer=(), camera=(), geolocation=(), gyroscope=(), microphone=(), payment=(), usb=()',
  'cross-origin-opener-policy': 'same-origin',
}

export const immutableCache = 'public, max-age=31536000, immutable'
export const revalidateCache = 'public, max-age=0, must-revalidate'

/** For Cloudflare alone: it keeps a page until the next deploy empties the cache of the site. Browsers never see it. */
export const EDGE_CACHE = 'cloudflare-cdn-cache-control'
export const edgeForever = 'public, max-age=31536000'

const inlineScript = /<script(?![^>]*\ssrc=)(?![^>]*type="application\/ld\+json")[^>]*>([\s\S]*?)<\/script>/g

/** The Content-Security-Policy of one rendered page: the site's own files only, plus the hashes of its inline scripts. */
export function csp(html: string): string {
  const hashes = [
    ...new Set(
      [...html.matchAll(inlineScript)].map(
        (match) =>
          `'sha256-${createHash('sha256')
            .update(match[1] ?? '')
            .digest('base64')}'`,
      ),
    ),
  ]
  return [
    "default-src 'self'",
    `script-src 'self' ${hashes.join(' ')}`.trim(),
    "style-src 'self'",
    "style-src-attr 'unsafe-inline'",
    "img-src 'self' data:",
    "font-src 'self'",
    "connect-src 'self'",
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ].join('; ')
}
