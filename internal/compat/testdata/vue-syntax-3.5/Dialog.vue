<script setup lang="ts">
import { onWatcherCleanup, useId, useTemplateRef, watch } from "vue";
import CloseButton from "./CloseButton.vue";

const { open = false, title = "Dialog" } = defineProps<{ open?: boolean; title?: string }>();
const emit = defineEmits<{ close: [] }>();
const id = useId();
const box = useTemplateRef<HTMLElement>("box");

function close() {
  emit("close");
}

watch(() => open, () => {
  const timer = setTimeout(close, 1000);
  onWatcherCleanup(() => clearTimeout(timer));
  box.value?.focus();
});
</script>

<template>
  <Teleport defer to="#dialogs">
    <section v-if="open" :id ref="box" class="dialog" tabindex="-1">
      <time data-allow-mismatch="text">{{ new Date().toLocaleString() }}</time>
      <close-button :title @close="close" />
    </section>
  </Teleport>
  <div id="dialogs"></div>
</template>

<style scoped lang="scss">
.dialog {
  :deep(.close) {
    color: red;
  }
}
</style>
