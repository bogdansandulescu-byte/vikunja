import {describe, it, expect, vi, beforeEach} from 'vitest'
import {ref} from 'vue'
import {mount} from '@vue/test-utils'
import {createI18n} from 'vue-i18n'
import ListProjects from './ListProjects.vue'

const projectsArray = vi.hoisted(() => ({value: [] as {id: number, is_archived: boolean}[]}))

vi.mock('@/composables/useProjects', () => ({
	useProjects: () => ({
		get projectsArray() { return projectsArray.value },
		isLoading: false,
	}),
}))
vi.mock('@/composables/useTitle', () => ({useTitle: vi.fn()}))
vi.mock('@/composables/useDelayedLoading', () => ({useDelayedLoading: () => ref(false)}))

function projects(archived: number, active = 1) {
	return [
		...Array.from({length: active}, (_, i) => ({id: i + 1, is_archived: false})),
		...Array.from({length: archived}, (_, i) => ({id: active + i + 1, is_archived: true})),
	]
}

function mountList() {
	const i18n = createI18n({
		legacy: false,
		locale: 'en',
		messages: {en: {
			project: {showArchived: 'Show archived', title: 'Projects', create: {header: 'New project'}},
			filters: {create: {title: 'New saved filter'}},
		}},
	})
	return mount(ListProjects, {
		global: {
			plugins: [i18n],
			directives: {cy: {}},
			stubs: {
				FancyCheckbox: {template: '<label class="fancy-checkbox"><slot /></label>'},
				ProjectCardGrid: true,
				XButton: true,
			},
		},
	})
}

describe('ListProjects', () => {
	beforeEach(() => {
		localStorage.clear()
	})

	it('shows the archived project count next to "Show archived"', () => {
		projectsArray.value = projects(2)
		const wrapper = mountList()

		expect(wrapper.find('.fancy-checkbox').text()).toBe('Show archived (2)')
	})

	it('caps the archived count at 99+', () => {
		projectsArray.value = projects(100)
		const wrapper = mountList()

		expect(wrapper.find('.fancy-checkbox').text()).toBe('Show archived (99+)')
	})
})
