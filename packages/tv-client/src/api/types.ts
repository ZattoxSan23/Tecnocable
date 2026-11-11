export interface Profile { id: string; name: string; type: string; avatar_key?: string; maturity_level?: number; principal: boolean; has_profile_pin?: boolean; adult_pin_configured?: boolean; }
export interface ProfileTemplate { id: string; slug: string; name: string; profile_type: 'ADULT' | 'TEEN' | 'KIDS'; maturity_level: number; avatar_key: string; display_order: number; }
export interface Customer { customer_ref: string; display_name: string; service_status: 'ACTIVE' | 'SUSPENDED' | 'CANCELLED'; plan: { code: string; name: string; max_concurrent_streams: number }; }
export interface ParentalSettings { pin_configured: boolean; adult_content_enabled: boolean; lock_adult_profile: boolean; }
export interface Session { access_token: string; refresh_token: string; session_id?: string; expires_in_seconds: number; customer?: Customer; profiles?: Profile[]; }
export interface DeviceAuthorization { device_code: string; user_code: string; verification_uri_complete: string; expires_in_seconds: number; interval_seconds: number; }
export interface Trailer { provider: 'DIRECT' | 'YOUTUBE'; url: string; video_id?: string; status: string; }
export interface Movie { id: string; title: string; description?: string; year?: number; runtime_minutes?: number; age_rating: string; genres?: string[]; poster_url?: string; backdrop_url?: string; artwork_url?: string; featured?: boolean; trailer_url?: string; trailer_preview_url?: string | null; trailer?: Trailer | null; }
export interface RankedMovie extends Movie { rank: number; view_count: number; }
export interface PlaybackProgress { profile_id: string; content_type: 'MOVIE' | 'EPISODE'; content_id: string; position_seconds: number; duration_seconds: number; updated_at: string; completed: boolean; progress_pct: number; }
export interface Episode { id: string; title: string; season_number: number; episode_number: number; series_id?: string; series_title?: string; description?: string; thumbnail_url?: string; playable: boolean; }
export interface Season { id: string; season_number: number; title?: string; episodes: Episode[]; }
export interface Series extends Movie { seasons: Season[]; first_episode_id?: string; }
export interface ChannelCategory { id: string; name: string; adult: boolean; }
export interface Channel { id: string; name: string; logo_url?: string; artwork_url?: string; adult?: boolean; is_locked?: boolean; requires_adult_pin?: boolean; category?: Pick<ChannelCategory, 'id' | 'name'>; }
export type Content = (Movie & { kind: 'MOVIE' }) | (Series & { kind: 'SERIES' }) | (Channel & { kind: 'CHANNEL' });
export interface Playback { playback_id: string; url: string; protocol: string; heartbeat_interval_seconds: number; preview_thumbnails?: { vtt_url: string; interval_seconds: number; tile_width: number; tile_height: number }; }
