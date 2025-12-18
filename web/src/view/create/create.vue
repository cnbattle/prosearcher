
<template>
  <div class="flex items-center justify-center h-full">
    <el-button
      class="p-8 rounded-[45px] w-64"
      type="primary"
      plain
      @click="jump('quickMessage')"
    >Quick generate<br>One message at a time </el-button>
    <el-button
      class="p-8 rounded-[45px] w-64"
      type="primary"
      plain
      @click="jump('bulkMessages')"
    >Bulk process</el-button>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'

defineOptions({
  name: 'Create'
})

const router = useRouter()

const jump = (name) => {
  if (name) {
    router.push({ name: name })
  }
}

</script>
<style>
</style>

