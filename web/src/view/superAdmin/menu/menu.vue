<template>
  <div>
    <div class="gva-table-box">
      <div class="gva-btn-list">
        <el-button type="primary" icon="plus" @click="addMenu('0')">Added root menu</el-button>
      </div>


      <el-table :data="tableData" row-key="ID">
        <!-- Table column for the ID with a minimum width -->
        <el-table-column align="left" label="ID" min-width="100" prop="ID" />
        <!-- Table column for the display name, using a scoped slot to display the title from meta -->
        <el-table-column align="left" label="Display Name" min-width="120" prop="authorityName">
          <template #default="scope">
            <span>{{ scope.row.meta.title }}</span>
          </template>
        </el-table-column>
        <!-- Table column for the icon, using a scoped slot to display the icon component -->
        <el-table-column align="left" label="Icon" min-width="140" prop="authorityName">
          <template #default="scope">
            <div v-if="scope.row.meta.icon" class="icon-column">
              <el-icon>
                <component :is="scope.row.meta.icon" />
              </el-icon>
              <span>{{ scope.row.meta.icon }}</span>
            </div>
          </template>
        </el-table-column>
        <!-- Table column for the route name with an overflow tooltip -->
        <el-table-column align="left" label="Route Name" show-overflow-tooltip min-width="160" prop="name" />
        <!-- Table column for the route path with an overflow tooltip -->
        <el-table-column align="left" label="Route Path" show-overflow-tooltip min-width="160" prop="path" />
        <!-- Table column for the visibility status with a scoped slot to display "Hidden" or "Displayed" -->
        <el-table-column align="left" label="Hidden" min-width="100" prop="hidden">
          <template #default="scope">
            <span>{{ scope.row.hidden ? "Hidden" : "Displayed" }}</span>
          </template>
        </el-table-column>
        <!-- Table column for the parent node ID -->
        <el-table-column align="left" label="Parent Node" min-width="90" prop="parentId" />
        <!-- Table column for the sort order -->
        <el-table-column align="left" label="Sort Order" min-width="70" prop="sort" />
        <!-- Table column for the file path -->
        <el-table-column align="left" label="File Path" min-width="360" prop="component" />
        <!-- Fixed right column for actions with buttons for adding, editing, and deleting -->
        <el-table-column align="left" fixed="right" label="Actions" width="300">
          <template #default="scope">
            <el-button type="primary" link icon="plus" @click="addMenu(scope.row.ID)">Add Submenu</el-button>
            <el-button type="primary" link icon="edit" @click="editMenu(scope.row.ID)">Edit</el-button>
            <el-button type="primary" link icon="delete" @click="deleteMenu(scope.row.ID)">Delete</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>
    <el-dialog v-model="dialogFormVisible" :before-close="handleClose" :title="dialogTitle">
      <warning-bar title="New menu items require configuration of permissions within role management to be usable" />
      <el-form v-if="dialogFormVisible" ref="menuForm" :inline="true" :model="form" :rules="rules" label-position="top"
        label-width="85px">
        <!-- Route Name Form Item -->
        <el-form-item label="Route Name" prop="path" style="width:30%">
          <el-input v-model="form.name" autocomplete="off" placeholder="Unique English string" @change="changeName" />
        </el-form-item>

        <!-- Route Path Form Item with Checkbox -->
        <el-form-item prop="path" style="width:30%">
          <template #label>
            <span style="display: inline-flex;align-items: center;">
              <span>Route Path</span>
              <el-checkbox v-model="checkFlag" style="margin-left:12px;height: auto">Add Parameters</el-checkbox>
            </span>
          </template>
          <el-input v-model="form.path" :disabled="!checkFlag" autocomplete="off"
            placeholder="Recommend appending parameters only at the end" />
        </el-form-item>

        <!-- Hidden Status Form Item -->
        <el-form-item label="Hidden" style="width:30%">
          <el-select v-model="form.hidden" placeholder="Hidden in list?">
            <el-option :value="false" label="No" />
            <el-option :value="true" label="Yes" />
          </el-select>
        </el-form-item>

        <!-- Parent Node ID Form Item -->
        <el-form-item label="Parent Node ID" style="width:30%">
          <el-cascader v-model="form.parentId" style="width:100%" :disabled="!isEdit" :options="menuOption"
            :props="{ checkStrictly: true, label: 'title', value: 'ID', disabled: 'disabled', emitPath: false }"
            :show-all-levels="false" filterable />
        </el-form-item>

        <!-- File Path Form Item -->
        <el-form-item label="File Path" prop="component" style="width:60%">
          <el-input v-model="form.component" autocomplete="off"
            placeholder="Page: view/xxx/xx.vue, Plugin: plugin/xx/xx.vue" @blur="fmtComponent" />
          <span style="font-size:12px;margin-right:12px;">
            If the menu contains submenus, please create a router-view secondary route page or
          </span>
          <el-button style="margin-top:4px" @click="form.component = 'view/routerHolder.vue'">Click to set</el-button>
        </el-form-item>

        <!-- Display Name Form Item -->
        <el-form-item label="Display Name" prop="meta.title" style="width:30%">
          <el-input v-model="form.meta.title" autocomplete="off" />
        </el-form-item>

        <!-- Icon Form Item -->
        <el-form-item label="Icon" prop="meta.icon" style="width:30%">
          <icon :meta="form.meta" style="width:100%" />
        </el-form-item>

        <!-- Sort Order Form Item -->
        <el-form-item label="Sort Order" prop="sort" style="width:30%">
          <el-input v-model.number="form.sort" autocomplete="off" />
        </el-form-item>

        <!-- Active Menu Form Item with Tooltip -->
        <el-form-item prop="meta.activeName" style="width:30%">
          <template #label>
            <div>
              <span>Highlight Menu</span>
              <el-tooltip
                content="Note: When this route is reached, the specified name of the left menu will be active (lit up), can be left blank, if left blank it will be the route Name itself."
                placement="top" effect="light">
                <el-icon>
                  <QuestionFilled />
                </el-icon>
              </el-tooltip>
            </div>
          </template>
          <el-input v-model="form.meta.activeName" :placeholder="form.name" autocomplete="off" />
        </el-form-item>

        <!-- KeepAlive Form Item -->
        <el-form-item label="KeepAlive" prop="meta.keepAlive" style="width:30%">
          <el-select v-model="form.meta.keepAlive" style="width:100%" placeholder="Use keepAlive to cache the page?">
            <el-option :value="false" label="No" />
            <el-option :value="true" label="Yes" />
          </el-select>
        </el-form-item>

        <!-- CloseTab Form Item -->
        <el-form-item label="CloseTab" prop="meta.closeTab" style="width:30%">
          <el-select v-model="form.meta.closeTab" style="width:100%" placeholder="Automatically close tab?">
            <el-option :value="false" label="No" />
            <el-option :value="true" label="Yes" />
          </el-select>
        </el-form-item>

        <!-- Default Menu Form Item with Tooltip -->
        <el-form-item style="width:30%">
          <template #label>
            <div>
              <span>Is it a base page?</span>
              <el-tooltip
                content="If this is selected as 'Yes', the left menu and top information will not be displayed."
                placement="top" effect="light">
                <el-icon>
                  <QuestionFilled />
                </el-icon>
              </el-tooltip>
            </div>
          </template>
          <el-select v-model="form.meta.defaultMenu" style="width:100%" placeholder="Is it a base page?">
            <el-option :value="false" label="No" />
            <el-option :value="true" label="Yes" />
          </el-select>
        </el-form-item>
      </el-form>
      <div>
        <!-- Button for adding new menu parameters -->
        <div class="flex items-center gap-2">
          <el-button type="primary" icon="edit" @click="addParameter(form)">Add New Menu Parameter</el-button>
        </div>

        <!-- Table for listing form parameters with options to select parameter type, key, value, and delete them -->
        <el-table :data="form.parameters" style="width: 100%;margin-top: 12px;">
          <el-table-column align="left" prop="type" label="Parameter Type" width="180">
            <template #default="scope">
              <el-select v-model="scope.row.type" placeholder="Please Select">
                <el-option key="query" value="query" label="Query" />
                <el-option key="params" value="params" label="Params" />
              </el-select>
            </template>
          </el-table-column>
          <el-table-column align="left" prop="key" label="Parameter Key" width="180">
            <template #default="scope">
              <div>
                <el-input v-model="scope.row.key" />
              </div>
            </template>
          </el-table-column>
          <el-table-column align="left" prop="value" label="Parameter Value">
            <template #default="scope">
              <div>
                <el-input v-model="scope.row.value" />
              </div>
            </template>
          </el-table-column>
          <el-table-column align="left">
            <template #default="scope">
              <div>
                <el-button type="danger" icon="delete"
                  @click="deleteParameter(form.parameters, scope.$index)">Delete</el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>

        <!-- Button for adding new controllable buttons -->
        <div class="flex items-center gap-2 mt-3">
          <el-button type="primary" icon="edit" @click="addBtn(form)">Add New Controllable Button</el-button>
        </div>

        <!-- Table for listing menu buttons with options to set button name, description, and delete them -->
        <el-table :data="form.menuBtn" style="width: 100%;margin-top: 12px;">
          <el-table-column align="left" prop="name" label="Button Name" width="180">
            <template #default="scope">
              <div>
                <el-input v-model="scope.row.name" />
              </div>
            </template>
          </el-table-column>
          <el-table-column align="left" prop="desc" label="Description" width="180">
            <template #default="scope">
              <div>
                <el-input v-model="scope.row.desc" />
              </div>
            </template>
          </el-table-column>
          <el-table-column align="left">
            <template #default="scope">
              <div>
                <el-button type="danger" icon="delete" @click="deleteBtn(form.menuBtn, scope.$index)">Delete</el-button>
              </div>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="closeDialog">Confirm</el-button>
          <el-button type="primary" @click="enterDialog">Confirm</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import {
  updateBaseMenu,
  getMenuList,
  addBaseMenu,
  deleteBaseMenu,
  getBaseMenuById
} from '@/api/menu'
import icon from '@/view/superAdmin/menu/icon.vue'
import WarningBar from '@/components/warningBar/warningBar.vue'
import { canRemoveAuthorityBtnApi } from '@/api/authorityBtn'
import { reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { QuestionFilled, VideoCameraFilled } from '@element-plus/icons-vue'

import { toDoc } from '@/utils/doc'

defineOptions({
  name: 'Menus',
})

// Reactive validation rules for the menu form
const rules = reactive({
  path: [{ required: true, message: 'Please enter the menu path', trigger: 'blur' }],
  component: [{ required: true, message: 'Please enter the file path', trigger: 'blur' }],
  'meta.title': [{ required: true, message: 'Please enter the menu display name', trigger: 'blur' }]
})

const page = ref(1)
const total = ref(0)
const pageSize = ref(999)
const tableData = ref([])
const searchInfo = ref({})

// Function to fetch and set the menu table data
const getTableData = async () => {
  const table = await getMenuList({ page: page.value, pageSize: pageSize.value, ...searchInfo.value })
  if (table.code === 0) {
    tableData.value = table.data.list
    total.value = table.data.total
    page.value = table.data.page
    pageSize.value = table.data.pageSize
  }
}

getTableData()

// Function to add a new parameter to the menu form
const addParameter = (form) => {
  if (!form.parameters) {
    form.parameters = []
  }
  form.parameters.push({
    type: 'query',
    key: '',
    value: ''
  })
}

const fmtComponent = () => {
  form.value.component = form.value.component.replace(/\\/g, '/')
}

// Function to delete a parameter from the menu form
const deleteParameter = (parameters, index) => {
  parameters.splice(index, 1)
}

// Function to add a new controllable button to the menu form
const addBtn = (form) => {
  if (!form.menuBtn) {
    form.menuBtn = []
  }
  form.menuBtn.push({
    name: '',
    desc: '',
  })
}
// Function to delete a controllable button from the menu form
const deleteBtn = async (btns, index) => {
  const btn = btns[index]
  if (btn.ID === 0) {
    btns.splice(index, 1)
    return
  }
  const res = await canRemoveAuthorityBtnApi({ id: btn.ID })
  if (res.code === 0) {
    btns.splice(index, 1)
  }
}

const form = ref({
  ID: 0,
  path: '',
  name: '',
  hidden: false,
  parentId: '',
  component: '',
  meta: {
    activeName: '',
    title: '',
    icon: '',
    defaultMenu: false,
    closeTab: false,
    keepAlive: false
  },
  parameters: [],
  menuBtn: []
})
const changeName = () => {
  form.value.path = form.value.name
}

const handleClose = (done) => {
  initForm()
  done()
}
// Delete a menu item after confirming with the user
const deleteMenu = (ID) => {
  // Show a confirmation dialog
  ElMessageBox.confirm(
    'This operation will permanently delete this menu for all roles. Are you sure you want to continue?',
    'prompt',
    {
      confirmButtonText: 'Sure',
      cancelButtonText: 'Cancel',
      type: 'warning'
    }
  )
    .then(async () => {
      // If confirmed, delete the menu
      const res = await deleteBaseMenu({ ID });
      if (res.code === 0) {
        // Show success message
        ElMessage({
          type: 'success',
          message: 'Successfully deleted!'
        });
        // Adjust page if it's the last item on the page
        if (tableData.value.length === 1 && page.value > 1) {
          page.value--;
        }
        // Refresh the table data
        getTableData();
      }
    })
    .catch(() => {
      // If canceled, show cancel message
      ElMessage({
        type: 'info',
        message: 'Deletion canceled'
      });
    });
};

// Initialize form data for the modal
const initForm = () => {
  // Reset the check flag and form fields
  checkFlag.value = false;
  menuForm.value.resetFields();
  // Reset the form to its initial state
  form.value = {
    ID: 0,
    path: '',
    name: '',
    hidden: false,
    parentId: '',
    component: '',
    meta: {
      title: '',
      icon: '',
      defaultMenu: false,
      closeTab: false,
      keepAlive: false
    }
  };
};

// Reference to the menu form for validation purposes
const menuForm = ref(null);

// Reactive flag to check if modifications are allowed
const checkFlag = ref(false);

// Reactive reference to control the visibility of the dialog form
const dialogFormVisible = ref(false);

// Function to close the dialog and reset the form
const closeDialog = () => {
  // Initialize form and hide the dialog
  initForm();
  dialogFormVisible.value = false;
};

// Function to handle the form submission for adding or editing a menu item
const enterDialog = async () => {
  // Validate the form
  menuForm.value.validate(async valid => {
    if (valid) {
      // If valid, perform the add or update operation
      let res;
      if (isEdit.value) {
        res = await updateBaseMenu(form.value);
      } else {
        res = await addBaseMenu(form.value);
      }
      if (res.code === 0) {
        // Show success message
        ElMessage({
          type: 'success',
          message: isEdit.value ? 'Edit successful' : 'Add successful!'
        });
        // Refresh the table data
        getTableData();
      }
      // Initialize form and close the dialog
      initForm();
      dialogFormVisible.value = false;
    }
  });
};

// Reactive reference to the menu options for cascader selection
const menuOption = ref([{
  ID: '0',
  title: 'Root Menu'
}]);

// Function to set the menu options for cascader selection
const setOptions = () => {
  // Initialize the menu options
  menuOption.value = [{
    ID: '0',
    title: 'Root Menu'
  }];
  // Recursively set the menu options based on the table data
  setMenuOptions(tableData.value, menuOption.value, false);
};

// Recursive function to set up the menu options for cascader selection
const setMenuOptions = (menuData, optionsData, disabled) => {
  menuData &&
    menuData.forEach(item => {
      if (item.children && item.children.length) {
        const option = {
          title: item.meta.title,
          ID: String(item.ID),
          disabled: disabled || item.ID === form.value.ID,
          children: []
        }
        setMenuOptions(
          item.children,
          option.children,
          disabled || item.ID === form.value.ID
        )
        optionsData.push(option)
      } else {
        const option = {
          title: item.meta.title,
          ID: String(item.ID),
          disabled: disabled || item.ID === form.value.ID
        }
        optionsData.push(option)
      }
    })
};

// Reactive flag to determine if the current operation is an edit
const isEdit = ref(false);

// Reactive reference to the dialog title
const dialogTitle = ref('Add Menu');

// Function to add a new menu, treating '0' as the root menu
const addMenu = (id) => {
  // Set the dialog title, initialize form fields, and open the dialog
  dialogTitle.value = 'Add Menu';
  form.value.parentId = String(id);
  isEdit.value = false;
  setOptions();
  dialogFormVisible.value = true;
};

// Function to edit an existing menu
const editMenu = async (id) => {
  // Set the dialog title, load menu data, and open the dialog for editing
  dialogTitle.value = 'Edit Menu';
  const res = await getBaseMenuById({ id });
  form.value = res.data.menu;
  isEdit.value = true;
  setOptions();
  dialogFormVisible.value = true;
};
</script>

<style scoped lang="scss">
.warning {
  color: #dc143c;
}

.icon-column {
  display: flex;
  align-items: center;

  .el-icon {
    margin-right: 8px;
  }
}
</style>
