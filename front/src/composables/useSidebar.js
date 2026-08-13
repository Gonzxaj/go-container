import { ref } from 'vue'

const mobileNavOpen = ref(false)

export function useSidebar() {
  return {
    mobileNavOpen,
    openMobileNav() {
      mobileNavOpen.value = true
    },
    closeMobileNav() {
      mobileNavOpen.value = false
    },
    toggleMobileNav() {
      mobileNavOpen.value = !mobileNavOpen.value
    },
  }
}
