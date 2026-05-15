<script setup>
import LeftSideBar from "@/components/contents/leftSidebar/LeftSidebar.vue"
import BtnNav from "@/components/shared/BtnNav.vue"
import SearchOperatorsRightSidebar from "@/components/contents/rightSidebar/SearchOperatorsRightSidebar.vue"
import SearchPostsResults from "@/components/contents/search/SearchPostsResults.vue"
</script>

<template>
  <div class="main-container search-page">
    <LeftSideBar activeClass="search-active" />
    <div class="main">
      <div class="post-contents" id="search-page">
        <div class="search-post-page">
          <input type="text" placeholder="What are you looking for?">
          <span>Search</span>
        </div>
        <div class="post-contents-switch-bar">
          <div class="post-contents-switch-bar-btn">
            <RouterLink to="/search" class="not-active">Todos</RouterLink>
            <RouterLink to="/search/projects" class="not-active">Projects</RouterLink>
            <RouterLink to="/search/users" class="not-active">Users</RouterLink>
            <RouterLink to="/search/posts" class="active-tap">Posts</RouterLink>
          </div>
        </div>
        <SearchPostsResults />
        <BtnNav />
      </div>
      <div class="right-side-bar" id="right-sidebar-search-page">
        <SearchOperatorsRightSidebar />
      </div>
    </div>
  </div>
</template>

<style scoped>
</style>
