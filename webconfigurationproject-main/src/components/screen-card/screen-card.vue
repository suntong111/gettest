<template>
  <div class="screen-card" :class="[`screen-card--${variant}`]">
    <div class="screen-card__title">
      <div class="screen-card__title-decorator"></div>
      {{ title }}
    </div>
    <div class="screen-card__content">
      <slot></slot>
    </div>
  </div>
</template>

<script lang="ts" setup>
const props = defineProps({
  title: {
    type: String,
    required: true
  },
  variant: {
    type: String,
    default: 'default'
  }
})
</script>
<script lang="ts">
export default {
  name: 'ScreenCard'
}
</script>

<style lang="less" scoped>
.screen-card {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  padding: 20px;

  &--default {
    // 原背景色
    // background-color: rgba(0, 0, 0, 0.5);
    // box-shadow: 0 4px 6px rgba(0, 0, 0, 0.3), 0 8px 16px rgba(0, 0, 0, 0.2),0 0 20px rgba(54, 109, 158, 0.15);

    // 新背景色 - 深蓝灰渐变
    background: linear-gradient(
      135deg,
      rgba(15, 32, 48, 0.9) 0%,
      rgba(25, 45, 65, 0.85) 100%
    );
    box-shadow: 0 4px 6px rgba(0, 0, 0, 0.3), 0 8px 16px rgba(0, 0, 0, 0.2),
      0 0 20px rgba(54, 109, 158, 0.3), inset 0 1px 0 rgba(255, 255, 255, 0.1);
    border-radius: 10px;

    .screen-card__title {
      display: flex;
      align-items: center;
      gap: 10px;
      font-size: 26px;
      line-height: 26px;
      font-weight: bold;

      .screen-card__title-decorator {
        flex-shrink: 0;
        width: 6px;
        height: 26px;
        background-color: rgba(54, 109, 158, 1);
      }
    }
  }
  /*
  &--bordered {
    border: 2px solid #366d9e;
    background-color: rgba(1, 194, 255, 0.1);

    .screen-card__title {
      text-align: center;
      font-size: 26px;
    }
  }
  */

  &__content {
    margin-top: 20px;
    flex: 1;
    min-height: 0;
  }
}
</style>
