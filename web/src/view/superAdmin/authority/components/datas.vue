<template>
  <div>
    <warning-bar
      title="This feature is only used for creating roles and many-to-many relationship tables for roles. The actual use must be combined with the table to implement the business, for details, please refer to the sample code (customer example). This feature is not recommended for use, it is recommended to use the [Organization Management Feature] in the plugin market to manage resource permissions."
      href="https://plugin.gin-vue-admin.com/#/layout/newPluginInfo?id=36" 
    />
    <div class="sticky top-0.5 z-10 bg-white my-4">
      <el-button
        class="float-left"
        type="primary"
        @click="selectAll"
      >Select All</el-button>
      <el-button
        class="float-left"
        type="primary"
        @click="selectSelf"
      >Current Role</el-button>
      <el-button
        class="float-left"
        type="primary"
        @click="selectSelfAndChildren"
      >Current Role and Subordinates</el-button>
      <el-button
        class="float-right"
        type="primary"
        @click="confirmAuth"
      >Confirm</el-button>
    </div>
    <div class="clear-both pt-4">
      <el-checkbox-group
        v-model="dataAuthorityId"
        @change="selectAuthority"
      >
        <el-checkbox
          v-for="(item,key) in authorities"
          :key="key"
          :label="item"
        >{{ item.authorityName }}</el-checkbox>
      </el-checkbox-group>
    </div>
  </div>
</template>

<script setup>
import { setDataAuthority } from '@/api/authority'
import WarningBar from '@/components/warningBar/warningBar.vue'
import { ref } from 'vue'
import { ElMessage } from 'element-plus'

defineOptions({
  name: 'Datas'
})

const props = defineProps({
  row: {
    default: function() {
      return {}
    },
    type: Object
  },
  authority: {
    default: function() {
      return []
    },
    type: Array
  }
})

const authorities = ref([])
const needConfirm = ref(false)
// Flatten the roles
const flattenAuthorities = (authoritiesData) => {
  authoritiesData && authoritiesData.forEach(item => {
    const obj = {}
    obj.authorityId = item.authorityId
    obj.authorityName = item.authorityName
    authorities.value.push(obj)
    if (item.children && item.children.length) {
      flattenAuthorities(item.children)
    }
  })
}

const dataAuthorityId = ref([])
const init = () => {
  flattenAuthorities(props.authority)
  props.row.dataAuthorityId && props.row.dataAuthorityId.forEach(item => {
    const obj = authorities.value && authorities.value.find(au => au.authorityId === item.authorityId)
    dataAuthorityId.value.push(obj)
  })
}

init()

// Unified method for intercepting switches exposed to the outside layer
const confirmAuth = async() => {
  const res = await setDataAuthority(props.row)
  if (res.code === 0) {
    ElMessage({ type: 'success', message: 'Resource settings successful' })
  }
}

const selectAll = () => {
  dataAuthorityId.value = [...authorities.value]
  emit('changeRow', 'dataAuthorityId', dataAuthorityId.value)
  needConfirm.value = true
}
const selectSelf = () => {
  dataAuthorityId.value = authorities.value.filter(item => item.authorityId === props.row.authorityId)
  emit('changeRow', 'dataAuthorityId', dataAuthorityId.value)
  needConfirm.value = true
}
const selectSelfAndChildren = () => {
  const arrBox = []
  getAuthoritiesChildrenIds(props.row, arrBox)
  dataAuthorityId.value = authorities.value.filter(item => arrBox.includes(item.authorityId))
  emit('changeRow', 'dataAuthorityId', dataAuthorityId.value)
  needConfirm.value = true
}
const getAuthoritiesChildrenIds = (row, arrBox) => {
  arrBox.push(row.authorityId)
  row.children && row.children.forEach(item => {
    getAuthoritiesChildrenIds(item, arrBox)
  })
}
// Selection
const selectAuthority = () => {
  emit('changeRow', 'dataAuthorityId', dataAuthorityId.value)
  needConfirm.value = true
}

defineExpose({
  confirmAuth,
  needConfirm
})

</script>