<template>
  <div>
    <div class="gva-form-box">
      <el-form :model="formData" ref="elFormRef" label-position="right" :rules="rule" label-width="80px">
        <el-form-item label="User ID, System Default 0:" prop="uid">
          <el-input v-model.number="formData.uid" :clearable="true" placeholder="Please enter" />
       </el-form-item>
        <el-form-item label="Scene:" prop="scene">
          <el-input v-model="formData.scene" :clearable="true" placeholder="Please enter" />
       </el-form-item>
        <el-form-item label="model:" prop="model">
          <el-input v-model="formData.model" :clearable="true" placeholder="Please enter" />
       </el-form-item>
        <el-form-item label="prompts:" prop="prompts">
          <el-input v-model="formData.prompts" :clearable="true" placeholder="Please enter" />
       </el-form-item>
        <el-form-item label="request body:" prop="body">
          <el-input v-model="formData.body" :clearable="true" placeholder="Please enter" />
       </el-form-item>
        <el-form-item label="response body:" prop="resp">
          <el-input v-model="formData.resp" :clearable="true" placeholder="Please enter" />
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
  createAiRequestLog,
  updateAiRequestLog,
  findAiRequestLog
} from '@/api/aiRequestLog'

defineOptions({
    name: 'AiRequestLogForm'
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
            uid: 0,
            scene: '',
            model: '',
            prompts: '',
            body: '',
            resp: '',
        })
// Validation rules
const rule = reactive({
})

const elFormRef = ref()

// Initialization method
const init = async () => {
 // It is recommended to obtain the target data ID through the URL parameter and call the find method to perform the data operation, thereby determining whether the current page is create or update. The following is an example of using the ID as a URL parameter:
    if (route.query.id) {
      const res = await findAiRequestLog({ ID: route.query.id })
      if (res.code === 0) {
        formData.value = res.data.reaiRequestLog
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
               res = await createAiRequestLog(formData.value)
               break
             case 'update':
               res = await updateAiRequestLog(formData.value)
               break
             default:
               res = await createAiRequestLog(formData.value)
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
