import type { Location, NavigateFunction } from 'react-router-dom'

export type AppNavState = {
  from?: string
  stack?: string[]
}

export function getRoutePath(location: Pick<Location, 'pathname' | 'search'>): string {
  return `${location.pathname}${location.search}`
}

export function getNavState(location: Location): AppNavState {
  const state = (location.state as AppNavState | null) ?? null
  return {
    from: state?.from,
    stack: Array.isArray(state?.stack) ? state.stack.filter(Boolean) : [],
  }
}

export function buildRootNavState(from: string): AppNavState {
  return { from, stack: [] }
}

export function buildNavState(from: string, parentState?: AppNavState): AppNavState {
  const inheritedStack = Array.isArray(parentState?.stack) ? parentState.stack.filter(Boolean) : []
  const nextStack = parentState?.from ? [...inheritedStack, parentState.from] : inheritedStack
  return { from, stack: nextStack }
}

export function forwardWithState(
  navigate: NavigateFunction,
  to: string,
  location: Location,
): void {
  navigate(to, {
    state: buildNavState(getRoutePath(location), getNavState(location)),
  })
}

export function backByState(
  navigate: NavigateFunction,
  navState: AppNavState,
  fallback: string,
): void {
  const stack = Array.isArray(navState.stack) ? navState.stack.filter(Boolean) : []
  const target = navState.from || fallback
  const prevFrom = stack.length > 0 ? stack[stack.length - 1] : undefined
  const prevStack = stack.slice(0, -1)

  navigate(target, {
    replace: true,
    state: prevFrom || prevStack.length > 0 ? { from: prevFrom, stack: prevStack } : undefined,
  })
}
