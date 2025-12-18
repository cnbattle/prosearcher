<template>
  <div id="app">
    <el-config-provider :locale="en">
      <router-view />
    </el-config-provider>
  </div>
</template>

<script setup>
import en from 'element-plus/dist/locale/en.mjs'

defineOptions({
  name: 'App'
})

</script>
<style lang="scss">
@tailwind base;
@tailwind components;
@tailwind utilities;
// Initialization style is introduced
#app {
  background: #eee;
  height: 100vh;
  overflow: hidden;
  font-weight: 400 !important;
}
.el-button{
  font-weight: 400 !important;
}
</style>
