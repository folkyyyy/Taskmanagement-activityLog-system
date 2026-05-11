import { describe, it, expect } from 'vitest'
import { getActionColor } from './getColor'

describe('getActionColor', () => {
  it('should return bg-green-500 for CREATE_TASK', () => {
    expect(getActionColor('CREATE_TASK')).toBe('bg-green-500')
  })

  it('should return bg-blue-500 for UPDATE_STATUS', () => {
    expect(getActionColor('UPDATE_STATUS')).toBe('bg-blue-500')
  })

  it('should return bg-yellow-500 for EDIT_TASK', () => {
    expect(getActionColor('EDIT_TASK')).toBe('bg-yellow-500')
  })

  it('should return bg-red-500 for DELETE_TASK', () => {
    expect(getActionColor('DELETE_TASK')).toBe('bg-red-500')
  })

  it('should return bg-gray-400 for unknown actions', () => {
    expect(getActionColor('UNKNOWN_ACTION')).toBe('bg-gray-400')
  })
})
