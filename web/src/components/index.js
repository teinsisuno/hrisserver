// Registrasi global: halaman tidak perlu menulis blok import komponen UI.
import EngineToggle from './EngineToggle.vue'
import UiActionButton from './UiActionButton.vue'
import UiAlert from './UiAlert.vue'
import UiAvatar from './UiAvatar.vue'
import UiBadge from './UiBadge.vue'
import UiButton from './UiButton.vue'
import UiCard from './UiCard.vue'
import UiConfirmDialog from './UiConfirmDialog.vue'
import UiDataTable from './UiDataTable.vue'
import UiEmptyState from './UiEmptyState.vue'
import UiField from './UiField.vue'
import UiFileInput from './UiFileInput.vue'
import UiIcon from './UiIcon.vue'
import UiModal from './UiModal.vue'
import UiPageHeader from './UiPageHeader.vue'
import UiPagination from './UiPagination.vue'
import UiSelect from './UiSelect.vue'
import UiStatCard from './UiStatCard.vue'
import UiStatusBadge from './UiStatusBadge.vue'
import UiStepper from './UiStepper.vue'
import UiTabs from './UiTabs.vue'
import UiTooltip from './UiTooltip.vue'
import WorkBaseTabs from './WorkBaseTabs.vue'

const components = {
  EngineToggle,
  UiActionButton,
  UiAlert,
  UiAvatar,
  UiBadge,
  UiButton,
  UiCard,
  UiConfirmDialog,
  UiDataTable,
  UiEmptyState,
  UiField,
  UiFileInput,
  UiIcon,
  UiModal,
  UiPageHeader,
  UiPagination,
  UiSelect,
  UiStatCard,
  UiStatusBadge,
  UiStepper,
  UiTabs,
  UiTooltip,
  WorkBaseTabs,
}

export function installUi(app) {
  for (const [name, component] of Object.entries(components)) {
    app.component(name, component)
  }
}
