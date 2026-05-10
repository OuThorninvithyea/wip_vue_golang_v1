<script setup>
import { useProject } from "@/composable/projectPage/useProject";
const { projectData } = useProject();
</script>

<template>
  <template v-if="projectData">
    <div v-for="project in projectData.projects" :key="`${project.title}-${project.user.username}-${project.projectImage}`" class="project" :class="project.colorClass">
      <div class="project-header">
        <div class="title-details">
          <div class="project-header-title">{{ project.title }}</div>
          <div class="project-header-dec">{{ project.description }}</div>
        </div>
        <div class="project-img">
          <img :src="project.projectImage" :alt="project.title">
        </div>
      </div>
      <div class="project-footer">
        <div class="project-pf">
          <img :src="project.user.avatar" :alt="project.user.username">
          <span>{{ project.user.username }}</span>
        </div>
      </div>
    </div>
  </template>
</template>

<style scoped>
</style>
