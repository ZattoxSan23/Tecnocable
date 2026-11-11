export interface SamsungAVPlay {
  open(url: string): void;
  close(): void;
  prepareAsync(success?: () => void, error?: (error: unknown) => void): void;
  setDisplayRect(x: number, y: number, width: number, height: number): void;
  play(): void;
  pause(): void;
  stop(): void;
  seekTo(milliseconds: number, success?: () => void, error?: (error: unknown) => void): void;
  getState(): string;
  getDuration(): number;
  getCurrentTime(): number;
  setListener(listener: {
    onbufferingstart?: () => void;
    onbufferingcomplete?: () => void;
    oncurrentplaytime?: (milliseconds: number) => void;
    onstreamcompleted?: () => void;
    onerror?: (error: unknown) => void;
  }): void;
  getTotalTrackInfo?(): { index: number; type: 'AUDIO' | 'TEXT' | 'VIDEO'; extra_info: string }[];
  getCurrentStreamInfo?(): { index: number; type: 'AUDIO' | 'TEXT' | 'VIDEO'; extra_info: string }[];
  setSelectTrack?(type: 'AUDIO' | 'TEXT', index: number): void;
  setSilentSubtitle?(silent: boolean): void;
  disableAudioStream?(): void;
  enableAudioStream?(): void;
}
declare global {
  interface Window {
    webapis?: { avplay?: SamsungAVPlay };
    tizen?: {
      application?: { getCurrentApplication(): { exit(): void } };
      tvinputdevice?: { registerKey(key: string): void; registerKeyBatch?(keys: string[]): void };
    };
  }
}
