<template>
  <div>
    <el-upload
      :action="`${path}/fileUploadAndDownload/upload`"
      :before-upload="checkFile"
      :on-error="uploadError"
      :on-success="uploadSuccess"
      :show-file-list="false"
      class="upload-btn"
    >
      <el-button type="primary">Upload</el-button>
    </el-upload>
  </div>
</template>

<script setup>

import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/pinia/modules/user'
import { isVideoMime, isImageMime, isDocumentMime } from '@/utils/image'

// Define component options
defineOptions({
  name: 'UploadCommon',
})

// Emit event on success
const emit = defineEmits(['on-success'])
// Base API path
const path = ref(import.meta.env.VITE_BASE_API)

// Use user store from Pinia
const userStore = useUserStore()
// Fullscreen loading state
const fullscreenLoading = ref(false)

// Check file before upload
const checkFile = (file) => {
  fullscreenLoading.value = true
  const isLt500K = file.size / 1024 / 1024 < 0.5 // 500K, @todo Should be configurable in the project
  const isLt5M = file.size / 1024 / 1024 < 5 // 5MB, @todo Should be configurable in the project
  const isVideo = isVideoMime(file.type)
  const isImage = isImageMime(file.type)
  const isDocument = isDocumentMime(file.type)
  let pass = true
  if (!isVideo && !isImage && !isDocument) {
    ElMessage.error('Uploaded files must be in pdf, word, excel formats for documents, jpg, png, svg, webp for images, and mp4, webm for videos!')
    fullscreenLoading.value = false
    pass = false
  }
  if (!isLt5M && isVideo) {
    ElMessage.error('Video file size must not exceed 5MB')
    fullscreenLoading.value = false
    pass = false
  }
  if (!isLt500K && isImage) {
    ElMessage.error('Uncompressed image file size must not exceed 500KB, please use compressed upload')
    fullscreenLoading.value = false
    pass = false
  }

  console.log('upload file check result: ', pass)

  return pass
}

// Handle upload success
const uploadSuccess = (res) => {
  const { data } = res
  if (data.file) {
    emit('on-success', data.file.url)
  }
}

// Handle upload error
const uploadError = () => {
  ElMessage({
    type: 'error',
    message: 'Upload failed'
  })
  fullscreenLoading.value = false
}

</script>