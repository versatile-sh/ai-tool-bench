/** Theme choice before the first paint, as the Mitoshi site does it (mitoshi docs/site/src/theme.ts). */
const chosen = 'theme'

/** Runs before the first paint: the root is light, whatever the system says, unless the reader chose dark. */
export const themeScript = `(() => {
  const follow = () => {
    let theme;
    try {
      theme = localStorage.getItem('${chosen}');
    } catch {}
    document.documentElement.classList.toggle('dark', theme === 'dark');
  };
  follow();
  addEventListener('storage', follow);
})();`

const turn = () => {
  const dark = document.documentElement.classList.toggle('dark')
  try {
    localStorage.setItem(chosen, dark ? 'dark' : 'light')
  } catch {}
}

/** Turns the page to its other theme, fading where the browser can, and keeps the choice where it lets a page keep something. */
export function switchTheme() {
  if ('startViewTransition' in document && !matchMedia('(prefers-reduced-motion: reduce)').matches)
    document.startViewTransition(turn)
  else turn()
}
