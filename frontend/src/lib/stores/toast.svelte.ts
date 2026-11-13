export type ToastKind = 'info' | 'success' | 'error' | 'warning'

export interface ToastItem {
  id: number
  kind: ToastKind
  message: string
}

class ToastStore {
  items = $state<ToastItem[]>([])
  private nextID = 1

  show(message: string, kind: ToastKind = 'info', duration = 3200) {
    const id = this.nextID++
    this.items = [...this.items, { id, kind, message }]
    window.setTimeout(() => this.dismiss(id), duration)
  }

  success(message: string) {
    this.show(message, 'success')
  }

  error(message: string) {
    this.show(message, 'error', 4200)
  }

  dismiss(id: number) {
    this.items = this.items.filter((item) => item.id !== id)
  }
}

export const toast = new ToastStore()
