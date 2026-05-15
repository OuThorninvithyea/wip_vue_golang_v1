<script setup>
import LeftSideBar from "@/components/contents/leftSidebar/LeftSidebar.vue";
import RightSideBar from "@/components/contents/rightSidebar/RightSidebar.vue";
import posts from "@/components/contents/posts/Posts.vue";
import BtnNav from "@/components/shared/BtnNav.vue";
</script>

<template>
  <div class="main-container home-page">
    <LeftSideBar />
    <div class="main">
      <div class="post-contents" id="home-page">
        <posts />
        <BtnNav />
      </div>
    <div class="right-side-bar" id="right-sidebar-home-page">
  <rightSideBar/>
    </div>
    </div>
  </div>
</template>

<style scoped>
</style>
