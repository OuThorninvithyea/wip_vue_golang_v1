<script setup>
import { useHelpfulMemberRightSidebar } from '@/composable/shared/sidebar/useHelpfulMemberRightSidebar'

const { helpfulData } = useHelpfulMemberRightSidebar()
</script>

<template>
  <div class="helpful">
    <div class="helpful-container">
      <h3>{{ helpfulData.title }}</h3>
      <div v-for="member in helpfulData.members" :key="`${member.name}-${member.count}`" class="helpful-member hover-btn">
        <img :src="member.image" :alt="member.name">
        <div class="helpful-yellow-bg">
          <div class="help-ful-details">
            <div class="helpful-pf-name">
              <h4>{{ member.name }}</h4>
            </div>
            <div class="help-count">{{ member.count }}</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
</style>
