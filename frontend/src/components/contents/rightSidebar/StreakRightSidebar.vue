<script setup>
import { useStreakRigthsidebar } from '@/composable/shared/sidebar/useStreakRightSidebar';
const {streakData} = useStreakRigthsidebar();
</script>

<template>
  <div v-if="streakData" :class="streakData.containerClass" id="streak-home-page">
    <h3>{{ streakData.title }}</h3>
    <div v-for="member in streakData.streaks" :key="`${member.name}-${member.streak}`" :class="streakData.itemClass">
      <div :class="streakData.profileClass">
        <img :src="member.image" :alt="member.name">
        <div :class="streakData.nameClass">
          {{ member.name }}
          <span v-if="member.pro" class="pro-lable">PRO</span>
        </div>
      </div>
      <div :class="streakData.labelClass">{{ member.streak }}</div>
    </div>
  </div>
</template>

<style scoped>

</style>
