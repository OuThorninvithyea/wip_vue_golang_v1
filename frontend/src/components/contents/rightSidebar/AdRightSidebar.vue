<script setup>
import { useAdRightsidebar  } from '@/composable/shared/sidebar/useAdRightSidebar';
const {adRightSidebarData} = useAdRightsidebar();
</script>

<template>
  <template v-if="adRightSidebarData">
    <div v-for="ad in adRightSidebarData.ad" :key="ad.title" class="ad" id="ad-home-page">
      <h3>{{ ad.title }}</h3>
      <div :class="ad.bodyClass">
        <p>{{ ad.bodyText }}</p>
        <button :class="ad.btnClass">{{ ad.btnText }}</button>
      </div>
    </div>
  </template>
</template>

<style scoped>

</style>