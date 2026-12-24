/** The tabs of the page in reading order; the first one stands at the address of the page itself. */
export const TABS = ['idea', 'evals', 'fair', 'numbers', 'proof'] as const

export type TabId = (typeof TABS)[number]

export const isTab = (value: string): value is TabId => TABS.some((tab) => tab === value)
