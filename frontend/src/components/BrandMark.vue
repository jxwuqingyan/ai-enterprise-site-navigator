<script setup lang="ts">
import { computed } from 'vue'

interface Props {
  name: string
  logoUrl?: string
  size?: number
  radius?: number
}

const props = withDefaults(defineProps<Props>(), {
  logoUrl: '',
  size: 36,
  radius: 9,
})

const initial = computed(() => {
  const trimmed = (props.name || '').trim()
  if (!trimmed) return '·'
  // 中文取首字，英文取首字母大写
  return trimmed.slice(0, 1).toUpperCase()
})

const style = computed(() => ({
  width: `${props.size}px`,
  height: `${props.size}px`,
  borderRadius: `${props.radius}px`,
}))
</script>

<template>
  <span class="brand-mark" :style="style">
    <img v-if="logoUrl" :src="logoUrl" alt="" class="brand-mark__img" />
    <span v-else class="brand-mark__text" :style="{ fontSize: `${Math.round(size * 0.46)}px` }">
      {{ initial }}
    </span>
  </span>
</template>

<style scoped lang="scss">
.brand-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  overflow: hidden;
  background: var(--app-primary-soft);
  color: var(--app-primary);
  user-select: none;
}

.brand-mark__img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}

.brand-mark__text {
  font-weight: 600;
  line-height: 1;
  letter-spacing: -0.02em;
}
</style>
