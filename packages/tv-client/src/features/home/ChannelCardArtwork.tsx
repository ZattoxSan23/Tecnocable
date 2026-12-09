import type { Channel, Playback } from '../../api/types';
import { LiveChannelPreviewVideo } from '../preview/LiveChannelPreviewVideo';
import './channelCard.css';

export function ChannelCardArtwork({ channel, preview, onPreviewError, issue }: { channel: Channel; preview?: Playback; onPreviewError?: () => void; issue?: string | null }) {
  const artwork = channel.artwork_url || channel.logo_url;
  const separateLogo = channel.artwork_url && channel.logo_url && channel.artwork_url !== channel.logo_url;
  return <>
    {artwork ? <img className={`channel-art${channel.artwork_url ? '' : ' channel-art-logo-only'}`} src={artwork} alt="" loading="lazy" /> : <span className="channel-art channel-art-placeholder" aria-hidden="true">TECNOCABLE GO</span>}
    {preview && <LiveChannelPreviewVideo playback={preview} onError={onPreviewError} />}
    {separateLogo && <img className="channel-logo" src={channel.logo_url} alt="" loading="lazy" />}
    <span className="channel-live-badge">{channel.is_locked || channel.adult || channel.requires_adult_pin ? '18+ · PROTEGIDO' : 'EN VIVO'}</span>
    {issue && <span className="channel-preview-issue" role="status">{issue}</span>}
    <span className="channel-title">{channel.name}</span>
  </>;
}
