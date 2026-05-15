<script setup>
import { useMore } from '@/composable/morePage/useMore';
const { moreData } = useMore();
</script>

<template>
  <div v-if="moreData" class="more-container" id="more-page">
    <div class="more-boxs">
      <div v-for="item in moreData.moreBoxs" :key="item" class="more-box hover-btn">
        {{ item }}
      </div>
    </div>
    <div class="two-boxs">
      <div v-for="item in moreData.twoBoxs" :key="item" class="more-box hover-btn">
        {{ item }}
      </div>
    </div>
  </div>
</template>

<style scoped>
</style>
