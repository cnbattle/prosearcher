<template>
  <div>
    <div class="gva-form-box">
      <el-form :model="formData" ref="elFormRef" label-position="right" :rules="rule" label-width="80px">
        <el-form-item label="User ID, system default is 0:" prop="uid">
          <el-input v-model.number="formData.uid" :clearable="true" placeholder="Please enter" />
        </el-form-item>
        <el-form-item label="Name:" prop="title">
          <el-input v-model="formData.title" :clearable="true" placeholder="Please enter the name" />
        </el-form-item>
        <el-form-item label="Description:" prop="desc">
          <el-input v-model="formData.desc" :clearable="true" placeholder="Please enter the description" />
        </el-form-item>
        <el-form-item label="Cover Image:" prop="cover">
          <el-input v-model="formData.cover" :clearable="true" placeholder="Please enter the cover image URL" />
        </el-form-item>
        <el-form-item label="Keywords:" prop="prompts">
          <el-input v-model="formData.prompts" :clearable="true" placeholder="Please enter the keywords" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="save">Save</el-button>
          <el-button type="primary" @click="back">Back</el-button>
        </el-form-item>
      </el-form>
    </div>
  </div>
</template>

<script setup>
import {
  createStyleLibrary,
  updateStyleLibrary,
  findStyleLibrary
} from '@/api/adminStyleLibrary'

defineOptions({
  name: 'StyleLibraryForm'
})

import { useRoute, useRouter } from "vue-router"
import { ElMessage } from 'element-plus'
import { ref, reactive } from 'vue'

const route = useRoute()
const router = useRouter()

const type = ref('')
const formData = ref({
  uid: 0,
  title: '',
  desc: '',
  cover: '',
  prompts: '',
})
// Validation Rules
const rule = reactive({
})

const elFormRef = ref()

// Initialization method
const init = async () => {
  // It is recommended to retrieve the target data ID through the URL parameter and call the find method to query the data operation, thereby determining whether this page is for creation or update. The following is an example of using id as a URL parameter.
  if (route.query.id) {
    const res = await findStyleLibrary({ ID: route.query.id })
    if (res.code === 0) {
      formData.value = res.data.restyleLibrary
      type.value = 'update'
    }
  } else {
    type.value = 'create'
  }
}

init()
// Save button
const save = async() => {
  elFormRef.value?.validate( async (valid) => {
    if (!valid) return
      let res
      switch (type.value) {
        case 'create':
          res = await createStyleLibrary(formData.value)
          break
        case 'update':
          res = await updateStyleLibrary(formData.value)
          break
        default:
          res = await createStyleLibrary(formData.value)
          break
      }
      if (res.code === 0) {
        ElMessage({
          type: 'success',
          message: 'Successfully Created/Updated'
        })
      }
  })
}

// Back button
const back = () => {
  router.go(-1)
}
</script>

<style>
</style>
