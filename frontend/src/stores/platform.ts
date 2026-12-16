import { defineStore } from 'pinia'
import { router } from '../router'
import { useWorkspaceStore } from './workspace'
import { createPlatformState } from './platform/state'
import { createWorkspaceActions } from './platform/workspace'
import { createDiagnosticsActions } from './platform/diagnostics'
import { createPublishActions } from './platform/publish'
import { createProposalsActions } from './platform/proposals'
import { createPilotsActions } from './platform/pilots'
import { createProfilesActions } from './platform/profiles'
import { createAdminActions } from './platform/admin'

export const usePlatformStore = defineStore('platform', () => {
  const workspace = useWorkspaceStore()
  const state = createPlatformState(workspace)
  const context = { workspace, state }
  const navigate = (path: string) => { void router.push(path) }
  const queries = createWorkspaceActions(context)
  const pilots = createPilotsActions(context, queries.loadWorkspace)

  return {
    ...state,
    ...queries,
    ...pilots,
    ...createDiagnosticsActions(context, navigate),
    ...createPublishActions(context, queries.loadWorkspace, navigate),
    ...createProposalsActions(context, queries.loadWorkspace, pilots.loadPilot),
    ...createProfilesActions(context),
    ...createAdminActions(context),
  }
})
