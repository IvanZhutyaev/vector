import { platformApi, type ApiSkill } from '../../services/api'
import type { PlatformContext } from './state'
import { errorMessage } from './errors'

export function createProfilesActions({ workspace, state }: PlatformContext) {
  const {
    error, availableSkills, executorReviews, mySkills, mySkillSelection, myProjects, mentorPilots,
    projectForm, legalFormSel, verificationInn, verificationPortfolio, companyVerification,
    executorDetail, mentorOptions, customerReliability,
  } = state

  async function loadExecutor(profileId: string) {
    try {
      const [profile, reviews] = await Promise.all([
        platformApi.getExecutorProfile(profileId),
        platformApi.listExecutorReviews(profileId),
      ])
      executorDetail.value = profile
      executorReviews.value = reviews
    } catch {
      executorDetail.value = null
      executorReviews.value = null
    }
  }

  async function loadExecutorData() {
    try {
      const list = await platformApi.listExecutors()
      mentorOptions.value = list.filter(e => e.id !== workspace.executorProfileId && e.level !== 'junior')
    } catch { mentorOptions.value = [] }
    try {
      const profile = await platformApi.getMyExecutorProfile()
      if (profile.id && !workspace.executorProfileId) workspace.executorProfileId = String(profile.id)
      if (profile.legal_form && !legalFormSel.value) legalFormSel.value = profile.legal_form
      if (profile.inn) verificationInn.value = profile.inn
      if (profile.portfolio_url) verificationPortfolio.value = profile.portfolio_url
    } catch {
      // Профиль исполнителя может отсутствовать у части аккаунтов.
    }
    try {
      const skills = await platformApi.getMySkills()
      mySkills.value = skills
      for (const skill of skills) mySkillSelection[skill.skill_id] = true
    } catch {
      mySkills.value = []
    }
    try {
      myProjects.value = await platformApi.listMyProjects()
    } catch {
      myProjects.value = []
    }
    try {
      mentorPilots.value = await platformApi.listMentorPilots()
    } catch {
      mentorPilots.value = []
    }
    try {
      if (!availableSkills.value.length) availableSkills.value = await platformApi.listSkills()
    } catch {
      availableSkills.value = []
    }
  }

  async function saveSkills() {
    error.value = ''
    try {
      const selected = mySkills.value
        .filter(skill => mySkillSelection[skill.skill_id])
        .map(skill => ({ skill_id: skill.skill_id, proficiency_level: 3 }))
      await platformApi.replaceMySkills(selected)
      mySkills.value = await platformApi.getMySkills()
      workspace.notify('Навыки сохранены')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось сохранить навыки.')
    }
  }

  function toggleCatalogSkill(skill: ApiSkill) {
    if (mySkillSelection[skill.skill_id]) {
      mySkillSelection[skill.skill_id] = false
      return
    }
    mySkillSelection[skill.skill_id] = true
    if (!mySkills.value.some(item => item.skill_id === skill.skill_id)) {
      mySkills.value.push({ skill_id: skill.skill_id, name: skill.name, category: skill.category, proficiency_level: 3, verified: false })
    }
  }

  async function addProject() {
    if (!projectForm.title.trim()) {
      error.value = 'Укажите название проекта.'
      return
    }
    error.value = ''
    try {
      await platformApi.createProject({
        title: projectForm.title.trim(),
        description: projectForm.description.trim(),
        technologies: projectForm.technologies.split(',').map(item => item.trim()).filter(Boolean),
        industry: projectForm.industry.trim(),
      })
      projectForm.title = ''
      projectForm.description = ''
      projectForm.technologies = ''
      projectForm.industry = ''
      myProjects.value = await platformApi.listMyProjects()
      workspace.notify('Проект добавлен в портфолио')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось добавить проект.')
    }
  }

  async function submitVerification() {
    error.value = ''
    try {
      await platformApi.submitExecutorVerification(
        legalFormSel.value || undefined,
        verificationInn.value || undefined,
        verificationPortfolio.value || undefined,
      )
      if (workspace.executorProfileId) await loadExecutor(workspace.executorProfileId)
      workspace.notify('Профиль отправлен на верификацию')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось отправить на верификацию.')
    }
  }

  async function loadCustomerReliability() {
    try {
      customerReliability.value = await platformApi.getCustomerReliability()
    } catch {
      customerReliability.value = null
    }
  }

  async function loadCompanyVerification() {
    if (!workspace.companyId) {
      companyVerification.value = null
      return
    }
    try {
      const company = (await platformApi.getCompany(workspace.companyId)) as Record<string, unknown>
      companyVerification.value = {
        inn: String(company.inn || ''),
        verification_status: String(company.verification_status || 'unverified'),
        verification_note: String(company.verification_note || ''),
      }
      if (company.inn && !workspace.profile.inn) workspace.profile.inn = String(company.inn)
    } catch {
      companyVerification.value = null
    }
  }

  async function saveProfile() {
    error.value = ''
    try {
      if (workspace.profile.role === 'developer') {
        const profilePayload = {
          headline: workspace.profile.specialty,
          description: workspace.profile.expertise,
          specialization: workspace.profile.specialty,
          experience_years: Number.parseInt(workspace.profile.experience.match(/\d+/)?.[0] || '0', 10),
          availability: 'available',
          legal_form: '',
          level: executorDetail.value?.level || 'specialist',
          mentor_id: executorDetail.value?.mentor_id || '',
        }
        // Профиля может не быть (регистрация оборвалась) — создаём, а не падаем с 404.
        if (!workspace.executorProfileId) {
          const created = await platformApi.createExecutorProfile(profilePayload)
          workspace.executorProfileId = String((created as Record<string, unknown>).id || '')
        }
        if (workspace.executorProfileId) {
          await platformApi.updateExecutorProfile(workspace.executorProfileId, profilePayload)
        }
      } else {
        // process/challenge/goal/businessType хранятся в business_context —
        // без них поля профиля не переживают перезаход на другое устройство.
        // При обновлении мержим с существующим контекстом: в нём могут быть
        // данные диагностики/сида (pain_points, goals, channels, products...),
        // а backend заменяет jsonb целиком — без merge они бы стёрлись.
        let existingContext: Record<string, unknown> = {}
        if (workspace.companyId) {
          const current = await platformApi.getMyCompany().catch(() => null)
          const ctx = (current as Record<string, unknown> | null)?.business_context
          if (ctx && typeof ctx === 'object') existingContext = ctx as Record<string, unknown>
        }
        const businessContext = {
          ...existingContext,
          business_type: workspace.profile.businessType,
          process: workspace.profile.process,
          challenge: workspace.profile.challenge,
          goal: workspace.profile.goal,
        }
        if (!workspace.companyId) {
          const company = await platformApi.createCompany({
            name: workspace.profile.company,
            industry: workspace.profile.industry,
            description: workspace.profile.description,
            inn: workspace.profile.inn || '',
            business_context: businessContext,
          })
          workspace.companyId = String((company as Record<string, unknown>).id || '')
        } else {
          await platformApi.updateCompany(workspace.companyId, {
            name: workspace.profile.company,
            industry: workspace.profile.industry,
            description: workspace.profile.description,
            inn: workspace.profile.inn || '',
            business_context: businessContext,
          })
        }
        await loadCompanyVerification()
      }
      workspace.notify('Профиль сохранён')
    } catch (err) {
      error.value = errorMessage(err, 'Не удалось сохранить профиль.')
    }
  }

  return {
    loadExecutor, loadExecutorData, saveSkills, toggleCatalogSkill, addProject, submitVerification,
    loadCustomerReliability, loadCompanyVerification, saveProfile,
  }
}
