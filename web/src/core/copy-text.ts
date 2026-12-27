import { t } from './i18n.ts'

function copyContainer(element: Element | null) {
  return element?.closest('[role="dialog"]') ?? document.body
}

// 只在异步核验期间监听。新弹窗一旦接管焦点，即使随后关闭也不能让旧回执再次生效。
export function watchCopyDialog(origin: Element | null, controller: AbortController) {
  const container = copyContainer(origin)
  document.addEventListener('focusin', () => {
    if (copyContainer(document.activeElement) !== container) controller.abort()
  }, { capture: true, signal: controller.signal })
}

export async function copyText(value: string, origin: Element | null = document.activeElement) {
  if (navigator.clipboard && window.isSecureContext) { await navigator.clipboard.writeText(value); return }
  const previousFocus = document.activeElement
  const container = copyContainer(origin)
  const failed = () => new Error(t('无法自动复制，请选中文字后手动复制。', 'Unable to copy automatically. Select the text and copy it manually.'))
  // Admin 的复制按钮在弹窗内。保留原焦点范围，异步回读期间打开的新弹窗不能接管本次复制。
  if (container !== copyContainer(previousFocus)) throw failed()
  const input = document.createElement('textarea')
  input.value = value; input.readOnly = true; input.tabIndex = -1
  input.setAttribute('aria-hidden', 'true')
  Object.assign(input.style, { position: 'fixed', left: '0', top: '0', width: '1px', height: '1px', opacity: '0', pointerEvents: 'none' })
  container.append(input)
  try {
    input.focus({ preventScroll: true })
    input.select()
    // textarea 会统一换行符，按实际值判断全选，避免 execCommand 复制别处的选区。
    if (document.activeElement !== input || input.selectionStart !== 0 || input.selectionEnd !== input.value.length ||
      !document.execCommand('copy')) throw failed()
  } finally {
    const restoreFocus = document.activeElement === input
    input.remove()
    if (restoreFocus && previousFocus instanceof HTMLElement && previousFocus.isConnected) previousFocus.focus({ preventScroll: true })
  }
}
