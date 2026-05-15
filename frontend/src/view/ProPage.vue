<script setup>
import LeftSideBar from "@/components/contents/leftSidebar/LeftSidebar.vue"
import UpgradeToPro from "@/components/contents/pro/UpgradeToPro.vue"
import BtnNav from "@/components/shared/BtnNav.vue"
</script>

<template>
  <div class="main-container pro-page">
    <LeftSideBar activeClass="pro-active" />
    <div class="main">
      <UpgradeToPro />
      <BtnNav />
    </div>
    <div class="right-side-bar" id="right-sidebar-pro-page">
    </div>
  </div>
</template>

<style scoped>
</style>