<script setup>
import LeftSideNav from "@/components/contents/leftSidebar/LeftSideNav.vue";
import LogoWip from "@/components/contents/leftSidebar/LogoWip.vue";
import JoinMember from "@/components/contents/leftSidebar/JoinMember.vue";

defineProps({
  activeClass: {
    type: String,
    default: 'home-active'
  }
})
</script>

<template>
  <div class="sidebar" id="left-sidebar">
    <LogoWip />
    <LeftSideNav :activeClass="activeClass" />
    <JoinMember />
  </div>
</template>

<style scoped>
</style>