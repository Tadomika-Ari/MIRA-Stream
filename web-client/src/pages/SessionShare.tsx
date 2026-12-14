import { useCallback, useEffect, useMemo, useRef, useState, type FormEvent } from 'react'
import { useNavigate, useParams, useSearchParams } from 'react-router-dom'
import VideoSurface, { type PlaybackAction, type PlyrController } from '../components/VideoSurface'
import type { UserProfile } from '../components/UserSelection'
import { getApiBase } from '../lib/api'

type Episode = { title: string; path: string; series: string }
type LibraryItem = { name?: string; Name?: string; pathepisode?: string[]; PathEpisode?: string[] }
type RoomInfo = { Id?: number; id?: number; RoomName?: string; roomname?: string; Owner?: string; MaxPlace?: number }
type ConnectionStatus = 'connecting' | 'connected' | 'disconnected' | 'error'

function readProfile(): UserProfile | null {
  try {
    return JSON.parse(sessionStorage.getItem('mira-stream-selected-user') || 'null')
  } catch {
    return null
  }
}

function buildSessionApiBase(host: string, port: string) {
  const trimmedHost = host.trim()
  if (!trimmedHost) return getApiBase()

  const protocol = window.location.protocol === 'https:' ? 'https:' : 'http:'
  const address = /^https?:\/\//i.test(trimmedHost) ? trimmedHost : `${protocol}//${trimmedHost}`
  const url = new URL(address)
  const trimmedPort = port.trim()
  if (trimmedPort) {
    if (!/^\d+$/.test(trimmedPort) || Number(trimmedPort) < 1 || Number(trimmedPort) > 65535) {
      throw new Error('Le port doit être un nombre compris entre 1 et 65535.')
    }
    url.port = trimmedPort
  }
  return url.toString().replace(/\/$/, '')
}

function getEpisodes(items: LibraryItem[]): Episode[] {
  return items.flatMap((item) => {
    const series = item.name ?? item.Name ?? 'Sans titre'
    const paths = item.pathepisode ?? item.PathEpisode ?? []
    return paths.map((path) => ({ title: path.split('/').pop() || path, path, series }))
  })
}

