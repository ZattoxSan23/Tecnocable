import React from 'react';
import { createRoot } from 'react-dom/client';
import { App } from '../../packages/tv-client/src/app/App';
import { configureTVPlatform } from '../../packages/tv-client/src/platform/runtime';
import '../../packages/tv-client/src/theme/tokens.css';
import '../../packages/tv-client/src/styles.css';

configureTVPlatform({ id: 'WEBOS_TV', deviceName: 'LG webOS', storageNamespace: 'tecnocable-go-webos', exit: () => window.webOS?.platformBack() });

createRoot(document.getElementById('root')!).render(<React.StrictMode><App /></React.StrictMode>);
