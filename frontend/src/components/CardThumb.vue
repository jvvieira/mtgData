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
  <div class="thumb" :style="{ width: (size || 44) + 'px', height: ((size || 44) * 1.4) + 'px' }">
    <img v-if="src && !broken" :src="src" :alt="alt" loading="lazy" @error="broken = true" />
    <div v-else class="placeholder">sem imagem</div>
  </div>
</template>

<style scoped>
.thumb { display: inline-flex; align-items: center; justify-content: center; background: #ddd; border-radius: 4px; overflow: hidden; flex: 0 0 auto; }
.thumb img { width: 100%; height: 100%; object-fit: cover; display: block; }
.placeholder { font-size: 9px; color: #555; text-align: center; padding: 2px; line-height: 1.2; }
</style>
