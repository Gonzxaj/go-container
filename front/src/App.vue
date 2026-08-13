<script setup>
import AppNav from './components/AppNav.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'
</script>

<template>
  <AppNav />
  <main class="app-main">
    <RouterView />
  </main>
  <ConfirmDialog />
</template>

<style scoped>
.app-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}
</style>
