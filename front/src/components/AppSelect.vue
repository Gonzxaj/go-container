<script setup>
import { Listbox, ListboxButton, ListboxOption, ListboxOptions } from '@headlessui/vue'

import AppIcon from './AppIcon.vue'

defineProps({
  modelValue: { type: String, required: true },
  options: { type: Array, required: true },
})

defineEmits(['update:modelValue'])
</script>

<template>
  <Listbox as="div" class="listbox" :model-value="modelValue" @update:model-value="$emit('update:modelValue', $event)">
    <ListboxButton v-slot="{ open }" class="listbox-button" :class="{ 'is-open': open }">
      <span>{{ modelValue }}</span>
      <AppIcon name="chevron-down" :size="15" />
    </ListboxButton>
    <transition
      enter-active-class="pop-enter-active"
      enter-from-class="pop-enter-from"
      leave-active-class="pop-leave-active"
      leave-to-class="pop-leave-to"
    >
      <ListboxOptions class="listbox-options">
        <ListboxOption v-for="opt in options" :key="opt" v-slot="{ active, selected }" :value="opt" as="template">
          <li class="listbox-option" :class="{ 'is-active': active, 'is-selected': selected }">
            <span>{{ opt }}</span>
            <AppIcon v-if="selected" name="check" :size="14" />
          </li>
        </ListboxOption>
      </ListboxOptions>
    </transition>
  </Listbox>
</template>
