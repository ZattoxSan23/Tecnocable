import type { ComponentType } from 'react';
import type { PlayRequest } from '../media/Player';
import type { PreviewSurface } from '../features/preview/previewPolicy';
import type { Playback, Trailer } from '../api/types';

export type TVPlatformID = 'WEBOS_TV' | 'TIZEN_TV';
export type TVPlatform = { id: TVPlatformID; deviceName: string; storageNamespace: string; exit: () => void };
export type PlayerProps = { request: PlayRequest; onClose: () => void; onNext?: (next: PlayRequest) => void; onShowEpisodes?: () => void; onProgressSaved?: () => void };
export type PreviewProps = { url: string | null | undefined; focused: boolean; surface: PreviewSurface };
export type ChannelPreviewProps = { playback: Playback; onError?: () => void };
export type TrailerProps = { title: string; contentType: 'MOVIE' | 'SERIES'; contentId: string; trailer: Trailer; onClose: () => void };
export type TVMediaComponents = {
  Player: ComponentType<PlayerProps>;
  PreviewHost: ComponentType<PreviewProps>;
  LiveChannelPreviewVideo: ComponentType<ChannelPreviewProps>;
  TrailerScreen: ComponentType<TrailerProps>;
};

let platform: TVPlatform = { id: 'WEBOS_TV', deviceName: 'LG webOS', storageNamespace: 'tecnocable-go-webos', exit: () => window.webOS?.platformBack() };
let media: Partial<TVMediaComponents> = {};
let playbackSnapshot: { positionSeconds: number; durationSeconds: number } | null = null;
export function configureTVPlatform(value: TVPlatform, components: Partial<TVMediaComponents> = {}): void { platform = value; media = components; }
export function currentTVPlatform(): TVPlatform { return platform; }
export function tvMediaComponents(): Partial<TVMediaComponents> { return media; }
export function setPlaybackSnapshot(value: { positionSeconds: number; durationSeconds: number } | null): void { playbackSnapshot = value; }
export function currentPlaybackSnapshot(): { positionSeconds: number; durationSeconds: number } | null { return playbackSnapshot; }
