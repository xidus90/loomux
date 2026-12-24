import CounterCard from "./components/CounterCard.vue";

export function label(count) {
  return `${count} in ${CounterCard.__name}`;
}
