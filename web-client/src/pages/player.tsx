// @ts-nocheck
import { useParams } from 'react-router-dom'
import { getApiBase } from '../lib/api'
import VideoSurface from '../components/VideoSurface'

export default function Player() {
    const { fileName } = useParams()
    const videoSrc = fileName
        ? `${getApiBase()}/api/video/${encodeURIComponent(fileName)}`
        : ""
    return (
        <div className="min-h-screen bg-[#080a12] p-5 pt-[8vh]">
            <section className="mx-auto w-full max-w-[1100px]">
                <VideoSurface src={videoSrc} />
            </section>
        </div>
    );
}