import Vue from 'vue'
import VueRouter from 'vue-router'
import ApiTester from '../views/ApiTester.vue'
import History from '../views/History.vue'

Vue.use(VueRouter)

const routes = [
  {
    path: '/',
    name: 'ApiTester',
    component: ApiTester
  },
  {
    path: '/history',
    name: 'History',
    component: History
  }
]

const router = new VueRouter({
  mode: 'history',
  base: '/',
  routes
})

export default router
