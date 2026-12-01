const ROLE_BADGES = {
  administrator: 'badge-green',
  editor: 'badge-fg',
  viewer: 'badge-gray',
}

const STATE_BADGES = {
  running: 'badge-green',
  restarting: 'badge-fg',
  paused: 'badge-fg',
  exited: 'badge-red',
  dead: 'badge-red',
  created: 'badge-gray',
}

const STACK_STATUS_BADGES = {
  running: 'badge-green',
  stopped: 'badge-gray',
  error: 'badge-red',
}

export function roleBadgeClass(role) {
  return ROLE_BADGES[role] ?? 'badge-gray'
}

export function stateBadgeClass(state) {
  return STATE_BADGES[state?.toLowerCase()] ?? 'badge-gray'
}

export function stackStatusBadgeClass(status) {
  return STACK_STATUS_BADGES[status] ?? 'badge-gray'
}
