<template>
  <div>
    <div class="gva-form-box">
      <el-form :model="formData" ref="elFormRef" label-position="right" :rules="rule" label-width="80px">
        <el-form-item label="Title:" prop="title">
          <el-input v-model="formData.title" :clearable="true" placeholder="Please enter" />
       </el-form-item>
        <el-form-item label="Template:" prop="template">
          <el-input v-model="formData.template" :clearable="true" placeholder="Please enter" />
       </el-form-item>
        <el-form-item label="Status:" prop="status">
          <el-switch v-model="formData.status" active-color="#13ce66" inactive-color="#ff4949" active-text="Yes" inactive-text="No" clearable ></el-switch>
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
  createGeneratingTemplate,
  updateGeneratingTemplate,
  findGeneratingTemplate
} from '@/api/generatingTemplate'

defineOptions({
    name: 'GeneratingTemplateForm'
})

// Automatically get dictionary
import { getDictFunc } from '@/utils/format'
import { useRoute, useRouter } from "vue-router"
import { ElMessage } from 'element-plus'
import { ref, reactive } from 'vue'

const route = useRoute()
const router = useRouter()

const type = ref('')
const formData = ref({
            title: '',
            template: '',
            status: false,
        })
// Validation rules
const rule = reactive({
})

const elFormRef = ref()

// Initialization method
const init = async () => {
 // It is recommended to obtain the target data ID through the URL parameter and call the find method to perform the data operation, thereby determining whether the current page is create or update. The following is an example of using the ID as a URL parameter:
    if (route.query.id) {
      const res = await findGeneratingTemplate({ ID: route.query.id })
      if (res.code === 0) {
        formData.value = res.data.regeneratingTemplate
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
               res = await createGeneratingTemplate(formData.value)
               break
             case 'update':
               res = await updateGeneratingTemplate(formData.value)
               break
             default:
               res = await createGeneratingTemplate(formData.value)
               break
           }
           if (res.code === 0) {
             ElMessage({
               type: 'success',
               message: 'success'
             })
           }
       })
}

// back button
const back = () => {
    router.go(-1)
}

</script>

<style>
</style>
