export type Route =
  | { name: 'home' }
  | { name: 'settings' }
  | { name: 'login' }
  | { name: 'setup' }
  | { name: 'server'; id: string; page: string }
  | { name: 'notfound' }

export const router = $state<{ path: string }>({ path: window.location.pathname })

export function navigate(to: string, replace = false) {
  if (to === router.path) return
  if (replace) history.replaceState({}, '', to)
  else history.pushState({}, '', to)
  router.path = to
}

export function matchRoute(path: string): Route {
  const clean = path.replace(/\/+$/, '') || '/'
  if (clean === '/') return { name: 'home' }
  if (clean === '/settings') return { name: 'settings' }
  if (clean === '/login') return { name: 'login' }
  if (clean === '/setup') return { name: 'setup' }

  const server = clean.match(/^\/servers\/([^/]+)(?:\/([^/]+))?$/)
  if (server && server[1]) {
    return {
      name: 'server',
      id: decodeURIComponent(server[1]),
      page: server[2] ? decodeURIComponent(server[2]) : 'dashboard',
    }
  }
  return { name: 'notfound' }
}

window.addEventListener('popstate', () => {
  router.path = window.location.pathname
})
