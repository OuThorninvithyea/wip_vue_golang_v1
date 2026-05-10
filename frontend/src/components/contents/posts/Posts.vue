<script setup>
import { Posts } from '@/composable/homePage/userPosts';

const {postsData} = Posts();

</script>

<template>
  <div v-for="post in postsData" :key="`${post.user.username}-${post.postBody.text}-${post.postFooter.postDurations}`" class="post btn-primary hover-btn">
    <div class="post-header">
      <div class="profile-content">
        <div class="profil">
          <img :src="post.user.image" :alt="post.user.name">
        </div>
        <div class="name-bio">
          <div class="name">
            {{ post.user.name }}
            <span v-if="post.user.pro" class="pro-lable">PRO</span>
          </div>
          <div class="bio">{{ post.user.username }}</div>
        </div>
      </div>

      <div class="three-dot-post">
        <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" width="16" height="16">
          <path d="M2 8a1.5 1.5 0 1 1 3 0 1.5 1.5 0 0 1-3 0ZM6.5 8a1.5 1.5 0 1 1 3 0 1.5 1.5 0 0 1-3 0ZM12.5 6.5a1.5 1.5 0 1 0 0 3 1.5 1.5 0 0 0 0-3Z"/>
        </svg>
        <div class="three-dot-click">
          <div class="mute hover-btn">
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="w-4 h-4">
              <path d="M7.557 2.066A.75.75 0 0 1 8 2.75v10.5a.75.75 0 0 1-1.248.56L3.59 11H2a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1h1.59l3.162-2.81a.75.75 0 0 1 .805-.124ZM12.95 3.05a.75.75 0 1 0-1.06 1.06 5.5 5.5 0 0 1 0 7.78.75.75 0 1 0 1.06 1.06 7 7 0 0 0 0-9.9Z"/>
              <path d="M10.828 5.172a.75.75 0 1 0-1.06 1.06 2.5 2.5 0 0 1 0 3.536.75.75 0 1 0 1.06 1.06 4 4 0 0 0 0-5.656Z"/>
            </svg>
            Mute <span class="pro-lable">PRO</span>
          </div>
          <div class="smiliar-tool hover-btn">
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="size-4">
              <path fill-rule="evenodd" d="M5 4a.75.75 0 0 1 .738.616l.252 1.388A1.25 1.25 0 0 0 6.996 7.01l1.388.252a.75.75 0 0 1 0 1.476l-1.388.252A1.25 1.25 0 0 0 5.99 9.996l-.252 1.388a.75.75 0 0 1-1.476 0L4.01 9.996A1.25 1.25 0 0 0 3.004 8.99l-1.388-.252a.75.75 0 0 1 0-1.476l1.388-.252A1.25 1.25 0 0 0 4.01 6.004l.252-1.388A.75.75 0 0 1 5 4ZM12 1a.75.75 0 0 1 .721.544l.195.682c.118.415.443.74.858.858l.682.195a.75.75 0 0 1 0 1.442l-.682.195a1.25 1.25 0 0 0-.858.858l-.195.682a.75.75 0 0 1-1.442 0l-.195-.682a1.25 1.25 0 0 0-.858-.858l-.682-.195a.75.75 0 0 1 0-1.442l.682-.195a1.25 1.25 0 0 0 .858-.858l.195-.682A.75.75 0 0 1 12 1ZM10 11a.75.75 0 0 1 .728.568.968.968 0 0 0 .704.704.75.75 0 0 1 0 1.456.968.968 0 0 0-.704.704.75.75 0 0 1-1.456 0 .968.968 0 0 0-.704-.704.75.75 0 0 1 0-1.456.968.968 0 0 0 .704-.704A.75.75 0 0 1 10 11Z" clip-rule="evenodd"/>
            </svg>
            Similar Tool
          </div>
          <div class="share hover-btn">
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="size-4">
              <path d="M12 6a2 2 0 1 0-1.994-1.842L5.323 6.5a2 2 0 1 0 0 3l4.683 2.342a2 2 0 1 0 .67-1.342L5.995 8.158a2.03 2.03 0 0 0 0-.316L10.677 5.5c.353.311.816.5 1.323.5Z"/>
            </svg>
            Share
          </div>
          <div class="report hover-btn">
            <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="w-4 h-4">
              <path d="M2.75 2a.75.75 0 0 0-.75.75v10.5a.75.75 0 0 0 1.5 0v-2.624l.33-.083A6.044 6.044 0 0 1 8 11c1.29.645 2.77.807 4.17.457l1.48-.37a.462.462 0 0 0 .35-.448V3.56a.438.438 0 0 0-.544-.425l-1.287.322C10.77 3.808 9.291 3.646 8 3a6.045 6.045 0 0 0-4.17-.457l-.34.085A.75.75 0 0 0 2.75 2Z"/>
            </svg>
            Report
          </div>
        </div>
      </div>
    </div>

    <div class="post-body">
      <div class="post-text">
        <div class="verify">
          <svg v-if="post.postBody.verified"
               xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" class="size-5">
            <path fill-rule="evenodd"
                  d="M12.416 3.376a.75.75 0 0 1 .208 1.04l-5 7.5a.75.75 0 0 1-1.154.114l-3-3a.75.75 0 0 1 1.06-1.06l2.353 2.353 4.493-6.74a.75.75 0 0 1 1.04-.207Z"
                  clip-rule="evenodd"/>
          </svg>
        </div>
        <p>{{ post.postBody.text }}</p>
        <div class="lable">
          <img class="btn-primary" :src="post.postBody.lable.image" alt="topic">
          <a :href="post.postBody.lable.href">{{ post.postBody.lable.tag }}</a>
          <div class="pf-hover">
            <div class="pf-hover-header">
              <img :src="post.user.hoverImg || post.user.image" alt="profile">
              <div class="follow-btn">Follow</div>
            </div>
            <div class="pf-hover-name">
              <div class="name">
                <span class="text-underline">{{ post.user.name }}</span>
                <span v-if="post.user.pro" class="pro-lable">PRO</span>
              </div>
              <div class="text-underline">{{ post.user.username }}</div>
            </div>
            <div class="pf-hover-body">{{ post.user.bio }}</div>
          </div>
        </div>
      </div>
    </div>

    <div v-if="post.postImg" class="post-img">
      <img :src="post.postImg" alt="media">
    </div>

    <div class="post-footer">
      <div class="post-btns">
        <div class="like-btn btn-primary">
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" class="size-5 mt-[1px]">
            <path d="m9.653 16.915-.005-.003-.019-.01a20.759 20.759 0 0 1-1.162-.682 22.045 22.045 0 0 1-2.582-1.9C4.045 12.733 2 10.352 2 7.5a4.5 4.5 0 0 1 8-2.828A4.5 4.5 0 0 1 18 7.5c0 2.852-2.044 5.233-3.885 6.82a22.049 22.049 0 0 1-3.744 2.582l-.019.01-.005.003h-.002a.739.739 0 0 1-.69.001l-.002-.001Z"/>
          </svg>
          {{ post.postFooter.likes }}
        </div>
        <div class="reply-btn btn-primary">{{ post.postFooter.replyBtn }}</div>
      </div>
      <div class="post-durations back-default-hover">
        {{ post.postFooter.postDurations }}
      </div>
    </div>
  </div>
</template>

<style scoped>

</style>
