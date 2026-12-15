import { onMounted, ref } from 'vue'
import { usePlatformStore } from './platform'

// Include profile resolution in the initial wait, before loading role-specific data.
export function usePageLoad(load?: () => Promise<void>) {
  const platform = usePlatformStore()
  const pending = ref(true)
  let generation = 0
  async function reload() {
    const id = ++generation
    pending.value = true
    try {
      await platform.refreshMe()
      if (id !== generation) return
      if (load) await load()
      else await platform.loadWorkspace()
    } finally {
      if (id === generation) pending.value = false
    }
  }
  onMounted(reload)
  return { pending, reload }
}
