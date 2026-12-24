<script setup lang="ts">
import { ref } from "vue";
import CounterCard from "@/components/CounterCard.vue";
import { label } from "./label.js";

const seen = ref("");

function show(value: number) {
  seen.value = label(value);
}
</script>

<template>
  <main>
    <counter-card :start="2" @change="show($event)" />
    <p>{{ seen }}</p>
  </main>
</template>
