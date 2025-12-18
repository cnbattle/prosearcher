<!-- This route can be used as a parent route for general routing pages. If you need to customize the parent route page, please refer to @/view/superAdmin/index.vue -->
<template>
  <div>
    <!-- Use a slot to render the component corresponding to the current route -->
    <router-view v-slot="{ Component }">
      <!-- Use a transition to animate the route change -->
      <transition
        mode="out-in"
        name="el-fade-in-linear"
      >
        <!-- Use keep-alive to preserve the state of the route -->
        <keep-alive :include="routerStore.keepAliveRouters">
          <div>
            <!-- Dynamically render the component -->
            <component :is="Component" />
          </div>
        </keep-alive>
      </transition>
    </router-view>
  </div>
</template>

<script setup>
// Define component options
defineOptions({
  name: 'RouterHolder'
})
// Import the router store from Pinia
import { useRouterStore } from '@/pinia/modules/router'
// Get the router store instance
const routerStore = useRouterStore()
</script>