<script setup>
import { Dialog, DialogPanel, DialogTitle, TransitionChild, TransitionRoot } from '@headlessui/vue'

import { resolveConfirm, useConfirmState } from '../composables/useConfirm'
import AppIcon from './AppIcon.vue'

const state = useConfirmState()
</script>

<template>
  <TransitionRoot appear :show="state.open" as="template">
    <Dialog @close="resolveConfirm(false)">
      <TransitionChild
        as="template"
        enter-active-class="fade-enter-active"
        enter-from-class="fade-enter-from"
        leave-active-class="fade-leave-active"
        leave-to-class="fade-leave-to"
      >
        <div class="dialog-overlay" />
      </TransitionChild>

      <div class="dialog-wrap">
        <TransitionChild
          as="template"
          enter-active-class="pop-enter-active"
          enter-from-class="pop-enter-from"
          leave-active-class="pop-leave-active"
          leave-to-class="pop-leave-to"
        >
          <DialogPanel class="dialog-panel">
            <div class="dialog-icon" :class="{ neutral: !state.danger }">
              <AppIcon name="alert-triangle" :size="20" />
            </div>
            <DialogTitle as="h2">{{ state.title }}</DialogTitle>
            <p class="dialog-body">{{ state.message }}</p>
            <div class="dialog-actions">
              <button type="button" class="btn btn-secondary" @click="resolveConfirm(false)">
                {{ state.cancelLabel }}
              </button>
              <button
                type="button"
                :class="state.danger ? 'btn btn-danger' : 'btn btn-primary'"
                @click="resolveConfirm(true)"
              >
                {{ state.confirmLabel }}
              </button>
            </div>
          </DialogPanel>
        </TransitionChild>
      </div>
    </Dialog>
  </TransitionRoot>
</template>
