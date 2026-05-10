import { createRouter, createWebHistory } from 'vue-router'
import HomePage from '@/view/HomePage.vue'
import PostPage from '@/view/posts/PostPage.vue'
import UnansweredPage from '@/view/posts/UnansweredPage.vue'
import PopularPage from '@/view/posts/PopularPage.vue'
import SearchPage from '@/view/search/SearchPage.vue'
import SearchProjectsPage from '@/view/search/SearchProjectsPage.vue'
import SearchUsersPage from '@/view/search/SearchUsersPage.vue'
import SearchPostsPage from '@/view/search/SearchPostsPage.vue'
import ProPage from '@/view/ProPage.vue'
import MorePage from '@/view/MorePage.vue'
import LoginPage from '@/view/LoginPage.vue'
import JoinPage from '@/view/JoinPage.vue'

const routes = [
  { path: '/',           component: HomePage },
  { path: '/posts',      component: PostPage },
  { path: '/posts/unanswered', component: UnansweredPage },
  { path: '/posts/popular', component: PopularPage },
  { path: '/search',     component: SearchPage },
  { path: '/search/projects', component: SearchProjectsPage },
  { path: '/search/users', component: SearchUsersPage },
  { path: '/search/posts', component: SearchPostsPage },
  { path: '/pro',        component: ProPage },
  { path: '/more',       component: MorePage },
  { path: '/login',      component: LoginPage },
  { path: '/join',       component: JoinPage },
  { path: '/notifications', redirect: '/login' },
  { path: '/video',      redirect: '/login' },
]

export default createRouter({
  history: createWebHistory(),
  routes,
})
