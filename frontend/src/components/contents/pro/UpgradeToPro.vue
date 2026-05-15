<script setup>
import { useProPost } from '@/composable/proPage/usePro';
const { proData } = useProPost();
</script>

<template>
  <div v-if="proData" class="upgrade-to-pro" id="upgrade-to-pro-post-page">
    <h3>{{ proData.upgradeHeading }}</h3>
    <div class="pro-container">
      <div v-for="feature in proData.features" :key="feature.title" class="pro-box">
        <div class="pro-box-header">
          <h4>{{ feature.title }}</h4>
        </div>
        <div class="pro-box-body">
          <p>{{ feature.description }}</p>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
</style>
