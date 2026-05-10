<script setup>
import { useSearchOperatorRightSidebar } from '@/composable/shared/sidebar/useSearchOperatorRightSidebar'

const { operatorsData } = useSearchOperatorRightSidebar()
</script>

<template>
  <div class="search-operators" id="serach-operators">
    <h3>{{ operatorsData.title }}</h3>
    <div class="search-ops-contents">
      <div v-for="item in operatorsData.operators" :key="item.operator">
        <span class="search-ops-title">{{ item.operator }}</span>
        {{ item.description }}
      </div>
    </div>
  </div>
</template>

<style scoped>
</style>
