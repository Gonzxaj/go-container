import { reactive } from 'vue'

const state = reactive({
  open: false,
  title: 'Are you sure?',
  message: '',
  confirmLabel: 'Confirm',
  cancelLabel: 'Cancel',
  danger: true,
  resolve: null,
})

export function useConfirmState() {
  return state
}

export function confirmAction(options) {
  const opts = typeof options === 'string' ? { message: options } : options
  state.title = opts.title ?? 'Are you sure?'
  state.message = opts.message ?? ''
  state.confirmLabel = opts.confirmLabel ?? 'Confirm'
  state.cancelLabel = opts.cancelLabel ?? 'Cancel'
  state.danger = opts.danger ?? true
  state.open = true

  return new Promise((resolve) => {
    state.resolve = resolve
  })
}

export function resolveConfirm(value) {
  state.open = false
  state.resolve?.(value)
  state.resolve = null
}
