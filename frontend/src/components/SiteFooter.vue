<script setup lang="ts">
import { computed } from 'vue'

import { siteSetting } from '@/stores/site-config'

const footerText = computed(() => siteSetting.value.footer_text?.trim() || '')
const icpNumber = computed(() => siteSetting.value.icp_number?.trim() || '')
const policeNumber = computed(() => siteSetting.value.police_number?.trim() || '')

/** 页脚保持单行：文案 | 备案号 | 公安备案，全部由后台配置 */
const hasContent = computed(() => Boolean(footerText.value || icpNumber.value || policeNumber.value))
</script>

<template>
  <footer v-if="hasContent" class="site-footer">
    <div class="app-container footer-inner">
      <p class="footer-line">
        <span v-if="footerText" class="footer-item">{{ footerText }}</span>

        <span v-if="footerText && icpNumber" class="footer-sep">|</span>
        <a
          v-if="icpNumber"
          class="footer-item footer-link"
          href="https://beian.miit.gov.cn/"
          target="_blank"
          rel="noopener noreferrer"
        >
          {{ icpNumber }}
        </a>

        <span v-if="(footerText || icpNumber) && policeNumber" class="footer-sep">|</span>
        <a
          v-if="policeNumber"
          class="footer-item footer-link"
          href="https://beian.mps.gov.cn/"
          target="_blank"
          rel="noopener noreferrer"
        >
          {{ policeNumber }}
        </a>
      </p>
    </div>
  </footer>
</template>

<style scoped lang="scss">
.site-footer {
  margin-top: auto;
  padding: var(--app-space-6) 0;
  border-top: 1px solid var(--app-divider);
}

.footer-inner {
  display: flex;
  justify-content: center;
}

.footer-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
  font-size: var(--app-fs-xs);
  line-height: 1.6;
  color: var(--app-text-3);
  text-align: center;
}

.footer-item {
  white-space: nowrap;
}

.footer-sep {
  color: var(--app-border-strong);
  margin: 0 2px;
}

.footer-link {
  color: var(--app-text-3);
  transition: color 0.16s ease;

  &:hover {
    color: var(--app-primary);
    text-decoration: underline;
    text-underline-offset: 2px;
  }
}

@media (max-width: 768px) {
  .site-footer {
    padding: var(--app-space-5) 0;
  }

  /* 手机上一行放不下时按元素自然换行，仍保持居中紧凑 */
  .footer-line {
    gap: 4px 6px;
    font-size: 11px;
  }
}
</style>
