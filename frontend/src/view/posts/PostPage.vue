<script setup>
import LeftSideBar from "@/components/contents/leftSidebar/LeftSidebar.vue"
import DiscussionPosts from "@/components/contents/posts/DiscussionPosts.vue"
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
            <RouterLink to="/posts" class="active-tap">Newest</RouterLink>
            <RouterLink to="/posts/unanswered" class="not-active">Unanswered</RouterLink>
            <RouterLink to="/posts/popular" class="not-active">Popular</RouterLink>
          </div>
        </div>
        <DiscussionPosts />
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