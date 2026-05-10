<script setup>
import { useProjectRightSidebar } from '@/composable/shared/sidebar/useProjectRightSidebar';
const {projectRightSidebarData} = useProjectRightSidebar()
</script>

<template>
  <div v-if="projectRightSidebarData" class="new-project" id="new-project-home-page">
    <h3>{{ projectRightSidebarData.title }}</h3>
    <div v-for="project in projectRightSidebarData.projects" :key="`${project.name}-${project.description}`" class="new-project-body hover-btn">
      <img :src="project.image" :alt="project.name">
      <div class="lyrics-content">
        <p>{{ project.name }}</p>
        <p>{{ project.description }}</p>
      </div>
    </div>
    <div :class="projectRightSidebarData.footer.class">{{ projectRightSidebarData.footer.text }}</div>
  </div>
</template>

<style scoped>

</style>
