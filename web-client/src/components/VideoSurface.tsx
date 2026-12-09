import { useEffect, useRef, useState } from 'react'

type PlaybackAction = 'play' | 'pause' | 'seek'
type PlyrController = Pick<HTMLVideoElement, 'currentTime' | 'play' | 'pause'>

type VideoSurfaceProps = {
  src: string
  autoplay?: boolean
  onPlaybackAction?: (action: PlaybackAction, time: number) => void
  onPlayer?: (player: PlyrController | null) => void
}

export type { PlaybackAction, PlyrController }

export default function VideoSurface({ src, autoplay = true, onPlaybackAction, onPlayer }: VideoSurfaceProps) {
  const playerRef = useRef<HTMLVideoElement | null>(null)
  const [playbackError, setPlaybackError] = useState(false)

  useEffect(() => {
    const player = playerRef.current
    if (!player) return

    const notify = (action: PlaybackAction) => onPlaybackAction?.(action, player.currentTime || 0)
    const onPlay = () => notify('play')
    const onPause = () => notify('pause')
    const onSeeked = () => notify('seek')

    setPlaybackError(false)
    onPlayer?.(player)
    player.addEventListener('play', onPlay)
    player.addEventListener('pause', onPause)
    player.addEventListener('seeked', onSeeked)

    return () => {
      player.removeEventListener('play', onPlay)
      player.removeEventListener('pause', onPause)
      player.removeEventListener('seeked', onSeeked)
      onPlayer?.(null)
    }
  }, [src, onPlaybackAction, onPlayer])

  return (
    <div className="overflow-hidden rounded-xl border border-white/10 bg-black shadow-[0_24px_70px_rgba(0,0,0,.4)]">
      <video
        ref={playerRef}
        className="block aspect-video max-h-[78vh] w-full bg-black"
        src={src || undefined}
        controls
        playsInline
        autoPlay={autoplay}
        preload="metadata"
        onError={() => setPlaybackError(true)}
      />
      {playbackError && <p role="alert" className="m-0 border-t border-white/10 bg-[#211b14] px-4 py-3 text-xs leading-5 text-[#ffca82]">Impossible de lire cet épisode. Vérifiez que le fichier est accessible et que son format est pris en charge par le navigateur (MP4/H.264 recommandé).</p>}
    </div>
  )
}
