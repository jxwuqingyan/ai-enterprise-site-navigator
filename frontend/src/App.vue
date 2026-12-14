<script setup lang="ts">
import { onMounted } from 'vue'

import { loadSiteSetting } from '@/stores/site-config'

onMounted(() => {
  // 全站共用一份站点配置，首屏读取后由各页面直接消费
  loadSiteSetting()
})
</script>

<template>
  <router-view />
</template>
