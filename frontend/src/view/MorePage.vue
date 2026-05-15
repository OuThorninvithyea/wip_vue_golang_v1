<script setup>
import LeftSideBar from "@/components/contents/leftSidebar/LeftSidebar.vue"
import MoreMenu from "@/components/contents/more/MoreMenu.vue"
import BtnNav from "@/components/shared/BtnNav.vue"
</script>

<template>
  <div class="main-container more-page">
    <LeftSideBar activeClass="more-active" />
    <div class="main">
      <MoreMenu />
      <div class="sidebar-invisible">
        <div class="empty-space-fake"></div>
      </div>
      <BtnNav />
    </div>
  </div>
</template>

<style scoped>
</style>