export function getActionColor(action: string) {
  const colors: Record<string, string> = {
    CREATE_TASK: 'bg-green-500',
    UPDATE_STATUS: 'bg-blue-500',
    EDIT_TASK: 'bg-yellow-500',
    DELETE_TASK: 'bg-red-500'
  }
  return colors[action] || 'bg-gray-400'
}