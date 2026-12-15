type NavigateFn = (to: string, options?: { replace?: boolean }) => void

let navigateRef: NavigateFn | null = null

export function setNavigator(fn: NavigateFn | null) {
  navigateRef = fn
}

export function navigateTo(to: string, options?: { replace?: boolean }) {
  if (navigateRef) {
    navigateRef(to, options)
  } else {
    window.location.assign(to)
  }
}