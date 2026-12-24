<script setup lang="ts">
defineProps<{ title: string }>();
defineEmits<{ close: [] }>();
</script>

<template>
  <button class="close" @click="$emit('close')">{{ title }}</button>
</template>
