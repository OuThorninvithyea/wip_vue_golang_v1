<script setup>
import { useSearch } from "@/composable/searchPage/useSearch";
const { searchData } = useSearch();
</script>

<template>
  <div v-if="searchData" class="search-results-panel search-todos-results">
    <div v-for="post in searchData.posts" :key="`${post.user.username}-${post.engagement.time}`" class="post btn-primary hover-btn">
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

      <div class="post-body">
        <div class="post-text">
          <div v-if="post.body.verified" class="verify">
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="size-5">
              <path fill-rule="evenodd" d="M12.416 3.376a.75.75 0 0 1 .208 1.04l-5 7.5a.75.75 0 0 1-1.154.114l-3-3a.75.75 0 0 1 1.06-1.06l2.353 2.353 4.493-6.74a.75.75 0 0 1 1.04-.207Z" clip-rule="evenodd" />
            </svg>
          </div>
          <p>{{ post.body.text }}</p>
          <div class="lable">
            <img :src="post.body.topic.image" alt="topic">
            <a :href="post.body.topic.href">{{ post.body.topic.tag }}</a>
          </div>
        </div>
      </div>

      <div v-if="post.media" class="post-img">
        <img :src="post.media" :alt="post.body.text">
      </div>

      <div class="post-footer">
        <div class="post-btns">
          <div class="like-btn btn-primary">
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" class="size-5 mt-[1px]">
              <path d="m9.653 16.915-.005-.003-.019-.01a20.759 20.759 0 0 1-1.162-.682 22.045 22.045 0 0 1-2.582-1.9C4.045 12.733 2 10.352 2 7.5a4.5 4.5 0 0 1 8-2.828A4.5 4.5 0 0 1 18 7.5c0 2.852-2.044 5.233-3.885 6.82a22.049 22.049 0 0 1-3.744 2.582l-.019.01-.005.003h-.002a.739.739 0 0 1-.69.001l-.002-.001Z" />
            </svg>
            {{ post.engagement.likes }}
          </div>
          <div class="reply-btn btn-primary">{{ post.engagement.replyActionLabel }}</div>
        </div>
        <div class="post-durations">{{ post.engagement.time }}</div>
      </div>
    </div>
  </div>
</template>

<style scoped>
</style>
