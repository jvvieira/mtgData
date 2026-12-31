<script setup lang="ts">
import { ref, watch } from "vue";

const props = defineProps<{ src?: string; alt: string; size?: number }>();
const broken = ref(false);

watch(
  () => props.src,
  () => {
    broken.value = false;
  },
);
</script>

<template>
  <div
    class="inline-flex flex-none items-center justify-center overflow-hidden rounded-[8px] bg-[#edf1ef] ring-1 ring-[#dfe7e3]"
    :style="{ width: (size || 44) + 'px', height: ((size || 44) * 1.4) + 'px' }"
  >
    <img v-if="src && !broken" :src="src" :alt="alt" loading="lazy" @error="broken = true" class="block h-full w-full object-cover" />
    <div v-else class="px-1 text-center text-[9px] font-medium leading-tight text-[#7a8782]">sem imagem</div>
  </div>
</template>
