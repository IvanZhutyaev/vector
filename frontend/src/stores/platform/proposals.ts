import { platformApi } from '../../services/api'
import type { Proposal } from '../workspace'
import { money } from '../../utils/labels'
import type { PlatformContext } from './state'
import { errorMessage } from './errors'

export function createProposalsActions(
  { workspace, state }: PlatformContext,
  loadWorkspace: () => Promise<void>,
  loadPilot: (taskId: string) => Promise<void>,
) {
  const {
    error, matchExplanations, explainingMatch, matchChatMatchId, matchMessages, matchChatLoading,
    matchChatSending,
  } = state

  function currentRequestOf(requestId: string) {
    return workspace.requests.find(r => r.id === requestId)
  }

  async function selectProposal(proposal: Proposal, requestId: string) {
    const request = currentRequestOf(requestId)
    if (!request || proposal.status !== 'accepted') return
    const terms = proposal.offer ? money(proposal.offer.amount,request.currency) + ' до ' + new Date(proposal.offer.deadline).toLocaleString('ru-RU') : 'без фиксированного предложения'
    if (!confirm('Выбрать исполнителя ' + workspace.developerFor(proposal.developerId).name + ' (' + terms + ')? Остальные отклики будут закрыты.')) return
    error.value = ''
    try {
      await platformApi.assignExecutor(request.id, proposal.matchId, proposal.offer?.revision ?? 0)
      await loadWorkspace()
      await loadPilot(request.id)
      workspace.notify('Исполнитель выбран. Теперь можно запустить пилот в карточке запроса.')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось назначить исполнителя.')
    }
  }

  async function applyToTask(taskId: string) {
    error.value = ''
    try {
      await platformApi.applyToTask(taskId)
      await loadWorkspace()
      workspace.notify('Отклик отправлен заказчику')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось отправить отклик.')
    }
  }

  async function respondToInvitation(requestId: string, decision: 'accept' | 'decline') {
    const proposal = workspace.proposals.find(item => item.requestId === requestId && item.developerId === 'self')
    if (!proposal) return
    error.value = ''
    try {
      await platformApi.respondToMatch(proposal.matchId, decision)
      await loadWorkspace()
      workspace.notify(decision === 'accept' ? 'Приглашение принято' : 'Приглашение отклонено')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось ответить на приглашение.')
    }
  }

  let chatSequence = 0
  async function openMatchChat(matchId: string) {
    if (matchId !== matchChatMatchId.value) matchMessages.value = []
    matchChatMatchId.value = matchId
    await refreshMatchChat()
  }

  async function refreshMatchChat() {
    const id = matchChatMatchId.value
    if (!id) return
    const sequence = ++chatSequence
    matchChatLoading.value = true
    try {
      const messages = await platformApi.listMatchMessages(id)
      if (sequence === chatSequence) matchMessages.value = messages
    } catch (err) {
      if (sequence === chatSequence) error.value = errorMessage(err, 'Не удалось загрузить переписку.')
    } finally {
      if (sequence === chatSequence) matchChatLoading.value = false
    }
  }

  async function sendMatchChat(content: string) {
    const id = matchChatMatchId.value
    const text = content.trim()
    if (!id || !text || matchChatSending.value) return false
    matchChatSending.value = true
    error.value = ''
    try {
      const message = await platformApi.sendMatchMessage(id, text)
      if (id === matchChatMatchId.value) {
        ++chatSequence
        matchChatLoading.value = false
        if (!matchMessages.value.some(m => m.id === message.id)) matchMessages.value.push(message)
      }
      return true
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось отправить сообщение.')
      return false
    } finally {
      matchChatSending.value = false
    }
  }

  async function closeMatchChat() {
    ++chatSequence
    matchChatMatchId.value = ''
    matchChatLoading.value = false
    matchMessages.value = []
  }

  async function explainProposal(matchId: string) {
    if (!matchId || matchExplanations.value[matchId]) return
    explainingMatch.value = matchId
    error.value = ''
    try {
      const result = await platformApi.explainMatch(matchId)
      matchExplanations.value[matchId] = { text: result.explanation, demo: !!result.demo }
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось получить объяснение.')
    } finally {
      explainingMatch.value = ''
    }
  }

  return {
    selectProposal, applyToTask, respondToInvitation, openMatchChat, refreshMatchChat,
    sendMatchChat, closeMatchChat, explainProposal,
  }
}