export default function SessionShare() {
  const navigate = useNavigate()
  const { roomId } = useParams()
  const [searchParams, setSearchParams] = useSearchParams()
  const profile = useMemo(readProfile, [])
  const [library, setLibrary] = useState<LibraryItem[]>([])
  const [roomName, setRoomName] = useState('')
  const [maxPlace, setMaxPlace] = useState(2)
  const [joinId, setJoinId] = useState('')
  const [sessionHost, setSessionHost] = useState(() => sessionStorage.getItem('mira-stream-session-host') || '')
  const [sessionPort, setSessionPort] = useState(() => sessionStorage.getItem('mira-stream-session-port') || '')
  const [activeSessionHost, setActiveSessionHost] = useState(() => sessionStorage.getItem('mira-stream-session-host') || '')
  const [activeSessionPort, setActiveSessionPort] = useState(() => sessionStorage.getItem('mira-stream-session-port') || '')
  const [loadingLibrary, setLoadingLibrary] = useState(true)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [status, setStatus] = useState<ConnectionStatus>('connecting')
  const [roomInfo, setRoomInfo] = useState<RoomInfo | null>(null)
  const socketRef = useRef<WebSocket | null>(null)
  const socketTimeoutRef = useRef<ReturnType<typeof setTimeout> | null>(null)
  const playerRef = useRef<PlyrController | null>(null)
  const applyingRemote = useRef(false)
  const syncTimer = useRef<ReturnType<typeof setTimeout> | null>(null)

  const episodes = useMemo(() => getEpisodes(library), [library])
  const selectedFile = searchParams.get('file') || ''
  const sessionApiBase = useMemo(() => buildSessionApiBase(activeSessionHost, activeSessionPort), [activeSessionHost, activeSessionPort])
  const videoSrc = selectedFile ? `${sessionApiBase}/api/video/${encodeURIComponent(selectedFile)}` : ''

  useEffect(() => {
    let active = true
    fetch(`${sessionApiBase}/biblio`)
      .then((response) => {
        if (!response.ok) throw new Error(`HTTP ${response.status}`)
        return response.json()
      })
      .then((data) => {
        if (active) setLibrary(Array.isArray(data) ? data : [])
      })
      .catch(() => {
        if (active) setError('La bibliothèque est indisponible. Vous pourrez tout de même rejoindre un salon.')
      })
      .finally(() => {
        if (active) setLoadingLibrary(false)
      })
    return () => { active = false }
  }, [sessionApiBase])

  useEffect(() => {
    if (!roomId) {
      setRoomInfo(null)
      return
    }
    let active = true
    setStatus('connecting')
    setError('')
    const socket = new WebSocket(`${sessionApiBase.replace(/^https:/i, 'wss:').replace(/^http:/i, 'ws:')}/api/sessionshare/${encodeURIComponent(roomId)}/control`)
    socketRef.current = socket
    socketTimeoutRef.current = setTimeout(() => {
      if (!active || socket.readyState === WebSocket.OPEN || socket.readyState === WebSocket.CLOSED) return
      setStatus('error')
      setError('Le salon est hors ligne ou inaccessible. Vérifiez l’URL, le port et le tunnel Internet, puis réessayez.')
      socket.close()
    }, 8000)
    socket.onopen = () => {
      if (socketTimeoutRef.current) clearTimeout(socketTimeoutRef.current)
      if (active) setStatus('connected')
    }
    socket.onclose = () => {
      if (socketTimeoutRef.current) clearTimeout(socketTimeoutRef.current)
      if (active) {
        setStatus('disconnected')
        setError('Le salon est hors ligne ou la connexion a été interrompue. Vérifiez l’URL, le port et le tunnel Internet.')
      }
    }
    socket.onerror = () => {
      if (socketTimeoutRef.current) clearTimeout(socketTimeoutRef.current)
      if (active) {
        setStatus('error')
        setError('Impossible de joindre le salon. Il est peut-être hors ligne : vérifiez l’URL, le port et le tunnel Internet.')
      }
    }
    socket.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data)
        if (message.action === 'source' && typeof message.source === 'string') {
          const currentFile = new URLSearchParams(window.location.search).get('file') || ''
          if (message.source !== currentFile) {
            playerRef.current?.pause()
            setSearchParams((current) => {
              const next = new URLSearchParams(current)
              if (message.source) next.set('file', message.source)
              else next.delete('file')
              return next
            }, { replace: true })
          }
          return
        }
        const player = playerRef.current
        if (!player || typeof message.time !== 'number') return
        applyingRemote.current = true
        if (syncTimer.current) clearTimeout(syncTimer.current)
        if (Math.abs(player.currentTime - message.time) > 0.8) player.currentTime = message.time
        if (message.action === 'play') void player.play().catch(() => undefined)
        else if (message.action === 'pause') player.pause()
        syncTimer.current = setTimeout(() => { applyingRemote.current = false }, 700)
      } catch {
        // Ignore les messages qui ne respectent pas le protocole JSON du salon.
      }
    }
    return () => {
      active = false
      if (socketTimeoutRef.current) clearTimeout(socketTimeoutRef.current)
      socket.close()
      if (socketRef.current === socket) socketRef.current = null
      if (syncTimer.current) clearTimeout(syncTimer.current)
      applyingRemote.current = false
    }
  }, [roomId, sessionApiBase])

  useEffect(() => {
    if (!roomId) return
    try {
      const cachedRoom = JSON.parse(sessionStorage.getItem(`mira-stream-room-${roomId}`) || 'null')
      setRoomInfo(cachedRoom ?? { Id: Number(roomId), RoomName: `Salon ${roomId}`, Owner: '', MaxPlace: 2 })
    } catch {
      setRoomInfo({ Id: Number(roomId), RoomName: `Salon ${roomId}`, Owner: '', MaxPlace: 2 })
    }
  }, [roomId])

  const handlePlaybackAction = useCallback((action: PlaybackAction, time: number) => {
    if (applyingRemote.current) return
    const socket = socketRef.current
    if (!socket || socket.readyState !== WebSocket.OPEN) return
    const source = selectedFile
    socket.send(JSON.stringify({ action, time, source }))
  }, [selectedFile])

  const handlePlayer = useCallback((player: PlyrController | null) => {
    playerRef.current = player
  }, [])

  const selectEpisode = (path: string) => {
    const next = new URLSearchParams(searchParams)
    if (path) next.set('file', path)
    else next.delete('file')
    setSearchParams(next, { replace: Boolean(roomId) })

    const socket = socketRef.current
    if (roomId && socket?.readyState === WebSocket.OPEN) {
      socket.send(JSON.stringify({ action: 'source', source: path }))
    }
  }

  const createRoom = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!profile) return setError('Sélectionnez un profil depuis l’accueil avant de créer un salon.')
    if (!roomName.trim()) return setError('Donnez un nom à votre salon.')
    setBusy(true)
    setError('')
    try {
      const response = await fetch(`${sessionApiBase}/api/room/create`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ roomname: roomName.trim(), user: profile.name, maxplace: maxPlace }),
      })
      if (!response.ok) throw new Error(`Le serveur a répondu HTTP ${response.status}. Vérifiez la configuration CORS et la disponibilité du Session Share.`)
      const data: RoomInfo = await response.json()
      const id = data.Id ?? data.id
      if (id === undefined) throw new Error('Le serveur a créé une réponse sans identifiant de salon exploitable.')
      setRoomInfo(data)
      sessionStorage.setItem(`mira-stream-room-${id}`, JSON.stringify(data))
      navigate(`/session-share/${id}${selectedFile ? `?file=${encodeURIComponent(selectedFile)}` : ''}`)
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : 'Impossible de créer le salon.')
    } finally {
      setBusy(false)
    }
  }

  const joinRoom = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    const id = joinId.trim()
    if (!/^\d+$/.test(id)) return setError('L’identifiant du salon doit être numérique.')
    setBusy(true)
    setError('')
    try {
      const targetApiBase = buildSessionApiBase(sessionHost, sessionPort)
      const response = await fetch(`${targetApiBase}/api/room/${encodeURIComponent(id)}/status`)
      if (response.status === 404) {
        setError(`Le salon #${id} n’existe pas ou est hors ligne. Vérifiez l’identifiant.`)
        return
      }
      if (!response.ok) {
        throw new Error(`Le serveur a répondu avec le statut HTTP ${response.status}.`)
      }
      sessionStorage.setItem('mira-stream-session-host', sessionHost.trim())
      sessionStorage.setItem('mira-stream-session-port', sessionPort.trim())
      setActiveSessionHost(sessionHost.trim())
      setActiveSessionPort(sessionPort.trim())
      navigate(`/session-share/${id}`)
    } catch (configurationError) {
      setError(configurationError instanceof Error
        ? `Impossible de vérifier le salon : ${configurationError.message}. Vérifiez que le serveur et le tunnel sont accessibles.`
        : 'Impossible de vérifier le salon. Vérifiez son adresse et le tunnel Internet.')
    } finally {
      setBusy(false)
    }
  }

  const deleteRoom = async () => {
    if (!profile || !roomId) return
    setBusy(true)
    setError('')
    try {
      const response = await fetch(`${sessionApiBase}/api/room/delete`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ user: profile.name, roomid: Number(roomId) }),
      })
      if (!response.ok) throw new Error(`La suppression a échoué (HTTP ${response.status}).`)
      navigate('/session-share')
    } catch (requestError) {
      setError(requestError instanceof Error ? requestError.message : 'Impossible de supprimer le salon.')
    } finally {
      setBusy(false)
    }
  }

  const copyInvite = async () => {
    try {
      await navigator.clipboard.writeText(window.location.href)
      setError('Lien du salon copié dans le presse-papiers.')
    } catch {
      setError('Copie impossible dans ce navigateur. Copiez le lien directement depuis la barre d’adresse.')
    }
  }

  const statusLabel = status === 'connected' ? 'WebSocket connecté' : status === 'connecting' ? 'Connexion au salon…' : status === 'error' ? 'Connexion refusée' : 'WebSocket déconnecté'
  const statusColor = status === 'connected' ? 'bg-[#81d79b]' : status === 'connecting' ? 'bg-[#ffb85c]' : 'bg-[#f27d7d]'

  return (
    <div className="mira-page-in flex min-h-screen bg-[#080a12] font-['DM_Sans'] text-[#f6f3ed]">
      <aside className="flex w-[238px] flex-none flex-col border-r border-white/[.07] bg-[#0c0e17] px-[18px] pb-6 pt-[30px] max-[700px]:hidden">
        <button className="flex cursor-pointer items-center gap-2.5 border-0 bg-transparent text-left font-['Space_Grotesk'] text-[15px] font-bold tracking-[.1em] text-white" onClick={() => navigate('/')} type="button"><span className="grid size-[34px] place-items-center rounded-[10px] bg-[#ffb85c] font-['Space_Grotesk'] text-[19px] font-bold text-[#13100d]">M</span><span className="flex flex-col leading-[1.1]">MIRA<span className="mt-1 text-[9px] tracking-[.3em] text-[#ffba62]">STREAM</span></span></button>
        <nav aria-label="Navigation principale" className="mt-[68px] grid gap-1.5">
          <button className="flex cursor-pointer items-center gap-3.5 rounded-lg border-0 bg-transparent px-[13px] py-3 text-left text-[13px] font-medium text-[#8c91a3] hover:bg-[#191c29] hover:text-white" type="button" onClick={() => navigate('/conn')}><span className="w-[18px] text-center text-lg">⌂</span> Accueil</button>
          <button className="flex cursor-pointer items-center gap-3.5 rounded-lg border-0 bg-transparent px-[13px] py-3 text-left text-[13px] font-medium text-[#8c91a3] hover:bg-[#191c29] hover:text-white" type="button" onClick={() => navigate('/conn#library')}><span className="w-[18px] text-center text-lg">▦</span> Ma bibliothèque</button>
          <button className="flex cursor-pointer items-center gap-3.5 rounded-lg border-0 bg-[#191c29] px-[13px] py-3 text-left text-[13px] font-medium text-white" type="button" onClick={() => navigate('/session-share')}><span className="grid w-[18px] place-items-center text-[#ffb85c]" aria-hidden="true"><svg viewBox="0 0 24 24" className="size-[17px]" fill="none" stroke="currentColor" strokeWidth="1.8"><circle cx="9" cy="8" r="3"/><circle cx="17" cy="9" r="2.3"/><path d="M3.5 19a5.5 5.5 0 0 1 11 0M15 14a4.5 4.5 0 0 1 5.5 4"/></svg></span> Session Share</button>
        </nav>
        <div className="mt-auto text-[11px] text-[#777e90]">{profile ? `Connecté en tant que ${profile.name}` : 'Aucun profil sélectionné'}</div>
      </aside>

      <main className="min-w-0 flex-1 bg-[radial-gradient(circle_at_76%_0%,rgba(72,75,113,.18),transparent_30%),#080a12]">
        <header className="flex min-h-[86px] items-center justify-between gap-4 border-b border-white/[.05] px-[clamp(22px,5vw,70px)] max-[700px]:min-h-[72px] max-[700px]:px-[18px]">
          <div><p className="mb-1 font-['Space_Grotesk'] text-[10px] font-bold tracking-[.2em] text-[#ffb85c]">REGARDER ENSEMBLE</p><h1 className="m-0 font-['Space_Grotesk'] text-xl font-semibold text-white">Session Share</h1></div>
          <div className="flex items-center gap-3"><span className="text-xs text-[#8c91a3] max-[520px]:hidden">{profile?.name ?? 'Profil invité'}</span><button type="button" onClick={() => navigate('/conn')} className="rounded-md border border-[#303648] bg-[#141824] px-3 py-2 text-xs text-[#c5cad5] hover:border-[#ffb85c] hover:text-white">Retour bibliothèque</button></div>
        </header>

        <div className="mx-auto w-full max-w-[1180px] px-[clamp(20px,5vw,64px)] py-10 max-[700px]:px-[18px] max-[700px]:py-7">
          {roomId ? (
            <>
              <div className="mb-6 flex flex-wrap items-end justify-between gap-4">
                <div><p className="mb-2 text-[10px] font-bold tracking-[.2em] text-[#ffb85c]">SALON · #{roomId}</p><h2 className="m-0 font-['Space_Grotesk'] text-3xl font-semibold text-white">{roomInfo?.RoomName || roomInfo?.roomname || `Salon ${roomId}`}</h2><p className="mt-2 text-sm text-[#858c9f]">Choisissez un épisode, puis lancez la lecture.</p></div>
                <div className="flex flex-wrap gap-2"><button onClick={copyInvite} type="button" className="rounded-md border border-[#343b4d] bg-[#141824] px-3 py-2 text-xs text-[#d3d6df] hover:border-[#ffb85c]">Copier le lien</button><button onClick={() => navigate('/session-share')} type="button" className="rounded-md border border-[#343b4d] bg-[#141824] px-3 py-2 text-xs text-[#d3d6df] hover:border-[#ffb85c]">Quitter</button>{profile?.name === roomInfo?.Owner && <button onClick={deleteRoom} disabled={busy} type="button" className="rounded-md border border-[#713c43] bg-[#26171c] px-3 py-2 text-xs text-[#f3a1a1] hover:bg-[#3b2027]">Supprimer le salon</button>}</div>
              </div>

              <div className="mb-5 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-[#292f40] bg-[#111521] px-4 py-3">
                <span className="flex items-center gap-2 text-xs text-[#c6cad4]"><i className={`size-2 rounded-full ${statusColor}`} />{statusLabel}</span>
                <label className="flex items-center gap-2 text-xs text-[#8990a1] max-[560px]:w-full">Épisode
                  <select value={selectedFile} onChange={(event) => selectEpisode(event.target.value)} className="min-w-[220px] max-w-[min(60vw,430px)] rounded border border-[#343b4d] bg-[#171b27] px-2.5 py-2 text-xs text-white outline-none focus:border-[#ffb85c] max-[560px]:min-w-0 max-[560px]:flex-1">
                    <option value="">Sélectionner un épisode…</option>
                    {episodes.map((episode) => <option key={episode.path} value={episode.path}>{episode.series} — {episode.title}</option>)}
                  </select>
                </label>
              </div>

              {videoSrc ? <VideoSurface src={videoSrc} autoplay={false} onPlaybackAction={handlePlaybackAction} onPlayer={handlePlayer} /> : <div className="grid aspect-video place-items-center rounded-xl border border-dashed border-[#343b4d] bg-[#10131d] p-8 text-center"><div><span className="text-4xl text-[#ffb85c]">▶</span><p className="mt-4 text-sm text-[#c4c8d2]">Choisissez un épisode dans le menu pour démarrer la session.</p>{loadingLibrary && <p className="text-xs text-[#777d8e]">Chargement de la bibliothèque…</p>}</div></div>}

              <div className="mt-5 grid gap-3 rounded-lg border border-[#463b28] bg-[#211b14] p-4 text-xs leading-[1.7] text-[#c2b59f]"><strong className="text-[#ffca82]">Synchronisation en mode aperçu</strong><span>Le client envoie et applique les événements play, pause et seek par WebSocket. Le serveur actuel renvoie chaque événement à son expéditeur, mais ne le diffuse pas encore aux autres membres du salon : ils ne seront donc pas synchronisés entre eux avant l’ajout du broadcast côté serveur.</span></div>
            </>
          ) : (
            <div className="grid grid-cols-[1.2fr_.8fr] gap-5 max-[850px]:grid-cols-1">
              <section className="rounded-xl border border-[#252b3b] bg-[#111521] p-6 max-[560px]:p-4">
                <p className="mb-2 text-[10px] font-bold tracking-[.2em] text-[#ffb85c]">NOUVEAU SALON</p>
                <h2 className="m-0 font-['Space_Grotesk'] text-2xl font-semibold text-white">Préparez votre séance</h2>
                <p className="mt-2 max-w-[520px] text-sm leading-6 text-[#8990a1]">Choisissez un nom, une capacité et un épisode. Vous pourrez partager le lien de la room à vos proches.</p>
                <form className="mt-6 grid gap-4" onSubmit={createRoom}>
                  <label className="grid gap-2 text-xs font-medium text-[#b8bdca]">Nom du salon<input required maxLength={60} value={roomName} onChange={(event) => setRoomName(event.target.value)} placeholder={profile ? `Soirée de ${profile.name}` : 'Soirée anime'} className="rounded-md border border-[#303648] bg-[#0c0f18] px-3.5 py-3 text-sm text-white outline-none placeholder:text-[#555d70] focus:border-[#ffb85c]" /></label>
                  <div className="grid grid-cols-2 gap-3 max-[560px]:grid-cols-1">
                    <label className="grid gap-2 text-xs font-medium text-[#b8bdca]">Nombre de places<select value={maxPlace} onChange={(event) => setMaxPlace(Number(event.target.value))} className="rounded-md border border-[#303648] bg-[#0c0f18] px-3.5 py-3 text-sm text-white outline-none focus:border-[#ffb85c]">{[2, 3, 4, 5, 6, 8, 10].map((number) => <option key={number} value={number}>{number} personnes</option>)}</select></label>
                    <label className="grid gap-2 text-xs font-medium text-[#b8bdca]">Épisode de départ<select value={selectedFile} onChange={(event) => selectEpisode(event.target.value)} disabled={loadingLibrary || episodes.length === 0} className="min-w-0 rounded-md border border-[#303648] bg-[#0c0f18] px-3.5 py-3 text-sm text-white outline-none focus:border-[#ffb85c]"><option value="">Choisir plus tard</option>{episodes.map((episode) => <option key={episode.path} value={episode.path}>{episode.series} — {episode.title}</option>)}</select></label>
                  </div>
                  <button disabled={busy || !profile} type="submit" className="mt-1 rounded-md border-0 bg-[#ffb85c] px-4 py-3 text-sm font-bold text-[#1b1208] transition hover:bg-[#ffd18e] disabled:cursor-not-allowed disabled:opacity-50">{busy ? 'Création…' : 'Créer le salon'}</button>
                  {!profile && <p className="m-0 text-xs text-[#f2a4a4]">Choisissez un profil dans la bibliothèque avant de créer une room.</p>}
                </form>
              </section>

              <div className="grid content-start gap-5">
                <section className="rounded-xl border border-[#252b3b] bg-[#111521] p-6 max-[560px]:p-4">
                  <p className="mb-2 text-[10px] font-bold tracking-[.2em] text-[#9fa9c0]">DÉJÀ INVITÉ ?</p><h3 className="m-0 font-['Space_Grotesk'] text-xl font-semibold text-white">Rejoindre un salon</h3>
                  <p className="mt-2 text-xs leading-5 text-[#8990a1]">URL et port facultatifs : laissez-les vides pour utiliser le serveur sélectionné sur l’accueil. Ce réglage ne change pas le serveur des autres pages.</p>
                  <form className="mt-5 grid gap-3" onSubmit={joinRoom}>
                    <label className="grid gap-1.5 text-xs text-[#b8bdca]">URL ou hôte du serveur de salon
                      <input value={sessionHost} onChange={(event) => setSessionHost(event.target.value)} placeholder="https://mon-ami.example ou bore.pub" className="min-w-0 rounded-md border border-[#303648] bg-[#0c0f18] px-3.5 py-3 text-sm text-white outline-none placeholder:text-[#555d70] focus:border-[#ffb85c]" />
                    </label>
                    <label className="grid max-w-[180px] gap-1.5 text-xs text-[#b8bdca]">Port (optionnel)
                      <input inputMode="numeric" value={sessionPort} onChange={(event) => setSessionPort(event.target.value)} placeholder="8000" className="rounded-md border border-[#303648] bg-[#0c0f18] px-3.5 py-3 text-sm text-white outline-none placeholder:text-[#555d70] focus:border-[#ffb85c]" />
                    </label>
                    <div className="flex gap-2 max-[500px]:flex-col">
                      <input inputMode="numeric" pattern="[0-9]+" required value={joinId} onChange={(event) => setJoinId(event.target.value)} placeholder="Identifiant du salon" className="min-w-0 flex-1 rounded-md border border-[#303648] bg-[#0c0f18] px-3.5 py-3 text-sm text-white outline-none placeholder:text-[#555d70] focus:border-[#ffb85c]" />
                      <button type="submit" disabled={busy} className="rounded-md border border-[#343b4d] bg-[#1a1e2b] px-4 py-3 text-sm font-semibold text-white hover:border-[#ffb85c] disabled:cursor-wait disabled:opacity-60">{busy ? 'Vérification…' : 'Rejoindre'}</button>
                    </div>
                  </form>
                </section>
                <section className="rounded-xl border border-[#463b28] bg-[#211b14] p-5 text-xs leading-[1.7] text-[#c2b59f]"><strong className="block text-[#ffca82]">À savoir</strong><p className="mb-0 mt-2">Le salon et les commandes de lecture dépendent du serveur MIRA configuré. L’accès depuis Internet nécessite aussi un tunnel actif et un serveur capable de relayer les commandes entre participants.</p></section>
              </div>
            </div>
          )}
          {error && <p role="status" className={`mt-4 rounded-md border px-4 py-3 text-xs leading-5 ${error.includes('copié') ? 'border-[#28523a] bg-[#13251b] text-[#9ad7ad]' : 'border-[#713c43] bg-[#26171c] text-[#f3a1a1]'}`}>{error}</p>}
        </div>
      </main>
    </div>
  )
}
