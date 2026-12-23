<script setup lang="ts">
import { ref } from "vue";

const { start = 0 } = defineProps<{ start?: number }>();
const emit = defineEmits<{ change: [value: number] }>();
const count = ref(start);

function add() {
  count.value += 1;
  emit("change", count.value);
}
</script>

<template>
  <button class="counter" @click="add">{{ count }}</button>
</template>

<style scoped>
.counter {
  color: green;
}
</style>
