<script setup>
import LeftSideBar from "@/components/contents/leftSidebar/LeftSidebar.vue"
import LoginForm from "@/components/contents/login/LoginForm.vue"
import BtnNav from "@/components/shared/BtnNav.vue"
</script>

<template>
  <div class="main-container login-page">
    <LeftSideBar />
    <div class="main">
      <LoginForm />
      <div class="sidebar-invisible">
        <div class="empty-space-fake"></div>
      </div>
      <BtnNav />
    </div>
  </div>
</template>

<style scoped>
</style>