<script setup>
import { usePosttwo } from "@/composable/posttwoPage/usePosttwo";
const { posttwoData } = usePosttwo();
</script>

<template>
  <div v-if="posttwoData" class="search-results-panel search-posts-results">
    <div v-for="post in posttwoData.posts" :key="`${post.user.username}-${post.discussion.headline}`" class="post btn-primary hover-btn search-discussion-card">
      <div class="post-header">
        <div class="profile-content">
          <div class="profil">
            <img :src="post.user.image" :alt="post.user.name">
          </div>
          <div class="pf-hover">
            <div class="pf-hover-header">
              <img :src="post.user.hoverImg || post.user.image" :alt="post.user.name">
              <div class="follow-btn">Follow</div>
            </div>
            <div class="pf-hover-name">
              <div class="name">
                <span class="text-underline">{{ post.user.name }}</span>
                <span v-if="post.user.pro" class="pro-lable">PRO</span>
              </div>
              <div class="text-underline">{{ post.user.username }}</div>
            </div>
            <div class="pf-hover-body" v-html="post.user.bio"></div>
          </div>
          <div class="name-bio">
            <div class="name">
              {{ post.user.name }}
              <span v-if="post.user.pro" class="pro-lable">PRO</span>
            </div>
            <div class="bio">{{ post.user.username }}</div>
          </div>
        </div>
      </div>

      <div class="post-body search-discussion-body">
        <div class="search-discussion-content">
          <div class="search-discussion-label" :class="post.discussion.labelClass">
            <p>{{ post.discussion.badge }}</p>
            <h3>{{ post.discussion.headline }}</h3>
          </div>
          <p class="search-discussion-desc">{{ post.discussion.description }}</p>
        </div>
      </div>

      <div class="post-footer search-discussion-footer">
        <div class="post-btns">
          <div class="read-post">{{ post.readLabel }}</div>
          <div class="replies">
            <img v-for="reply in post.replies" :key="`${post.discussion.headline}-${reply.username}`" :src="reply.image" :alt="reply.name">
            <span class="replies-num">{{ post.summary.count }} <span>{{ post.summary.unit }}</span></span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
</style>
