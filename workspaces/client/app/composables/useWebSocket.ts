type MessageHandler<T> = (msg: T) => void

export function useWebSocket<TRecv extends { type: string }, TSend extends { type: string } = { type: string }>() {
  const config = useRuntimeConfig()

  let ws: WebSocket | null = null
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null
  const handlers = new Map<string, Set<MessageHandler<TRecv>>>()

  const isConnected = ref(false)
  let currentSessionId: string | null = null

  function resolveWebSocketUrl(sessionId: string): string {
    const pageUrl = new URL(window.location.href)
    const protocol = pageUrl.protocol === 'https:' ? 'wss:' : 'ws:'
    const configured = (config.public.wsUrl || '').trim()

    let target: URL
    if (configured) {
      target = new URL(
        configured.startsWith('ws://') || configured.startsWith('wss://')
          ? configured
          : `${protocol}//${configured}`,
      )
    } else {
      // Nuxt dev runs on :3000 while backend websocket is on :8080.
      const host = pageUrl.port === '3000' ? `${pageUrl.hostname}:8080` : pageUrl.host
      target = new URL(`${protocol}//${host}`)
    }

    target.pathname = '/ws'
    target.search = ''
    target.searchParams.set('session_id', sessionId)
    return target.toString()
  }

  function connect(sessionId: string) {
    if (ws) disconnect()
    currentSessionId = sessionId

    ws = new WebSocket(resolveWebSocketUrl(sessionId))

    ws.onopen = () => {
      isConnected.value = true
      if (reconnectTimer) {
        clearTimeout(reconnectTimer)
        reconnectTimer = null
      }
    }

    ws.onclose = () => {
      isConnected.value = false
      if (currentSessionId) {
        scheduleReconnect()
      }
    }

    ws.onerror = () => {
      ws?.close()
    }

    ws.onmessage = (event) => {
      try {
        const msg: TRecv = JSON.parse(event.data)
        const typeHandlers = handlers.get(msg.type)
        if (typeHandlers) {
          typeHandlers.forEach(handler => handler(msg))
        }
        const allHandlers = handlers.get('*')
        if (allHandlers) {
          allHandlers.forEach(handler => handler(msg))
        }
      } catch (e) {
        console.error('Failed to parse WS message:', e)
      }
    }
  }

  function disconnect() {
    currentSessionId = null
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    if (ws) {
      ws.onclose = null
      ws.close()
      ws = null
    }
    isConnected.value = false
  }

  function send(msg: TSend) {
    if (ws?.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify(msg))
    }
  }

  function on(type: string, handler: MessageHandler<TRecv>) {
    if (!handlers.has(type)) handlers.set(type, new Set())
    handlers.get(type)!.add(handler)
  }

  function off(type: string, handler: MessageHandler<TRecv>) {
    handlers.get(type)?.delete(handler)
  }

  function stopReconnect() {
    currentSessionId = null
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
  }

  function scheduleReconnect() {
    if (reconnectTimer) return
    reconnectTimer = setTimeout(() => {
      reconnectTimer = null
      if (currentSessionId) connect(currentSessionId)
    }, 3000)
  }

  if (getCurrentInstance()) {
    onBeforeUnmount(() => {
      disconnect()
    })
  }

  return { isConnected: readonly(isConnected), connect, disconnect, send, on, off, stopReconnect }
}
