<template>
  <div>
    <div class="gva-form-box">
      <el-form :model="formData" ref="elFormRef" label-position="right" :rules="rule" label-width="80px">
        <el-form-item label="User ID:" prop="uid">
          <el-input v-model.number="formData.uid" :clearable="true" placeholder="Please enter" />
        </el-form-item>
        <el-form-item label="Material:" prop="material">
        </el-form-item>
        <el-form-item label="Company Name:" prop="companyName">
          <el-input v-model="formData.companyName" :clearable="true" placeholder="Please enter" />
        </el-form-item>
        <el-form-item label="Industry:" prop="industry">
          <el-input v-model="formData.industry" :clearable="true" placeholder="Please enter" />
        </el-form-item>
        <el-form-item label="Location:" prop="location">
          <el-input v-model="formData.location" :clearable="true" placeholder="Please enter" />
        </el-form-item>
        <el-form-item label="Owner Information:" prop="ownerInfo">
          <el-input v-model="formData.ownerInfo" :clearable="true" placeholder="Please enter" />
        </el-form-item>
        <el-form-item label="Highlights:" prop="highlights">
        </el-form-item>
        <el-form-item label="Generated Content:" prop="generatedContent">
          <el-input v-model="formData.generatedContent" :clearable="true" placeholder="Please enter" />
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
import { createContentCenter, updateContentCenter, findContentCenter } from '@/api/adminContentCenter'
defineOptions({
    name: 'ContentCenterForm'
})

// Automatically retrieve dictionary
import { getDictFunc } from '@/utils/format'
import { useRoute, useRouter } from "vue-router"
import { ElMessage } from 'element-plus'
import { ref, reactive } from 'vue'

const route = useRoute()
const router = useRouter()

const type = ref('')
const formData = ref({
            uid: 0,
            companyName: '',
            industry: '',
            location: '',
            ownerInfo: '',
            generatedContent: '',
        })
// Validation Rules
const rule = reactive({
})

const elFormRef = ref()

// Initialization method
const init = async () => {
    // It is recommended to pass the target data ID through the URL parameters and call the find method to query the data operation, thereby determining whether this page is for creation or update. The following is an example of the ID as a URL parameter.
    if (route.query.id) {
      const res = await findContentCenter({ ID: route.query.id })
      if (res.code === 0) {
        formData.value = res.data.recontentCenter
        type.value = 'update'
      }
    } else {
      type.value = 'create'
    }
}

init()
// Save button
const save = async() => {
    elFormRef.value?.validate(async (valid) => {
        if (!valid) return
        let res
        switch (type.value) {
          case 'create':
            res = await createContentCenter(formData.value)
            break
          case 'update':
            res = await updateContentCenter(formData.value)
            break
          default:
            res = await createContentCenter(formData.value)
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