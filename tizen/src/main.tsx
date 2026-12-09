import React from 'react';
import { createRoot } from 'react-dom/client';
import { App } from '../../packages/tv-client/src/app/App';
import { configureTVPlatform } from '../../packages/tv-client/src/platform/runtime';
import { Player } from '../../packages/tv-client/src/media/Player';
import { TizenPlayer } from './media/TizenPlayer';
import { TizenPreviewHost, TizenLiveChannelPreview } from './media/TizenPreview';
import { TizenTrailer } from './media/TizenTrailer';
import { initializeTizen, exitTizen } from './platform/tizen';
import '../../packages/tv-client/src/theme/tokens.css';
import '../../packages/tv-client/src/styles.css';
import './tizenCompatibility.css';

// Samsung's Web Simulator embeds the app in an iframe and its AVPlay shim
// cannot open HLS sources. Use the browser media engine there; real TVs keep AVPlay.
const inWebSimulator = window.parent !== window;
configureTVPlatform({ id: 'TIZEN_TV', deviceName: 'Samsung Tizen', storageNamespace: 'tecnocable-go-tizen', exit: exitTizen }, inWebSimulator
  ? { Player }
  : { Player: TizenPlayer, PreviewHost: TizenPreviewHost, LiveChannelPreviewVideo: TizenLiveChannelPreview, TrailerScreen: TizenTrailer });
initializeTizen();
createRoot(document.getElementById('root')!).render(<React.StrictMode><App /></React.StrictMode>);
