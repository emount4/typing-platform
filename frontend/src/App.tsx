import { useEffect, useRef, useState } from 'react'
import './App.css'

type Fixture = { id: string; content: string }
type Result = { wpm_net: number; wpm_raw: number; accuracy: number; duration_ms: number; typed: number; correct: number; errors: number }
type Stage = 'idle' | 'connecting' | 'typing' | 'finishing' | 'done' | 'error'

function anonymousID() {
  let id = localStorage.getItem('typing.anon-id')
  if (!id) { id = crypto.randomUUID(); localStorage.setItem('typing.anon-id', id) }
  return id
}

function App() {
  const [stage, setStage] = useState<Stage>('idle')
  const [text, setText] = useState<Fixture | null>(null)
  const [input, setInput] = useState('')
  const [progress, setProgress] = useState({ position: 0, errors: 0 })
  const [result, setResult] = useState<Result | null>(null)
  const [saved, setSaved] = useState('')
  const [error, setError] = useState('')
  const [events, setEvents] = useState<string[]>([])
  const socket = useRef<WebSocket | null>(null)
  const timeout = useRef<ReturnType<typeof setTimeout> | null>(null)
  const batchTimer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const pending = useRef<{ char: string; t: number }[]>([])
  const seq = useRef(0)
  const origin = useRef(0)
  const lastTime = useRef(-1)
  const value = useRef('')
  const field = useRef<HTMLTextAreaElement>(null)
  const chars = Array.from(text?.content ?? '')

  useEffect(() => () => {
    socket.current?.close()
    if (timeout.current) clearTimeout(timeout.current)
    if (batchTimer.current) clearTimeout(batchTimer.current)
  }, [])

  function log(message: string) { setEvents(previous => [message, ...previous].slice(0, 12)) }
  function flush() {
    if (pending.current.length && socket.current?.readyState === WebSocket.OPEN) {
      socket.current.send(JSON.stringify({ type: 'keystroke.batch', seq: seq.current++, items: pending.current }))
      pending.current = []
    }
    if (batchTimer.current) clearTimeout(batchTimer.current)
    batchTimer.current = null
  }

  async function start() {
    socket.current?.close(); socket.current = null
    if (timeout.current) clearTimeout(timeout.current)
    if (batchTimer.current) clearTimeout(batchTimer.current)
    batchTimer.current = null
    setStage('connecting'); setError(''); setResult(null); setSaved(''); setInput(''); setText(null)
    setProgress({ position: 0, errors: 0 }); setEvents([])
    value.current = ''; pending.current = []; seq.current = 0; lastTime.current = -1
    try {
      const response = await fetch('/api/mock/text', { signal: AbortSignal.timeout(5000) })
      if (!response.ok) throw new Error('Моковый текст недоступен. Запустите Go в mock-режиме.')
      const fixture: Fixture = await response.json()
      setText(fixture)
      const ws = new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/ws`)
      socket.current = ws
      let receivedResult = false
      let receivedSaved = false
      timeout.current = setTimeout(() => {
        if (socket.current !== ws) return
        setError('Go не ответил на запуск сессии. Проверьте терминал сервиса.')
        setStage('error'); ws.close()
      }, 7000)
      ws.onopen = () => {
        ws.send(JSON.stringify({ type: 'auth', v: 1, token: null, anon_id: anonymousID() }))
        ws.send(JSON.stringify({ type: 'session.start', text_id: fixture.id, mode: 'solo' }))
        log('→ auth · session.start')
      }
      ws.onmessage = event => {
        if (socket.current !== ws) return
        const message = JSON.parse(event.data)
        if (message.type === 'session.started') {
          if (timeout.current) clearTimeout(timeout.current)
          origin.current = performance.now(); setStage('typing')
          log(`← session.started · ${message.text_length} символов`)
          requestAnimationFrame(() => field.current?.focus())
        } else if (message.type === 'session.progress') {
          setProgress({ position: message.position, errors: message.errors })
        } else if (message.type === 'session.result') {
          receivedResult = true; setResult(message)
          log('← session.result · метрики рассчитаны Go')
        } else if (message.type === 'session.saved') {
          receivedSaved = true; setSaved(message.run_id); setStage('done')
          if (timeout.current) clearTimeout(timeout.current)
          log(`← session.saved · ${message.run_id}`)
        } else if (message.type === 'error') {
          setError(`${message.code}: ${message.message ?? ''}`)
          if (message.fatal) { setStage('error'); ws.close() }
        }
      }
      ws.onerror = () => {
        if (socket.current !== ws) return
        setError('WebSocket недоступен. Проверьте Go на порту 8080.'); setStage('error')
      }
      ws.onclose = () => {
        if (socket.current !== ws) return
        if (timeout.current) clearTimeout(timeout.current)
        if (!receivedSaved) {
          setError(receivedResult ? 'Результат получен, но mock-сохранение не подтверждено.' : 'Соединение закрыто. Запустите Go и начните новый забег.')
          setStage('error')
        }
        log('Соединение закрыто')
      }
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'Ошибка подключения'); setStage('error')
    }
  }

  function type(char: string) {
    if (stage !== 'typing' || socket.current?.readyState !== WebSocket.OPEN) return
    const current = Array.from(value.current)
    if (char === 'Backspace') current.pop()
    else if (current.length < chars.length) current.push(char)
    else return
    value.current = current.join(''); setInput(value.current)
    const t = Math.max(lastTime.current + 1, Math.round(performance.now() - origin.current))
    lastTime.current = t
    pending.current.push({ char, t })
    if (pending.current.length >= 16) flush()
    else if (!batchTimer.current) batchTimer.current = setTimeout(flush, 150)
    if (current.length === chars.length) {
      flush()
      socket.current.send(JSON.stringify({ type: 'session.finish', t }))
      setStage('finishing')
      timeout.current = setTimeout(() => {
        setError('Нет подтверждения mock-сохранения. Попробуйте новый забег.')
        setStage('error'); socket.current?.close()
      }, 10000)
    }
  }

  const entered = Array.from(input)
  const percent = chars.length ? Math.round(progress.position / chars.length * 100) : 0
  const labels: Record<Stage, string> = { idle: 'Готов к подключению', connecting: 'Подключаемся…', typing: 'Соединение с Go установлено', finishing: 'Получаем результат…', done: 'Забег завершён', error: 'Нужна проверка подключения' }

  return <main>
    <header><a className="brand" href="/">typing<span> / local</span></a><span className="badge">MOCK · SOLO</span></header>
    <section className="intro"><p className="eyebrow">ЛОКАЛЬНЫЙ СТЕНД</p><h1>Просто начните печатать.</h1><p>Настоящий WebSocket и расчёты на Go. Моковый текст и сохранение без базы данных.</p></section>
    <section className="panel">
      <div className="toolbar"><span className={`status ${stage}`}><i />{labels[stage]}</span><button onClick={start} disabled={['connecting', 'typing', 'finishing'].includes(stage)}>{stage === 'idle' ? 'Начать забег' : 'Новый забег'}</button></div>
      {error && <p role="alert" className="error">{error}</p>}
      <div className="passage" aria-label="Текст для набора">{text ? chars.map((char, index) => <span key={index} className={`${index < entered.length ? entered[index] === char ? 'correct' : 'wrong' : ''} ${index === entered.length && stage === 'typing' ? 'cursor' : ''}`}>{char}</span>) : <span className="placeholder">Нажмите «Начать забег», чтобы получить текст из Go-сервиса.</span>}</div>
      <label htmlFor="typing-input">Ваш ввод</label>
      <textarea id="typing-input" ref={field} value={input} disabled={stage !== 'typing'} placeholder="Печатайте здесь после подключения…" spellCheck={false} autoComplete="off" autoCapitalize="off"
        onChange={() => {}} onPaste={event => event.preventDefault()} onDrop={event => event.preventDefault()}
        onKeyDown={event => {
          if (event.nativeEvent.isComposing || event.ctrlKey || event.metaKey || event.altKey) return
          if (event.key === 'Backspace' || Array.from(event.key).length === 1) { event.preventDefault(); type(event.key) }
        }} />
      <div className="progress"><div style={{ width: `${percent}%` }} /></div>
      <div className="footnote"><span>Go принял: {progress.position} / {chars.length} · ошибок: {progress.errors}</span><span>Backspace разрешён · вставка отключена</span></div>
    </section>
    {result && <section className="panel result" aria-live="polite"><h2>Результат от Go</h2><div className="metrics">
      <div><strong>{result.wpm_net.toFixed(1)}</strong><span>WPM net</span></div><div><strong>{result.wpm_raw.toFixed(1)}</strong><span>WPM raw</span></div><div><strong>{result.accuracy.toFixed(1)}%</strong><span>Точность</span></div><div><strong>{(result.duration_ms / 1000).toFixed(1)} с</strong><span>Время</span></div>
      </div><p>Набрано: {result.typed} · верно: {result.correct} · ошибок: {result.errors}</p><p className="save-status">{saved ? '✓ Mock подтвердил приём результата. В базу данные не записываются.' : 'Ожидаем подтверждение mock-сохранения…'}</p></section>}
    <details className="panel debug"><summary>События соединения</summary><pre>{events.length ? events.join('\n') : 'События появятся после начала забега.'}</pre></details>
    <footer>React → WebSocket → Go · Python, Postgres и Redis не нужны</footer>
  </main>
}

export default App
