import { useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { PlaybackAdHost } from "../../../packages/tv-client/src/advertising/PlaybackAdHost";
import { api } from "../../../packages/tv-client/src/api/http";

// Test entry only. Vite serves this directory during E2E; it is not an admin build entry.
function TestPlayers() {
  const [clients, setClients] = useState<{ profile: string; playback: string }[]>([]);
  const [playing, setPlaying] = useState(false);
  useEffect(() => {
    Object.assign(window, { mountAds: (session: Parameters<typeof api.setSession>[0], next: typeof clients) => { api.setSession(session); setClients(next); } });
  }, []);
  useEffect(() => {
    const canvas = document.createElement("canvas"); canvas.width = 320; canvas.height = 180;
    const context = canvas.getContext("2d")!;
    const draw = () => { context.fillStyle = "#12394b"; context.fillRect(0, 0, 320, 180); context.fillStyle = "white"; context.fillText("Contenido de prueba " + performance.now().toFixed(), 20, 90); };
    draw();
    const interval = setInterval(draw, 100);
    const video = document.querySelector("video")!;
    const stream = canvas.captureStream(10); video.srcObject = stream;
    void video.play();
    return () => { clearInterval(interval); stream.getTracks().forEach(track => track.stop()); };
  }, []);
  return <>
    <video muted autoPlay playsInline onPlaying={() => setPlaying(true)} onPause={() => setPlaying(false)} style={{ position:"fixed", inset:0, width:"100%", height:"100%", objectFit:"cover" }} />
    <div style={{ position:"fixed", inset:0, display:"grid", gridTemplateColumns: clients.length > 1 ? "1fr 1fr" : "1fr", gridAutoRows: clients.length > 2 ? "50%" : "100%" }}>
      {clients.map(client => <section key={client.playback} data-playback={client.playback} style={{ position:"relative", minHeight:0, overflow:"hidden", border:"1px solid #4388a0" }}>
        <p>Perfil de prueba · {client.profile.slice(0,8)}</p>
        <PlaybackAdHost playbackId={client.playback} profileId={client.profile} eligible={playing} />
      </section>)}
    </div>
  </>;
}
createRoot(document.getElementById("root")!).render(<TestPlayers />);
