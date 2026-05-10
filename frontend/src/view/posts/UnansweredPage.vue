<script setup>
import LeftSideBar from "@/components/contents/leftSidebar/LeftSidebar.vue"
import UnansweredPosts from "@/components/contents/posts/UnansweredPosts.vue"
import BtnNav from "@/components/shared/BtnNav.vue"
import SearchRightSidebar from "@/components/contents/rightSidebar/SearchRightSidebar.vue"
import AdRightSidebar from "@/components/contents/rightSidebar/AdRightSidebar.vue"
import HelpfulMemberRightSidebar from "@/components/contents/rightSidebar/HelpfulMemberRightSidebar.vue"
import NewProjectRightSidebar from "@/components/contents/rightSidebar/NewProjectRightSidebar.vue"
</script>

<template>
  <div class="main-container post-page">
    <LeftSideBar activeClass="posts-active" />
    <div class="main">
      <div class="post-contents" id="post-page">
        <div class="post-contents-switch-bar">
          <div class="post-contents-switch-bar-btn">
            <RouterLink to="/posts" class="not-active">Newest</RouterLink>
            <RouterLink to="/posts/unanswered" class="active-tap">Unanswered</RouterLink>
            <RouterLink to="/posts/popular" class="not-active">Popular</RouterLink>
          </div>
        </div>
        <UnansweredPosts />
        <BtnNav />
      </div>
    <div class="right-side-bar" id="right-sidebar-post-page">
      <SearchRightSidebar />
      <AdRightSidebar />
      <HelpfulMemberRightSidebar />
      <NewProjectRightSidebar />
    </div>
    </div>
  </div>
</template>

<style scoped>
</style>