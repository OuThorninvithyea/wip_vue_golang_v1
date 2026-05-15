<script setup>
import LeftSideBar from "@/components/contents/leftSidebar/LeftSidebar.vue"
import BtnNav from "@/components/shared/BtnNav.vue"
import SearchProjectsResults from "@/components/contents/search/SearchProjectsResults.vue"
import SearchOperatorsRightSidebar from "@/components/contents/rightSidebar/SearchOperatorsRightSidebar.vue"
</script>

<template>
  <div class="main-container search-page project-search-page">
    <LeftSideBar activeClass="search-active" />
    <div class="main">
      <div class="post-contents" id="project-page-projects">
        <div class="search-post-page">
          <input type="text" placeholder="What are you looking for?">
          <span>Search</span>
        </div>
        <div class="post-contents-switch-bar">
          <div class="post-contents-switch-bar-btn">
            <RouterLink to="/search" class="not-active">Todos</RouterLink>
            <RouterLink to="/search/projects" class="active-tap">Projects</RouterLink>
            <RouterLink to="/search/users" class="not-active">Users</RouterLink>
            <RouterLink to="/search/posts" class="not-active">Posts</RouterLink>
          </div>
        </div>
        <BtnNav />
        <SearchProjectsResults />
      </div>
      <div class="right-side-bar" id="right-sidebar-search-page">
        <SearchOperatorsRightSidebar />
      </div>
    </div>
  </div>
</template>

<style scoped>
</style>
